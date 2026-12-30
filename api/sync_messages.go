package api

import (
	"cmp"
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/panoti/zca-go/errs"
	"github.com/panoti/zca-go/internal/msgsync"
	"github.com/panoti/zca-go/internal/session"
	"github.com/panoti/zca-go/internal/wire"
	"github.com/panoti/zca-go/model"
)

// SyncDeviceStatus is what the phone does while it is asked for its messages.
type SyncDeviceStatus int

const (
	SyncDeviceActive SyncDeviceStatus = iota + 1
	// SyncDeviceIdle means that Zalo isn't open on the phone.
	SyncDeviceIdle
	// SyncDeviceWaitingConfirm means that the phone asks its owner.
	SyncDeviceWaitingConfirm
	SyncDeviceConfirmed
	SyncDeviceBypassConfirmed
	SyncDeviceUserReject
	SyncDeviceUserCancel
	SyncDeviceBusy
	SyncDeviceLowStorage
	SyncDeviceLogout
)

var syncDeviceErrors = map[SyncDeviceStatus]error{
	SyncDeviceUserReject: errs.ErrSyncDeclined,
	SyncDeviceUserCancel: errs.ErrSyncDeclined,
	SyncDeviceBusy:       errors.New("zalo: the phone is busy with another sync"),
	SyncDeviceLowStorage: errors.New("zalo: the phone doesn't have enough storage for a sync"),
	SyncDeviceLogout:     errors.New("zalo: the phone is logged out"),
}

// SyncProgress tells how far SyncMessages is. Only what has changed is set.
type SyncProgress struct {
	DeviceStatus SyncDeviceStatus
	// Conversations is how many chats there are, Done how many of them have come, Messages how many messages they have.
	Conversations, Done, Messages int
}

// SyncMessagesOptions says what to get from the phone.
type SyncMessagesOptions struct {
	// From leaves out what is older. Not set means 14 days ago, at midnight.
	From time.Time
	// DeviceName is shown on the phone. Empty means "Chrome - Windows".
	DeviceName string
	// MaxConversations is how many chats to get, the ones with the newest messages. 0 means all.
	MaxConversations int
	// Choose picks the chats to get, if set, in place of MaxConversations. It is called with all chats of the phone, the one
	// with the newest message first and without their messages, and returns those it wants. An error of it ends the sync.
	Choose func(ctx context.Context, all []SyncedConversation) ([]SyncedConversation, error)
	// ConversationsOnly leaves out the messages.
	ConversationsOnly bool
	// ConfirmTimeout is how long the owner may take to say yes on the phone. 0 means 2 minutes.
	ConfirmTimeout time.Duration
	// BatchTimeout is how long the phone may take for the next part. 0 means 30 seconds.
	BatchTimeout time.Duration
	// OnProgress is called while it goes on, if set.
	OnProgress func(SyncProgress)
	// Session makes it possible to go on after the connection dropped, if set.
	Session *SyncSession
}

// SyncedMessage is a message from the phone, in the form of a received one. Data.MsgID is empty if the phone doesn't know it,
// which is common; Data.CliMsgID is always there.
type SyncedMessage struct {
	model.Message
	// PhoneType is the phone's number for the kind of message. Data.MsgType is made from it, and "phone.<number>" if we
	// don't know it.
	PhoneType int
	// Recalled means that the message was taken back or deleted.
	Recalled bool
	// Status is 1 not sent, 2 being sent, 3 sent, 4 received, 5 seen.
	Status int
}

// SyncedConversation is a chat on the phone.
type SyncedConversation struct {
	// ThreadID is empty if Zalo couldn't say which chat it is.
	ThreadID     model.ID
	Type         model.ThreadType
	LastTS       model.Timestamp
	LastMsgID    model.ID
	LastCliMsgID model.ID
	// RespondedByMe means that the account has written there.
	RespondedByMe bool
	Messages      []SyncedMessage // oldest first
}

// SyncMessagesResponse is what the phone sent.
type SyncMessagesResponse struct {
	Conversations []SyncedConversation // the one with the newest message first
	// Failed is how many parts the phone couldn't send. The rest can be used.
	Failed int
	// Missing is how many of the wanted chats aren't here because the phone stopped sending after the first ones, and
	// Stopped is why. The missing ones have the oldest messages.
	Missing int
	Stopped error
}

