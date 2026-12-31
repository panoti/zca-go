package api

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/panoti/zca-go/errs"
	"github.com/panoti/zca-go/internal/session"
	"github.com/panoti/zca-go/internal/wire"
	"github.com/panoti/zca-go/model"
)

// The commands of the live connection.
const (
	cmdKey             = 1
	cmdPing            = 2
	cmdUserMessages    = 501
	cmdUserReceipts    = 502
	cmdOldUserMessages = 510
	cmdOldGroupMsgs    = 511
	cmdGroupMessages   = 521
	cmdGroupReceipts   = 522
	cmdUserMessages2   = 551
	cmdControls        = 601
	cmdActions         = 602
	cmdOldReactions    = 610
	cmdOldGroupReacts  = 611
	cmdReactions       = 612
	cmdSync            = 590
	cmdSyncEnd         = 591
	cmdSyncWakeUp      = 592
	cmdDuplicate       = 3000
)

const (
	closeAbnormal  = 1006
	closeDuplicate = 3000
	closeKicked    = 3003

	defaultPing  = 3 * time.Minute
	dialTimeout  = 30 * time.Second
	writeTimeout = 30 * time.Second
	minReadLimit = 64 << 20
)

// stableAfter is how long a connection must last before earlier failures no longer count.
var stableAfter = 5 * time.Minute

// liveConnection is one run of Listen.
type liveConnection struct {
	c      *Client
	cancel context.CancelCauseFunc
	events *eventQueue

	mu     sync.Mutex
	conn   *websocket.Conn // nil while not connected
	key    string
	nextID int
	// asked are the requests that wait for an answer, by their id.
	asked map[string]chan liveAnswer
	// syncs are the running requests to the phone, by their id.
	syncs map[string]syncWatcher
}

// syncWatcher is told what happens to a request to the phone.
type syncWatcher struct {
	signal func(act string, data model.JSONText)
	down   chan struct{} // closed when the connection ends
}

// liveAnswer is Zalo's answer to a request of the live connection.
type liveAnswer struct {
	err  error
	data json.RawMessage
}

// Listen opens the live connection and calls handler for every event, one after the other, until something ends it. It
// connects again by itself where Zalo's own rules allow it, and returns why it ended:
//
//   - errs.ErrKicked: Zalo Web was opened elsewhere. Don't call Listen again on your own.
//   - errs.ErrSessionRefused: a new QR login is needed.
//   - *errs.CloseError: the connection failed too often. Try again later.
//   - ctx.Err() or errs.ErrLoggedOut: it was asked to stop.
//
// The handler can take its time and can make calls: events wait for it. All events that arrived are handled before
// Listen returns.
func (c *Client) Listen(ctx context.Context, handler func(model.Event)) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	live := &liveConnection{
		c: c, cancel: cancel, events: newEventQueue(),
		asked: map[string]chan liveAnswer{}, syncs: map[string]syncWatcher{},
	}
	c.mu.Lock()
	if c.live != nil {
		c.mu.Unlock()
		return errs.ErrAlreadyListening
	}
	c.live = live
	c.mu.Unlock()

	done := make(chan struct{})
	go func() {
		defer close(done)
		live.events.handle(handler)
	}()
	err := live.run(ctx)
	c.mu.Lock()
	c.live = nil
	c.mu.Unlock()
	live.events.close()
	<-done
	return err
}

func (c *Client) stopListening(cause error) {
	if live := c.currentLive(); live != nil {
		live.cancel(cause)
	}
}

func (c *Client) currentLive() *liveConnection {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.live
}

// run connects again and again until it may not.
func (l *liveConnection) run(ctx context.Context) error {
	rules := l.c.s.Settings.Features.Socket
	addresses := l.c.s.SocketURLs
	tries, address := map[int]int{}, 0
	for {
		start := time.Now()
		end := l.connect(ctx, addresses[address], rules)
		if ctx.Err() != nil {
			return context.Cause(ctx)
		}
		var closed *errs.CloseError
		if !errors.As(end, &closed) {
			return end
		}
		l.c.s.Log.Info("zalo: live connection closed", "code", closed.Code)
		if closed.Code == closeDuplicate || closed.Code == closeKicked {
			return errs.ErrKicked
		}
		if time.Since(start) >= stableAfter {
			clear(tries)
		}
		retry := rules.Retries[strconv.Itoa(closed.Code)]
		if !slices.Contains(rules.CloseAndRetryCodes, closed.Code) || tries[closed.Code] >= retry.Max {
			return closed
		}
		wait := time.Duration(0)
		if len(retry.Times) > 0 {
			wait = time.Duration(retry.Times[min(tries[closed.Code], len(retry.Times)-1)]) * time.Millisecond
		}
		tries[closed.Code]++
		if slices.Contains(rules.RotateErrorCodes, closed.Code) && address < len(addresses)-1 {
			address++
		}
		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		case <-time.After(wait):
		}
	}
}

// connect runs one connection until it ends. The error is a *errs.CloseError unless there is no point in going on.
func (l *liveConnection) connect(ctx context.Context, address string, rules session.SocketSettings) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	conn, err := l.dial(ctx, address)
	if err != nil {
		return err
	}
	defer conn.CloseNow()
	conn.SetReadLimit(max(int64(rules.MaxMsgSize), minReadLimit))

	connected := false
	var helpers sync.WaitGroup
	defer helpers.Wait()
	defer cancel()
	// Reading with ctx would cut the connection when it ends. This says goodbye first.
	helpers.Go(func() {
		<-ctx.Done()
		_ = conn.Close(websocket.StatusNormalClosure, "")
	})
	err = l.read(context.WithoutCancel(ctx), conn, func(key string) {
		l.mu.Lock()
		l.conn, l.key = conn, key
		l.mu.Unlock()
		if !connected {
			connected = true
			helpers.Go(func() { l.ping(ctx, conn, time.Duration(rules.PingInterval)*time.Millisecond) })
			l.events.add(&model.Connected{})
		}
	})
	l.mu.Lock()
	l.conn, l.key = nil, ""
	for id, answer := range l.asked {
		answer <- liveAnswer{err: errs.ErrDisconnected}
		delete(l.asked, id)
	}
	for id, sync := range l.syncs {
		close(sync.down)
		delete(l.syncs, id)
	}
	l.mu.Unlock()
	closed := &errs.CloseError{Code: closeAbnormal, Err: err}
	var frame websocket.CloseError
	if errors.As(err, &frame) {
		closed = &errs.CloseError{Code: int(frame.Code), Reason: frame.Reason}
	} else if errors.Is(err, errs.ErrKicked) {
		closed = &errs.CloseError{Code: closeDuplicate}
	}
	if connected {
		l.events.add(&model.Disconnected{Code: closed.Code, Reason: closed.Reason})
	}
	return closed
}

func (l *liveConnection) dial(ctx context.Context, address string) (*websocket.Conn, error) {
	s := l.c.s
	address, err := s.AddVersion(address)
	if err != nil {
		return nil, err
	}
	address += "&t=" + strconv.FormatInt(s.Now().UnixMilli(), 10)
	// The cookies are read at every connect, since Zalo changes them. They are those of chat.zalo.me, not of this host.
	web, _ := http.NewRequest(http.MethodGet, webReferer, nil)
	for _, cookie := range s.Jar.Cookies(web.URL) {
		web.AddCookie(cookie)
	}
	header := http.Header{
		"Accept-Language": {"en-US,en;q=0.9"},
		"Cache-Control":   {"no-cache"},
		"Pragma":          {"no-cache"},
		"Origin":          {"https://chat.zalo.me"},
		"User-Agent":      {s.UserAgent},
	}
	if cookies := web.Header.Get("Cookie"); cookies != "" {
		header.Set("Cookie", cookies)
	}
	ctx, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()
	conn, answer, err := websocket.Dial(ctx, address, &websocket.DialOptions{
		HTTPClient: &http.Client{Transport: s.Transport}, HTTPHeader: header, CompressionMode: websocket.CompressionDisabled,
	})
	if err == nil {
		return conn, nil
	}
	if answer != nil {
		refused := &errs.APIError{Status: answer.StatusCode}
		if isUnauthorized(answer.StatusCode) {
			return nil, refuse(refused)
		}
		return nil, &errs.CloseError{Code: closeAbnormal, Err: refused}
	}
	return nil, &errs.CloseError{Code: closeAbnormal, Err: session.WithoutURL(err)}
}