const (
	syncBatchSize = 2000
	// syncMaxQueries is how many chats Zalo Web asks for at once.
	syncMaxQueries = 30
	syncMaxAsks    = 6 // for the same chats
	syncMaxIDs     = 50
	syncNoLimit    = 1<<31 - 1
	// syncForever is the largest number JavaScript knows, which Zalo Web sends as "until now".
	syncForever = 1<<53 - 1

	syncAskTimeout = 10 * time.Second
	syncEndTimeout = 3 * time.Second
)

// SyncSession is what SyncMessages has received so far. With it, a sync that ended with errs.ErrDisconnected can go on
// where it was: pass the same session again once Listen is connected, also with a new Client of the same account. The
// phone may ask its owner again. A new one is empty; it can't be used by two calls at once.
type SyncSession struct {
	identity *ecdh.PrivateKey
	index    int // of the next request
	from     int64

	listed   bool // chats and names are there
	chats    map[string]msgsync.Conversation
	names    []string // the one with the newest message first
	done     int      // how many of them have their messages
	messages map[string][]msgsync.Message
	count    int
	failed   int
}

// SyncMessages gets the latest chats and messages from the phone, as "Sync messages" of Zalo Web does. Listen must be
// running and the phone be online; its owner may have to agree there. It can take minutes, so don't call it from the
// handler of Listen. After errs.ErrDisconnected it can go on: see SyncSession.
func (c *Client) SyncMessages(ctx context.Context, options SyncMessagesOptions) (SyncMessagesResponse, error) {
	live := c.currentLive()
	if live == nil {
		return SyncMessagesResponse{}, errs.ErrNotListening
	}
	options.DeviceName = cmp.Or(options.DeviceName, "Chrome - Windows")
	options.ConfirmTimeout = cmp.Or(options.ConfirmTimeout, 2*time.Minute)
	options.BatchTimeout = cmp.Or(options.BatchTimeout, 30*time.Second)
	if options.OnProgress == nil {
		options.OnProgress = func(SyncProgress) {}
	}
	s := options.Session
	if s == nil {
		s = &SyncSession{}
	}
	if s.identity == nil {
		if options.From.IsZero() {
			y, m, d := c.s.Now().Date()
			options.From = time.Date(y, m, d-14, 0, 0, 0, 0, time.Local)
		}
		identity, err := msgsync.NewKey()
		if err != nil {
			return SyncMessagesResponse{}, err
		}
		s.identity, s.from, s.messages = identity, options.From.UnixMilli(), map[string][]msgsync.Message{}
	}
	run := &syncRun{c: c, live: live, options: options, session: s}
	if !s.listed {
		if err := run.list(ctx); err != nil {
			return SyncMessagesResponse{}, err
		}
	}
	options.OnProgress(SyncProgress{Conversations: len(s.names), Done: s.done, Messages: s.count})
	var result SyncMessagesResponse
	for !options.ConversationsOnly && s.done < len(s.names) {
		if err := run.fill(ctx, s.names[s.done:min(s.done+syncMaxQueries, len(s.names))]); err != nil {
			if s.done == 0 || ctx.Err() != nil || errors.Is(err, errs.ErrDisconnected) || errors.Is(err, errs.ErrSyncDeclined) {
				return SyncMessagesResponse{}, err
			}
			result.Missing, result.Stopped = len(s.names)-s.done, err
			break
		}
		options.OnProgress(SyncProgress{Conversations: len(s.names), Done: s.done, Messages: s.count})
	}
	ids, err := c.usualIDs(ctx, s.chats, s.messages)
	if err != nil {
		return SyncMessagesResponse{}, err
	}
	result.Failed = s.failed
	for _, name := range s.names[:len(s.names)-result.Missing] {
		result.Conversations = append(result.Conversations, syncedConversation(c.s.UID, s.chats[name], s.messages[name], ids))
	}
	return result, nil
}