// read handles frames until the connection ends. onKey is called when events can be decrypted.
func (l *liveConnection) read(ctx context.Context, conn *websocket.Conn, onKey func(string)) error {
	for {
		kind, frame, err := conn.Read(ctx)
		if err != nil {
			return err
		}
		if kind != websocket.MessageBinary {
			continue
		}
		header, body, err := wire.UnpackFrame(frame)
		if err != nil || len(body) == 0 {
			continue
		}
		switch {
		case header.Cmd == cmdDuplicate && header.SubCmd == 0:
			_ = conn.Close(closeDuplicate, "")
			return errs.ErrKicked
		case header.Cmd == cmdKey && header.SubCmd == 1:
			var event wire.Event
			if wire.DecodeJSON(body, &event) == nil && event.Key != "" {
				onKey(event.Key)
			}
		case isEventFrame(header):
			l.readEvent(header, body)
		case header.Cmd == cmdSync || header.Cmd == cmdSyncEnd || header.Cmd == cmdSyncWakeUp:
			l.readAnswer(body)
		}
	}
}

func isEventFrame(h wire.Header) bool {
	switch h.Cmd {
	case cmdUserMessages, cmdUserMessages2, cmdGroupMessages, cmdControls, cmdActions, cmdUserReceipts, cmdGroupReceipts:
		return h.SubCmd == 0
	case cmdOldUserMessages, cmdOldGroupMsgs:
		return h.SubCmd == 1
	case cmdReactions, cmdOldReactions, cmdOldGroupReacts:
		return true
	}
	return false
}

// eventData has the lists of all commands. A frame has one or two of them.
type eventData struct {
	Msgs        []json.RawMessage `json:"msgs"`
	GroupMsgs   []json.RawMessage `json:"groupMsgs"`
	Controls    []json.RawMessage `json:"controls"`
	Actions     []json.RawMessage `json:"actions"`
	Reacts      []json.RawMessage `json:"reacts"`
	ReactGroups []json.RawMessage `json:"reactGroups"`
	Delivereds  []json.RawMessage `json:"delivereds"`
	Seens       []json.RawMessage `json:"seens"`
	GroupSeens  []json.RawMessage `json:"groupSeens"`

	ClearUnreads []json.RawMessage `json:"clearUnreads"`
	More         model.Int         `json:"more"`
	LastActionID model.ID          `json:"lastActionId"`
}

// readEvent decrypts a frame and reports what is in it. Something unreadable is logged and left out; the rest goes on.
func (l *liveConnection) readEvent(header wire.Header, body []byte) {
	log := l.c.s.Log.With("cmd", header.Cmd)
	var event wire.Event
	if err := wire.DecodeJSON(body, &event); err != nil {
		log.Warn("zalo: unreadable frame")
		return
	}
	l.mu.Lock()
	key := l.key
	l.mu.Unlock()
	text, err := wire.OpenEvent(event, key)
	if err != nil {
		log.Warn("zalo: unreadable event", "error", err)
		return
	}
	var frame struct {
		Data eventData `json:"data"`
	}
	if err := wire.DecodeJSON(text, &frame); err != nil {
		log.Warn("zalo: event is not the JSON we expect")
		return
	}
	uid, data := l.c.s.UID, frame.Data
	switch header.Cmd {
	case cmdUserMessages, cmdUserMessages2:
		l.addMessages(data.Msgs, model.ThreadUser)
	case cmdGroupMessages:
		l.addMessages(data.GroupMsgs, model.ThreadGroup)
	case cmdOldUserMessages:
		l.addOldMessages(data.Msgs, model.ThreadUser)
	case cmdOldGroupMsgs:
		l.addOldMessages(data.GroupMsgs, model.ThreadGroup)
	case cmdReactions:
		for _, reaction := range decodeEach[model.ReactionData](data.Reacts) {
			l.events.add(model.NewReaction(uid, reaction, false))
		}
		for _, reaction := range decodeEach[model.ReactionData](data.ReactGroups) {
			l.events.add(model.NewReaction(uid, reaction, true))
		}
	case cmdOldReactions, cmdOldGroupReacts:
		old := &model.OldReactions{IsGroup: header.Cmd == cmdOldGroupReacts, More: data.More != 0, LastActionID: data.LastActionID}
		for _, reaction := range decodeEach[model.ReactionData](append(data.Reacts, data.ReactGroups...)) {
			old.Reactions = append(old.Reactions, model.NewReaction(uid, reaction, old.IsGroup))
		}
		l.events.add(old)
	case cmdUserReceipts:
		l.addReceipts(data.Delivereds, data.Seens, model.ThreadUser)
	case cmdGroupReceipts:
		l.addReceipts(data.Delivereds, data.GroupSeens, model.ThreadGroup)
	case cmdActions:
		l.addTyping(data.Actions)
	case cmdControls:
		l.addControls(data.Controls)
	}
	switch header.Cmd {
	case cmdReactions, cmdOldReactions, cmdOldGroupReacts, cmdActions, cmdControls:
		// There clearUnreads are about reactions.
	default:
		if seen := readLastSeen(data.ClearUnreads); len(seen) > 0 {
			l.events.add(&model.ReadElsewhere{Chats: seen})
		}
	}
}

// lastSeenFolders are entries about folders and tabs of Zalo Web, not about a chat.
const lastSeenFolders = 2

func readLastSeen(list []json.RawMessage) []model.LastSeen {
	var seen []model.LastSeen
	for _, data := range decodeEach[struct {
		Type         model.Int `json:"type"`
		IDTo         model.ID  `json:"idTo"`
		IsGroup      model.Int `json:"isGroup"`
		LastMsgID    model.ID  `json:"lastMsgId"`
		LastCliMsgID model.ID  `json:"lastCliMsgId"`
	}](list) {
		if data.Type == lastSeenFolders || data.IDTo == "" || data.LastMsgID == "" || data.LastMsgID == "0" {
			continue
		}
		chat := model.LastSeen{Type: model.ThreadUser, ThreadID: data.IDTo, MsgID: data.LastMsgID, CliMsgID: data.LastCliMsgID}
		if data.IsGroup != 0 {
			chat.Type = model.ThreadGroup
		}
		seen = append(seen, chat)
	}
	return seen
}

func decodeEach[T any](list []json.RawMessage) []T {
	values := make([]T, 0, len(list))
	for _, raw := range list {
		var value T
		if wire.DecodeJSON(raw, &value) == nil {
			values = append(values, value)
		}
	}
	return values
}

func (l *liveConnection) addMessages(list []json.RawMessage, threadType model.ThreadType) {
	for _, data := range decodeEach[model.MessageData](list) {
		if undo, ok := model.NewUndo(l.c.s.UID, data, threadType == model.ThreadGroup); ok {
			l.events.add(undo)
		} else {
			l.events.add(model.NewMessage(l.c.s.UID, data, threadType))
		}
	}
}

func (l *liveConnection) addOldMessages(list []json.RawMessage, threadType model.ThreadType) {
	old := &model.OldMessages{Type: threadType}
	for _, data := range decodeEach[model.MessageData](list) {
		old.Messages = append(old.Messages, model.NewMessage(l.c.s.UID, data, threadType))
	}
	l.events.add(old)
}

func (l *liveConnection) addReceipts(delivereds, seens []json.RawMessage, threadType model.ThreadType) {
	if len(delivereds) > 0 {
		event := &model.DeliveredMessages{}
		for _, data := range decodeEach[model.DeliveredData](delivereds) {
			event.Messages = append(event.Messages, model.NewDelivered(l.c.s.UID, data, threadType))
		}
		l.events.add(event)
	}
	if len(seens) > 0 {
		event := &model.SeenMessages{}
		for _, data := range decodeEach[model.SeenData](seens) {
			event.Messages = append(event.Messages, model.NewSeen(l.c.s.UID, data, threadType))
		}
		l.events.add(event)
	}
}