// usualIDs asks Zalo for the ids of all people and groups.
func (c *Client) usualIDs(ctx context.Context, chats map[string]msgsync.Conversation, messages map[string][]msgsync.Message) (map[string]model.ID, error) {
	unknown := map[string]bool{}
	for _, chat := range chats {
		unknown[chat.ID] = true
	}
	for _, list := range messages {
		for _, m := range list {
			unknown[m.SenderID] = true
			if m.Meta.Quote != nil {
				unknown[m.Meta.Quote.OwnerID] = true
			}
			for _, mention := range m.Meta.Mentions {
				unknown[mention.UID] = true
			}
		}
	}
	delete(unknown, "")
	delete(unknown, string(model.MentionAll))
	ids := map[string]model.ID{}
	for group := range slices.Chunk(slices.Sorted(maps.Keys(unknown)), syncMaxIDs) {
		found, err := c.DecryptGlobalID(ctx, group)
		if err != nil {
			return nil, err
		}
		maps.Copy(ids, found)
	}
	return ids, nil
}

func syncedConversation(uid model.ID, chat msgsync.Conversation, messages []msgsync.Message, ids map[string]model.ID) SyncedConversation {
	result := SyncedConversation{
		ThreadID: ids[chat.ID], Type: model.ThreadUser, LastTS: chat.LastTS, LastMsgID: chat.LastMsgID,
		LastCliMsgID: chat.LastCliMsgID, RespondedByMe: chat.RespondedByMe,
	}
	if chat.IsGroup {
		result.Type = model.ThreadGroup
	}
	seen := map[model.ID]bool{}
	for _, m := range messages {
		id := cmp.Or(m.MsgID, "c"+m.CliMsgID)
		if seen[id] {
			continue
		}
		seen[id] = true
		result.Messages = append(result.Messages, syncedMessage(uid, result, m, ids))
	}
	slices.SortStableFunc(result.Messages, func(a, b SyncedMessage) int { return a.Data.TS.Time().Compare(b.Data.TS.Time()) })
	return result
}

// syncedTypes are the phone's own numbers for the kinds of messages. They are not those of wire.ClientMessageType.
var syncedTypes = map[int]string{
	phoneText: "webchat", 2: "chat.photo", 3: "chat.photo", 4: "chat.photo", 6: "chat.voice", 10: "chat.sticker",
	12: "chat.recommended", 18: "chat.location.new", 19: "chat.video.msg", 22: "share.file", 23: "chat.gif", 25: "chat.video.msg",
	26: "group.poll", 31: "chat.photo",
}

const (
	phoneText     = 0
	phoneDeleted  = 33
	phoneRecalled = 36
)

func syncedMessage(uid model.ID, chat SyncedConversation, m msgsync.Message, ids map[string]model.ID) SyncedMessage {
	usual := func(id string) model.ID {
		if id == string(model.MentionAll) {
			return model.MentionAll
		}
		return ids[id]
	}
	sender := usual(m.SenderID)
	data := model.MessageData{
		MsgID: m.MsgID, CliMsgID: m.CliMsgID, UIDFrom: sender, IDTo: chat.ThreadID, TS: m.TS, TTL: model.Int(m.Meta.TTL),
		MsgType: cmp.Or(syncedTypes[m.Type], fmt.Sprintf("phone.%d", m.Type)), Content: model.Content{Text: m.Content},
	}
	if chat.Type == model.ThreadUser && sender != uid {
		data.IDTo = uid
	}
	if m.Type == phoneText && (len(m.Meta.Attachments) == 0 || m.Meta.Attachments[0].Action != "rtf") {
		// The phone puts the text into an attachment too.
		if data.Content.Text == "" && len(m.Meta.Attachments) > 0 {
			data.Content.Text = m.Meta.Attachments[0].Title
		}
	} else if len(m.Meta.Attachments) > 0 {
		// The same names as in a live event.
		a := m.Meta.Attachments[0]
		object, err := wire.EncodeJSON(map[string]any{
			"title": cmp.Or(a.Title, m.Content), "description": a.Description, "href": a.Href, "thumb": a.Thumb,
			"params": a.Params, "action": a.Action, "type": a.Type, "childnumber": a.ChildNumber,
			"id": a.ID, "catId": a.CatID,
		})
		if err == nil {
			data.Content = model.Content{Object: object}
		}
	} else if text := strings.TrimSpace(m.Content); strings.HasPrefix(text, "{") && json.Valid([]byte(text)) {
		data.Content = model.Content{Object: json.RawMessage(text)}
	}
	for _, mention := range m.Meta.Mentions {
		data.Mentions = append(data.Mentions, model.ReceivedMention{
			UID: usual(mention.UID), Pos: model.Int(mention.Pos), Len: model.Int(mention.Len), Type: model.Int(mention.Type),
		})
	}
	if q := m.Meta.Quote; q != nil {
		data.Quote = &model.QuotedMessage{
			OwnerID: usual(q.OwnerID), CliMsgID: q.CliMsgID, GlobalMsgID: q.MsgID, CliMsgType: model.Int(q.CliMsgType),
			TS: q.TS, Msg: q.Text, Attach: q.Attach, FromD: q.FromName, TTL: model.Int(q.TTL),
		}
	}
	return SyncedMessage{
		Message:   model.Message{Type: chat.Type, ThreadID: chat.ThreadID, IsSelf: sender != "" && sender == uid, Data: data},
		PhoneType: m.Type, Status: m.Status, Recalled: m.Type == phoneDeleted || m.Type == phoneRecalled,
	}
}

// syncRun is one SyncMessages. It makes several requests, one after the other.
type syncRun struct {
	c       *Client
	live    *liveConnection
	options SyncMessagesOptions
	session *SyncSession
	begun   bool // the connection was there
}

// list gets the chats.
func (r *syncRun) list(ctx context.Context) error {
	s := r.session
	parts, err := r.request(ctx, "conversation", 0, []syncQuery{{From: s.from, To: syncForever, Limit: syncNoLimit}})
	if err != nil {
		return err
	}
	chats := map[string]msgsync.Conversation{}
	for _, part := range parts {
		list, err := msgsync.ReadConversations(part)
		if err != nil {
			return err
		}
		for _, chat := range list {
			chats[chat.Partition()] = chat
		}
	}
	names := slices.SortedFunc(maps.Keys(chats), func(a, b string) int {
		return cmp.Or(chats[b].LastTS.Time().Compare(chats[a].LastTS.Time()), strings.Compare(a, b))
	})
	if r.options.Choose != nil {
		if names, err = r.choose(ctx, chats, names); err != nil {
			return err
		}
	} else if most := r.options.MaxConversations; most > 0 && len(names) > most {
		names = names[:most]
	}
	maps.DeleteFunc(chats, func(name string, _ msgsync.Conversation) bool { return !slices.Contains(names, name) })
	s.chats, s.names, s.listed = chats, names, true
	return nil
}

// choose lets the caller pick from the chats. Those that Zalo doesn't know have no id to pick them by.
func (r *syncRun) choose(ctx context.Context, chats map[string]msgsync.Conversation, names []string) ([]string, error) {
	ids, err := r.c.usualIDs(ctx, chats, nil)
	if err != nil {
		return nil, err
	}
	type chat struct {
		kind model.ThreadType
		id   model.ID
	}
	var all []SyncedConversation
	for _, name := range names {
		all = append(all, syncedConversation(r.c.s.UID, chats[name], nil, ids))
	}
	chosen, err := r.options.Choose(ctx, slices.Clone(all))
	if err != nil {
		return nil, err
	}
	wanted := map[chat]bool{}
	for _, c := range chosen {
		wanted[chat{c.Type, c.ThreadID}] = c.ThreadID != ""
	}
	var some []string
	for i, c := range all {
		if wanted[chat{c.Type, c.ThreadID}] {
			some = append(some, names[i])
		}
	}
	return some, nil
}

// fill gets the messages of the next chats.
func (r *syncRun) fill(ctx context.Context, names []string) error {
	s := r.session
	queries := make([]syncQuery, len(names))
	for i, name := range names {
		queries[i] = syncQuery{Partition: name, From: s.from, To: s.chats[name].LastTS.Time().UnixMilli(), Limit: syncNoLimit}
	}
	parts, err := r.request(ctx, "message", 2, queries)
	for asked := 1; errors.Is(err, errSyncForgotten) && asked < syncMaxAsks; asked++ {
		parts, err = r.request(ctx, "message", 2, queries)
	}
	if err != nil {
		return err
	}
	for _, part := range parts {
		lists, err := msgsync.ReadMessages(part)
		if err != nil {
			return err
		}
		for name, list := range lists {
			s.messages[name] = append(s.messages[name], list...)
			s.count += len(list)
		}
	}
	s.done += len(names)
	return nil
}

type syncQuery struct {
	Partition string `json:"partition"`
	From      int64  `json:"from"`
	To        int64  `json:"to"`
	Limit     int64  `json:"limit"`
}