func (l *liveConnection) addTyping(list []json.RawMessage) {
	for _, action := range decodeEach[struct {
		ActType string `json:"act_type"`
		Act     string `json:"act"`
		Data    string `json:"data"`
	}](list) {
		var data model.TypingData
		if action.ActType != "typing" || wire.DecodeJSON([]byte("{"+action.Data+"}"), &data) != nil {
			continue
		}
		switch action.Act {
		case "typing":
			l.events.add(&model.Typing{Type: model.ThreadUser, ThreadID: data.UID, Data: data})
		case "gtyping":
			l.events.add(&model.Typing{Type: model.ThreadGroup, ThreadID: data.GID, Data: data})
		}
	}
}

func (l *liveConnection) addControls(list []json.RawMessage) {
	for _, control := range decodeEach[struct {
		Content struct {
			ActType string         `json:"act_type"`
			Act     string         `json:"act"`
			FileID  model.ID       `json:"fileId"`
			Data    model.JSONText `json:"data"`
			Content model.JSONText `json:"content"` // in place of Data, for mark_unread
		} `json:"content"`
	}](list) {
		content := control.Content
		switch content.ActType {
		case "file_done":
			var file struct {
				URL string `json:"url"`
			}
			_ = json.Unmarshal(content.Data, &file)
			l.c.uploads.arrived(content.FileID, file.URL)
			l.events.add(&model.UploadAttachment{FileURL: file.URL, FileID: content.FileID})
		case "voice_aac_success":
			// The numbers are the kinds of file: 5 is AMR, which older apps play, and 6 is AAC.
			var voice struct {
				AMR string `json:"5"`
				AAC string `json:"6"`
			}
			_ = json.Unmarshal(content.Data, &voice)
			address := cmp.Or(voice.AAC, voice.AMR)
			l.c.uploads.arrived(content.FileID, address)
			l.events.add(&model.UploadAttachment{FileURL: address, FileID: content.FileID})
		case "group":
			// Zalo sends "join" and "join_reject" when an admin lets someone in. The second one is wrong.
			if content.Act != "join_reject" {
				l.events.add(model.NewGroupEvent(l.c.s.UID, content.Act, content.Data))
			}
		case "fr":
			// Zalo sends "req" and "req_v2" for the same friend request.
			if content.Act != "req" {
				l.events.add(model.NewFriendEvent(l.c.s.UID, content.Act, content.Data))
			}
		case "sticker":
			var changed model.StickersChanged
			if content.Act == "sync" && wire.DecodeJSON(content.Data, &changed) == nil && changed.Version != 0 {
				l.events.add(&changed)
			}
		case "mute":
			l.addMute(content.Act, content.Data)
		case "mark_unread":
			l.addUnreadMarks(content.Act, content.Content)
		case "pinned_convers":
			l.addPinnedChats(content.Act, content.Data)
		case "transfer_sync2":
			var of struct {
				SyncID string `json:"syncId"`
			}
			_ = wire.DecodeJSON(content.Data, &of)
			l.mu.Lock()
			sync, ok := l.syncs[of.SyncID]
			l.mu.Unlock()
			if ok {
				sync.signal(content.Act, content.Data)
			}
			l.events.add(&model.SyncEvent{Act: content.Act, Data: content.Data})
		}
	}
}

func (l *liveConnection) addMute(act string, data model.JSONText) {
	var mute struct {
		ToID       model.ID        `json:"toId"`
		MuteType   model.Int       `json:"muteType"` // 1 a person, 2 a group
		Duration   model.Int       `json:"duration"`
		SystemTime model.Timestamp `json:"systemTime"`
	}
	if act != "set" && act != "unset" || wire.DecodeJSON(data, &mute) != nil || mute.ToID == "" {
		return
	}
	changed := &model.MuteChanged{Type: model.ThreadUser, ThreadID: mute.ToID, Muted: act == "set"}
	if mute.MuteType != 1 {
		changed.Type = model.ThreadGroup
	}
	if changed.Muted {
		changed.Until = muteEnd(mute.SystemTime, mute.Duration)
		if !changed.Until.IsZero() && !changed.Until.After(l.c.s.Now()) {
			return // the end of it comes as an event of its own
		}
	}
	l.events.add(changed)
}