type syncBatch struct {
	// Numbers and flags come as 1, "1" or true.
	Idx       *model.Int `json:"idx"`
	IsLast    model.Int  `json:"isLast"`
	Err       model.Int  `json:"err"`
	ErrorCode model.Int  `json:"errorCode"`
	MsgURL    string     `json:"msgUrl"`
	// BatchType is 1 for messages and 2 for the part with the keys for them.
	BatchType model.Int `json:"batchType"`
	Status    model.Int `json:"status"`
}

const batchKeys = 2

type syncSignal struct {
	act   string
	batch syncBatch
}

// request asks the phone for one list and returns its parts, decrypted and unpacked.
func (r *syncRun) request(ctx context.Context, kind string, priority int, queries []syncQuery) ([][]byte, error) {
	ephemeral, err := msgsync.NewKey()
	if err != nil {
		return nil, err
	}
	id := rand.Text() + rand.Text()[:6]
	signals, ended, down := make(chan syncSignal, 16), make(chan struct{}), make(chan struct{})
	defer close(ended)
	r.live.mu.Lock()
	r.live.syncs[id] = syncWatcher{down: down, signal: func(act string, data model.JSONText) {
		signal := syncSignal{act: act}
		if wire.DecodeJSON(data, &signal.batch) != nil {
			return
		}
		select {
		case signals <- signal:
		case <-ended:
		}
	}}
	r.live.mu.Unlock()
	defer func() {
		r.live.mu.Lock()
		delete(r.live.syncs, id)
		r.live.mu.Unlock()
	}()

	reason := 2 // failed
	defer func() {
		select {
		case <-down:
			return
		default:
		}
		// Let go of the phone in any other case. It doesn't matter whether that works.
		_, _ = r.live.ask(context.WithoutCancel(ctx), cmdSyncEnd, map[string]any{"syncId": id, "toDevice": 0, "reason": reason}, syncEndTimeout)
	}()
	answer, err := r.live.ask(ctx, cmdSync, map[string]any{
		"syncId": id, "syncType": 0, "ek": msgsync.PublicKey(ephemeral), "ik": msgsync.PublicKey(r.session.identity), "toDevice": 0,
		"tempKey": "", "deviceName": r.options.DeviceName, "ver": 1, "ussidx": r.session.index,
		"req": map[string]any{"type": kind, "priority": priority, "queries": queries, "batchSize": syncBatchSize},
	}, syncAskTimeout)
	if errors.Is(err, errs.ErrNotListening) && r.begun {
		return nil, errs.ErrDisconnected // between two requests
	}
	r.session.index++
	r.begun = true
	if err != nil {
		return nil, err
	}
	var accepted struct {
		Err model.Int `json:"err"`
	}
	if _ = wire.DecodeJSON(answer, &accepted); accepted.Err != 0 {
		return nil, &errs.APIError{Code: int(accepted.Err), Message: "sync refused"}
	}
	batches, err := r.collect(ctx, id, signals, down)
	if err != nil {
		return nil, err
	}
	reason = 1 // done
	plain, failed, err := r.read(ctx, batches, ephemeral)
	if err != nil {
		select {
		case <-down: // the files can't be fetched because the whole network is down
			return nil, fmt.Errorf("%w: %w", errs.ErrDisconnected, err)
		default:
			return nil, err
		}
	}
	r.session.failed += failed
	return plain, nil
}

// collect waits until the phone has sent everything, and returns it in order.
func (r *syncRun) collect(ctx context.Context, id string, signals <-chan syncSignal, down <-chan struct{}) ([]syncBatch, error) {
	batches, total, woken, asleep := map[int]syncBatch{}, -1, false, false
	silence := errs.ErrSyncNoAnswer
	timer := time.NewTimer(r.options.ConfirmTimeout)
	defer timer.Stop()
	wait := func(d time.Duration, err error) {
		silence = err
		timer.Reset(d)
	}
	for total < 0 || len(batches) < total {
		var signal syncSignal
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-timer.C:
			return nil, silence
		case signal = <-signals:
		case <-down:
			// What came before the end still counts: the parts themselves don't need the connection.
			select {
			case signal = <-signals:
			default:
				return nil, errs.ErrDisconnected
			}
		}
		batch := signal.batch
		switch signal.act {
		case "transfer_status":
			status := SyncDeviceStatus(batch.Status)
			r.options.OnProgress(SyncProgress{DeviceStatus: status})
			if err := syncDeviceErrors[status]; err != nil {
				return nil, err
			}
			switch status {
			case SyncDeviceWaitingConfirm:
				wait(r.options.ConfirmTimeout, errs.ErrSyncNotConfirmed)
			case SyncDeviceIdle:
				wait(r.options.ConfirmTimeout, errs.ErrSyncNoAnswer)
				asleep = true
				if !woken {
					woken = true
					_, _ = r.live.ask(ctx, cmdSyncWakeUp, map[string]any{"syncId": id, "toDevice": 0}, syncEndTimeout)
				}
			case SyncDeviceActive:
				if asleep && r.session.listed {
					// A phone that was asleep when it was asked for messages doesn't send them when it is back. For the list
					// it may first ask its owner, and that must not begin anew.
					wait(syncForgottenTimeout, errSyncForgotten)
				} else {
					wait(r.options.BatchTimeout, errSyncStopped)
				}
			default:
				wait(r.options.BatchTimeout, errSyncStopped)
			}
			continue
		case "transfer_error":
			batch.Err = cmp.Or(batch.ErrorCode, batch.Err, -1)
		case "upload_batch":
			batch.Err = cmp.Or(batch.Err, batch.ErrorCode)
		default:
			continue
		}
		if batch.Err != 0 && (batch.Idx == nil || batch.BatchType == batchKeys) {
			// Not about one part, or about the one that the others can't be read without.
			return nil, &errs.APIError{Code: int(batch.Err), Message: "the phone failed to send its data"}
		}
		if batch.Idx == nil {
			if batch.IsLast != 0 {
				total = len(batches) // nothing more comes
			}
			continue
		}
		index := int(*batch.Idx)
		batches[index] = batch
		if batch.IsLast != 0 {
			total = index + 1
		}
		wait(r.options.BatchTimeout, errSyncStopped)
	}
	ordered := make([]syncBatch, 0, len(batches))
	for _, i := range slices.Sorted(maps.Keys(batches)) {
		ordered = append(ordered, batches[i])
	}
	return ordered, nil
}

var (
	errSyncStopped   = errors.New("zalo: the phone stopped sending")
	errSyncForgotten = errors.New("zalo: the phone doesn't send what it was asked for")
)

// syncForgottenTimeout is how long a phone that is back may take to say that it goes on. It does so at once. A variable for the tests.
var syncForgottenTimeout = 2 * time.Second

func (r *syncRun) read(ctx context.Context, batches []syncBatch, ephemeral *ecdh.PrivateKey) (plain [][]byte, failed int, err error) {
	var keys, messages [][]byte
	for _, batch := range batches {
		if batch.Err != 0 || batch.MsgURL == "" {
			failed++
			continue
		}
		answer, err := r.c.s.Do(ctx, session.Request{Method: http.MethodGet, URL: batch.MsgURL, Bare: true})
		if err != nil {
			return nil, 0, fmt.Errorf("zalo: a file of the phone can't be fetched: %w", err)
		}
		if err := answer.Check(); err != nil {
			return nil, 0, fmt.Errorf("zalo: a file of the phone can't be fetched: %w", err)
		}
		parts, err := msgsync.Parts(answer.Body)
		if err != nil {
			return nil, 0, fmt.Errorf("zalo: a file of the phone can't be read: %w", err)
		}
		if batch.BatchType == batchKeys {
			keys = append(keys, parts...)
		} else {
			messages = append(messages, parts...)
		}
	}
	var opened *msgsync.Session
	for _, part := range keys {
		s, data, err := msgsync.OpenMetadata(part, r.session.identity, ephemeral)
		if err != nil {
			return nil, 0, fmt.Errorf("zalo: the phone's keys can't be opened: %w", err)
		}
		if opened = s; len(data) > 0 {
			plain = append(plain, data)
		}
	}
	for _, part := range messages {
		if opened == nil {
			return nil, 0, errors.New("zalo: the phone didn't send the keys for its data")
		}
		data, err := opened.OpenMessage(part)
		if err != nil {
			return nil, 0, fmt.Errorf("zalo: the phone's data can't be decrypted: %w", err)
		}
		plain = append(plain, data)
	}
	for i := range plain {
		var err error
		if plain[i], err = msgsync.Unpack(plain[i]); err != nil {
			return nil, 0, fmt.Errorf("zalo: the phone's data can't be unpacked: %w", err)
		}
	}
	return plain, failed, nil
}