func (l *liveConnection) addPinnedChats(act string, data model.JSONText) {
	var pins struct {
		PinIDs []model.ID `json:"pinIds"`
		Action model.Int  `json:"action"`
	}
	if act != "update" || wire.DecodeJSON(data, &pins) != nil {
		return
	}
	changed := &model.PinnedChatsChanged{Pinned: pins.Action == 1}
	for _, id := range pins.PinIDs {
		if group, ok := strings.CutPrefix(string(id), "g"); ok {
			changed.Groups = append(changed.Groups, model.ID(group))
		} else if user := strings.TrimPrefix(string(id), "u"); user != "" {
			changed.Users = append(changed.Users, model.ID(user))
		}
	}
	if len(changed.Users)+len(changed.Groups) > 0 {
		l.events.add(changed)
	}
}

func (l *liveConnection) addUnreadMarks(act string, content model.JSONText) {
	changed := &model.UnreadMarkChanged{Marked: act == "add"}
	switch act {
	case "add":
		var marks UnreadMarks
		if wire.DecodeJSON(content, &marks) != nil {
			return
		}
		for _, mark := range marks.ConvsUser {
			changed.Users = append(changed.Users, mark.ID)
		}
		for _, mark := range marks.ConvsGroup {
			changed.Groups = append(changed.Groups, mark.ID)
		}
	case "remove":
		var marks struct {
			ConvsUser  []model.ID `json:"convsUser"`
			ConvsGroup []model.ID `json:"convsGroup"`
		}
		if wire.DecodeJSON(content, &marks) != nil {
			return
		}
		changed.Users, changed.Groups = marks.ConvsUser, marks.ConvsGroup
	default:
		return
	}
	none := func(id model.ID) bool { return id == "" }
	changed.Users, changed.Groups = slices.DeleteFunc(changed.Users, none), slices.DeleteFunc(changed.Groups, none)
	if len(changed.Users)+len(changed.Groups) > 0 {
		l.events.add(changed)
	}
}

func (l *liveConnection) ping(ctx context.Context, conn *websocket.Conn, interval time.Duration) {
	if interval <= 0 {
		interval = defaultPing
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			frame, err := wire.PackFrame(wire.Header{Version: 1, Cmd: cmdPing, SubCmd: 1}, map[string]int64{"eventId": l.c.s.Now().UnixMilli()})
			if err != nil || write(ctx, conn, frame) != nil {
				return // the reader sees the broken connection too
			}
		}
	}
}

func write(ctx context.Context, conn *websocket.Conn, frame []byte) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return conn.Write(ctx, websocket.MessageBinary, frame)
}

// RequestOldMessages asks for the messages of all chats with people, or of all groups, that came after lastMsgID, oldest
// first. Empty means all that Zalo keeps for this session: in our tests nothing from before its QR login. Use it to catch up
// after being offline. The answer comes through Listen as *model.OldMessages.
func (c *Client) RequestOldMessages(ctx context.Context, threadType model.ThreadType, lastMsgID model.ID) error {
	return c.requestOld(ctx, map[model.ThreadType]uint16{model.ThreadUser: cmdOldUserMessages, model.ThreadGroup: cmdOldGroupMsgs}[threadType], lastMsgID)
}

// RequestOldReactions is RequestOldMessages for reactions. The answer is a *model.OldReactions. Reactions have ids of their
// own: lastActionID is the one of an earlier answer, not the id of a message as the name in zca-js says. Empty or "1", which
// is what Zalo Web sends in a new session, means from the start.
func (c *Client) RequestOldReactions(ctx context.Context, threadType model.ThreadType, lastActionID model.ID) error {
	return c.requestOld(ctx, map[model.ThreadType]uint16{model.ThreadUser: cmdOldReactions, model.ThreadGroup: cmdOldGroupReacts}[threadType], lastActionID)
}

func (c *Client) requestOld(ctx context.Context, cmd uint16, lastID model.ID) error {
	live := c.currentLive()
	if live == nil {
		return errs.ErrNotListening
	}
	live.mu.Lock()
	conn, id := live.conn, live.nextID
	if conn != nil {
		live.nextID++
	}
	live.mu.Unlock()
	if conn == nil {
		return errs.ErrNotListening
	}
	body := map[string]any{"first": true, "lastId": nil, "preIds": []string{}, "req_id": "req_" + strconv.Itoa(id)}
	if lastID != "" {
		body["lastId"] = lastID
	}
	frame, err := wire.PackFrame(wire.Header{Version: 1, Cmd: cmd, SubCmd: 1}, body)
	if err != nil {
		return err
	}
	if err := write(ctx, conn, frame); err != nil {
		return errors.New("zalo: not sent: " + strings.TrimSpace(err.Error()))
	}
	return nil
}

// ask sends a request and waits for its answer. Only the commands of the sync have one.
func (l *liveConnection) ask(caller context.Context, cmd uint16, data any, timeout time.Duration) (json.RawMessage, error) {
	ctx, cancel := context.WithTimeout(caller, timeout)
	defer cancel()
	answer := make(chan liveAnswer, 1)
	l.mu.Lock()
	conn, id := l.conn, "req_"+strconv.Itoa(l.nextID)
	if conn != nil {
		l.nextID++
		l.asked[id] = answer
	}
	l.mu.Unlock()
	if conn == nil {
		return nil, errs.ErrNotListening
	}
	defer func() {
		l.mu.Lock()
		delete(l.asked, id)
		l.mu.Unlock()
	}()
	frame, err := wire.PackFrame(wire.Header{Version: 1, Cmd: cmd}, map[string]any{"data": data, "reqId": id})
	if err != nil {
		return nil, err
	}
	if err := write(ctx, conn, frame); err != nil {
		if caller.Err() != nil {
			return nil, caller.Err()
		}
		return nil, fmt.Errorf("%w: not sent: %s", errs.ErrDisconnected, strings.TrimSpace(err.Error()))
	}
	select {
	case a := <-answer:
		return a.data, a.err
	case <-ctx.Done():
		return nil, fmt.Errorf("zalo: no answer to request %d: %w", cmd, ctx.Err())
	}
}

func (l *liveConnection) readAnswer(body []byte) {
	var event wire.Event
	l.mu.Lock()
	key := l.key
	l.mu.Unlock()
	if err := wire.DecodeJSON(body, &event); err == nil && event.Encrypt != nil {
		if text, err := wire.OpenEvent(event, key); err == nil {
			body = text
		}
	}
	// The id and the data are inside "data" or next to it.
	var outer struct {
		session.Reply
		ReqID string         `json:"reqId"`
		Data  model.JSONText `json:"data"`
	}
	var inner struct {
		ReqID string `json:"reqId"`
	}
	if err := wire.DecodeJSON(body, &outer); err != nil {
		l.c.s.Log.Warn("zalo: unreadable answer")
		return
	}
	data := json.RawMessage(body)
	if len(outer.Data) > 0 && outer.Data[0] == '{' {
		data = json.RawMessage(outer.Data)
		_ = wire.DecodeJSON(data, &inner)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	id := cmp.Or(inner.ReqID, outer.ReqID)
	if id == "" && len(l.asked) == 1 {
		for id = range l.asked { // no other request can be meant
		}
	}
	if answer := l.asked[id]; answer != nil {
		answer <- liveAnswer{err: outer.Err(), data: data}
		delete(l.asked, id)
	}
}

// eventQueue lets the connection go on reading while the handler works. It has no limit: dropping messages is worse.
type eventQueue struct {
	mu     sync.Mutex
	ready  *sync.Cond
	events []model.Event
	closed bool
}

func newEventQueue() *eventQueue {
	q := &eventQueue{}
	q.ready = sync.NewCond(&q.mu)
	return q
}

func (q *eventQueue) add(event model.Event) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.events = append(q.events, event)
	q.ready.Signal()
}

func (q *eventQueue) close() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	q.ready.Signal()
}

// handle calls handler for every event until the queue is closed and empty.
func (q *eventQueue) handle(handler func(model.Event)) {
	for {
		q.mu.Lock()
		for len(q.events) == 0 && !q.closed {
			q.ready.Wait()
		}
		if len(q.events) == 0 {
			q.mu.Unlock()
			return
		}
		event := q.events[0]
		q.events = q.events[1:]
		q.mu.Unlock()
		handler(event)
	}
}
