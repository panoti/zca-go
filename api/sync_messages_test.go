package api

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"

	"github.com/panoti/zca-go/errs"
	"github.com/panoti/zca-go/internal/fakezalo"
	"github.com/panoti/zca-go/internal/msgsync"
	"github.com/panoti/zca-go/model"
)

func num(field int, value uint64) string {
	return string(binary.AppendUvarint(binary.AppendUvarint(nil, uint64(field)<<3), value))
}

func str(field int, value string) string {
	return string(binary.AppendUvarint(binary.AppendUvarint(nil, uint64(field)<<3|2), uint64(len(value)))) + value
}

func packed(t *testing.T, text string) []byte {
	encoder, err := zstd.NewWriter(nil)
	if err != nil {
		t.Fatal(err)
	}
	return encoder.EncodeAll([]byte(text), nil)
}

func file(parts ...[]byte) []byte {
	var all []byte
	for _, part := range parts {
		all = append(binary.LittleEndian.AppendUint32(all, uint32(len(part))), part...)
	}
	return all
}

// phone answers the requests for a sync, as a phone behind Zalo does.
type phone struct {
	t    *testing.T
	zalo *fakezalo.Server
	conn *fakezalo.Conn
	seen int
}

type phoneRequest struct {
	cmd     uint16
	reqID   string
	SyncID  string `json:"syncId"`
	EK, IK  string
	Reason  int
	Ussidx  int
	Request struct {
		Type    string
		Queries []syncQuery
	} `json:"req"`
}

// next waits for the next request and says yes to it.
func (p *phone) next(answer any) phoneRequest {
	p.t.Helper()
	var frame fakezalo.Frame
	waitFor(p.t, func() bool {
		frames := p.zalo.Frames()
		if len(frames) > p.seen {
			frame = frames[p.seen]
		}
		return len(frames) > p.seen
	})
	p.seen++
	var r phoneRequest
	raw, _ := json.Marshal(frame.Body["data"])
	if err := json.Unmarshal(raw, &r); err != nil {
		p.t.Fatal(err)
	}
	r.cmd, r.reqID = frame.Header.Cmd, frame.Body["reqId"].(string)
	p.conn.Send(r.cmd, 0, 2, map[string]any{"error_code": 0, "data": map[string]any{"reqId": r.reqID, "answer": answer, "err": answer}})
	return r
}

func (p *phone) signal(act string, data map[string]any) {
	// Zalo sends the data as text.
	text, _ := json.Marshal(data)
	p.conn.Send(cmdControls, 0, 2, map[string]any{"data": map[string]any{"controls": []any{map[string]any{
		"content": map[string]any{"act_type": "transfer_sync2", "act": act, "data": string(text)},
	}}}})
}

// send gives the phone's answer: keys and data are two files.
func (p *phone) send(r phoneRequest, lists ...string) {
	p.t.Helper()
	var messages [][]byte
	for _, list := range lists {
		messages = append(messages, packed(p.t, list))
	}
	metadata, sealed, err := msgsync.SealAnswer(r.IK, r.EK, nil, messages...)
	if err != nil {
		p.t.Fatal(err)
	}
	for i, content := range [][]byte{file(metadata), file(sealed...)} {
		place := "files.zalo.test/" + r.SyncID + "/" + string(rune('a'+i))
		p.zalo.Handle(place, func(w http.ResponseWriter, request *http.Request) {
			if request.Header.Get("Cookie") != "" || request.URL.RawQuery != "sig=a%2Fb&b=1" {
				p.t.Errorf("the file was asked for with cookies or another address: %q", request.URL.RawQuery)
			}
			_, _ = w.Write(content)
		})
		p.signal("upload_batch", map[string]any{
			"syncId": r.SyncID, "idx": i, "isLast": i, "err": 0, "msgUrl": "https://" + place + "?sig=a%2Fb&b=1",
			"batchType": 2 - i, "scopes": []any{},
		})
	}
}

func startPhone(t *testing.T) (*Client, *phone) {
	zalo := fakezalo.New(t)
	client, conn := connect(t, zalo)
	zalo.Answer("profile-test.chat.zalo.me/api/gid/decrypt", func(params map[string]any) (any, int) {
		found := map[string]string{}
		var ids []string
		_ = json.Unmarshal([]byte(params["globalUids"].(string)), &ids)
		for _, id := range ids {
			switch id {
			case "ME":
				found[id] = fakezalo.UID
			case "GONE":
			default:
				found[id] = "99900000000000" + strings.ToLower(id)
			}
		}
		return map[string]any{"data": found}, 0
	})
	return client, &phone{t: t, zalo: zalo, conn: conn}
}

func connect(t *testing.T, zalo *fakezalo.Server) (*Client, *fakezalo.Conn) {
	t.Helper()
	client := login(t, zalo)
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	listen(ctx, client)
	conn := zalo.Accept()
	waitFor(t, func() bool { return isConnected(client) })
	return client, conn
}

func isConnected(client *Client) bool {
	live := client.currentLive()
	if live == nil {
		return false
	}
	live.mu.Lock()
	defer live.mu.Unlock()
	return live.conn != nil
}

func TestSyncMessages(t *testing.T) {
	client, phone := startPhone(t)
	type outcome struct {
		SyncMessagesResponse
		err error
	}
	ended := make(chan outcome, 1)
	var progress []SyncProgress
	from := time.UnixMilli(1750000000000)
	go func() {
		result, err := client.SyncMessages(t.Context(), SyncMessagesOptions{From: from, OnProgress: func(p SyncProgress) { progress = append(progress, p) }})
		ended <- outcome{result, err}
	}()

	r := phone.next(0)
	if r.cmd != cmdSync || r.Request.Type != "conversation" || len(r.SyncID) != 32 || r.Ussidx != 0 ||
		r.Request.Queries[0] != (syncQuery{From: 1750000000000, To: 9007199254740991, Limit: 2147483647}) {
		t.Errorf("first request: %+v", r)
	}
	identity := r.IK
	phone.signal("transfer_status", map[string]any{"syncId": "another", "status": 6})
	phone.signal("transfer_status", map[string]any{"syncId": r.SyncID, "status": 2})
	if wake := phone.next(0); wake.cmd != cmdSyncWakeUp || wake.SyncID != r.SyncID {
		t.Errorf("wake up: %+v", wake)
	}
	phone.signal("transfer_status", map[string]any{"syncId": r.SyncID, "status": 3})
	phone.signal("transfer_status", map[string]any{"syncId": r.SyncID, "status": 4})
	phone.send(r, str(2, str(1, "AN")+num(2, 1)+num(4, 1750000001000)+num(5, 11))+str(2, str(1, "GR")+num(2, 2)+num(3, 1)+num(4, 1750000002000)),
		str(2, str(1, "GONE")+num(2, 1)+num(4, 1750000000500)))
	if end := phone.next(0); end.cmd != cmdSyncEnd || end.SyncID != r.SyncID || end.Reason != 1 {
		t.Errorf("end: %+v", end)
	}

	r = phone.next(0)
	if r.Request.Type != "message" || r.IK != identity || r.Ussidx != 1 || len(r.Request.Queries) != 3 ||
		r.Request.Queries[0] != (syncQuery{Partition: "group/GR", From: 1750000000000, To: 1750000002000, Limit: 2147483647}) {
		t.Errorf("second request: %+v", r)
	}
	phone.send(r,
		str(2, str(1, "group/GR")+
			str(2, str(1, "AN")+num(2, 21)+num(3, 5)+num(4, 0)+num(5, 1750000002000)+num(6, 12)+str(7, "@Tôi ơi")+
				str(8, str(2, str(1, "ME")+num(3, 4))+str(2, str(1, "-1")+num(2, 5)+num(3, 2))+str(4, str(2, "ME")+num(6, 13)+str(7, "cũ")+str(4, "Tôi"))))+
			str(2, str(1, "ME")+num(2, 23)+num(4, 4)+num(5, 1750000001500)+str(6, "13")+str(8, str(1, str(6, "https://example.com/a.jpg")+str(4, "{}")))))+
			str(2, str(1, "oneone/AN")+str(2, str(1, "ME")+num(2, 24)+num(5, 1750000001000)+num(6, 11)+str(7, `{"a":1}`)+str(8, str(1, str(5, `{"a":1}`))))),
		// A message that comes twice, and one that only the phone knows, of a kind we don't know.
		str(2, str(1, "group/GR")+str(2, str(1, "ME")+num(2, 23)+num(4, 4)+num(5, 1750000001500)+num(6, 13))+
			str(2, str(1, "AN")+num(2, 29)+num(4, 77)+num(5, 1750000001600)+str(7, `{"b":2}`))))
	phone.next(0)
	got := <-ended
	if got.err != nil || got.Failed != 0 || len(got.Conversations) != 3 {
		t.Fatalf("got %+v", got)
	}
	group, an, gone := got.Conversations[0], got.Conversations[1], got.Conversations[2]
	if group.ThreadID != "99900000000000gr" || group.Type != model.ThreadGroup || !group.RespondedByMe || len(group.Messages) != 3 {
		t.Fatalf("group: %+v", group)
	}
	photo, unknown, mention := group.Messages[0], group.Messages[1], group.Messages[2]
	var content map[string]any
	_ = json.Unmarshal(photo.Data.Content.Object, &content)
	if !photo.IsSelf || photo.Data.MsgType != "chat.photo" || content["href"] != "https://example.com/a.jpg" || photo.ThreadID != group.ThreadID {
		t.Errorf("photo: %+v", photo)
	}
	if unknown.Data.MsgID != "" || unknown.Data.CliMsgID != "29" || unknown.Data.MsgType != "phone.77" || string(unknown.Data.Content.Object) != `{"b":2}` {
		t.Errorf("unknown kind: %+v", unknown)
	}
	if mention.IsSelf || mention.Data.UIDFrom != "99900000000000an" || mention.Status != 5 || mention.Data.Content.Text != "@Tôi ơi" ||
		len(mention.Data.Mentions) != 2 || mention.Data.Mentions[0].UID != fakezalo.UID || mention.Data.Mentions[1].UID != model.MentionAll ||
		mention.Data.Quote.OwnerID != fakezalo.UID || mention.Data.Quote.GlobalMsgID != "13" || mention.Data.Quote.Msg != "cũ" {
		t.Errorf("mention: %+v %+v", mention, mention.Data.Quote)
	}
	if an.Type != model.ThreadUser || an.LastMsgID != "11" || len(an.Messages) != 1 || an.Messages[0].Data.Content.Text != `{"a":1}` ||
		an.Messages[0].Data.IDTo != an.ThreadID || !an.Messages[0].IsSelf {
		t.Errorf("person: %+v", an)
	}
	if gone.ThreadID != "" || len(gone.Messages) != 0 {
		t.Errorf("a chat that Zalo doesn't know: %+v", gone)
	}
	want := []SyncProgress{{DeviceStatus: SyncDeviceIdle}, {DeviceStatus: SyncDeviceWaitingConfirm}, {DeviceStatus: SyncDeviceConfirmed},
		{Conversations: 3}, {Conversations: 3, Done: 3, Messages: 5}}
	if !slices.Equal(progress, want) {
		t.Errorf("progress: %+v", progress)
	}
	if live := client.currentLive(); len(live.syncs) != 0 || len(live.asked) != 0 {
		t.Error("something is left behind")
	}
}

// TestSyncMessagesGoesOn drops the connection at different moments, and goes on with a new client.
func TestSyncMessagesGoesOn(t *testing.T) {
	chats := str(2, str(1, "AN")+num(2, 1)+num(4, 1750000001000)) + str(2, str(1, "GR")+num(2, 2)+num(4, 1750000002000))
	messages := str(2, str(1, "group/GR")+str(2, str(1, "AN")+num(2, 21)+num(5, 1750000002000)+num(6, 12)+str(7, "nhóm"))) +
		str(2, str(1, "oneone/AN")+str(2, str(1, "ME")+num(2, 24)+num(5, 1750000001000)+num(6, 11)+str(7, "chào")))
	answers := map[string]string{"conversation": chats, "message": messages}
	type outcome struct {
		SyncMessagesResponse
		err error
	}
	start := func(client *Client, session *SyncSession) <-chan outcome {
		ended := make(chan outcome, 1)
		go func() {
			result, err := client.SyncMessages(t.Context(), SyncMessagesOptions{From: time.UnixMilli(1750000000000), Session: session})
			ended <- outcome{result, err}
		}()
		return ended
	}
	// answer plays the phone for whole requests and returns what they were.
	answer := func(p *phone, wanted ...string) (requests []phoneRequest) {
		p.t.Helper()
		for _, kind := range wanted {
			r := p.next(0)
			if r.Request.Type != kind {
				p.t.Fatalf("asked for %q, want %q", r.Request.Type, kind)
			}
			p.send(r, answers[kind])
			if end := p.next(0); end.cmd != cmdSyncEnd || end.Reason != 1 {
				p.t.Errorf("end: %+v", end)
			}
			requests = append(requests, r)
		}
		return requests
	}
	client, plain := startPhone(t)
	ended := start(client, nil)
	answer(plain, "conversation", "message")
	want := <-ended
	if want.err != nil || len(want.Conversations) != 2 || len(want.Conversations[0].Messages) != 1 {
		t.Fatalf("without a drop: %+v", want)
	}

	for name, test := range map[string]struct {
		play func(client *Client, p *phone) phoneRequest // until the drop
		rest []string                                    // what is asked for afterwards
	}{
		"before the phone answers": {func(_ *Client, p *phone) phoneRequest { return p.next(0) }, []string{"conversation", "message"}},
		"while the owner is asked": {func(_ *Client, p *phone) phoneRequest {
			r := p.next(0)
			p.signal("transfer_status", map[string]any{"syncId": r.SyncID, "status": 3})
			return r
		}, []string{"conversation", "message"}},
		"after the list": {func(_ *Client, p *phone) phoneRequest {
			answer(p, "conversation")
			return p.next(0)
		}, []string{"message"}},
		"between two parts": {func(_ *Client, p *phone) phoneRequest {
			answer(p, "conversation")
			r := p.next(0)
			p.signal("upload_batch", map[string]any{"syncId": r.SyncID, "idx": 0, "isLast": 0, "batchType": 2, "msgUrl": "https://files.zalo.test/never"})
			return r
		}, []string{"message"}},
		"with the whole network": {func(client *Client, p *phone) phoneRequest {
			answer(p, "conversation")
			r := p.next(0)
			p.zalo.Handle("files.zalo.test/gone", func(w http.ResponseWriter, _ *http.Request) {
				p.conn.Break()
				for isConnected(client) {
					time.Sleep(time.Millisecond)
				}
				http.Error(w, "gone", http.StatusBadGateway)
			})
			p.signal("upload_batch", map[string]any{"syncId": r.SyncID, "idx": 0, "isLast": 1, "batchType": 2, "msgUrl": "https://files.zalo.test/gone"})
			waitFor(p.t, func() bool { return !isConnected(client) })
			return r
		}, []string{"message"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			client, phone := startPhone(t)
			var session SyncSession
			ended := start(client, &session)
			before := test.play(client, phone)
			phone.conn.Break()
			select {
			case got := <-ended:
				if !errors.Is(got.err, errs.ErrDisconnected) {
					t.Fatalf("got %v", got.err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("the drop wasn't noticed")
			}
			if n := len(phone.zalo.Frames()); n != phone.seen {
				t.Errorf("%d requests after the drop", n-phone.seen)
			}
			client, phone.conn = connect(t, phone.zalo)
			ended = start(client, &session)
			after := answer(phone, test.rest...)
			if after[0].IK != before.IK || after[0].SyncID == before.SyncID || after[0].EK == before.EK || after[0].Ussidx != before.Ussidx+1 ||
				!slices.Equal(after[0].Request.Queries, before.Request.Queries) {
				t.Errorf("before %+v, after %+v", before, after[0])
			}
			if got := <-ended; !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}

	t.Run("after the last part", func(t *testing.T) {
		t.Parallel()
		client, phone := startPhone(t)
		ended := start(client, nil)
		answer(phone, "conversation")
		phone.send(phone.next(0), messages)
		phone.conn.Break()
		if got := <-ended; !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})
}

func TestSyncedMessage(t *testing.T) {
	read := func(m msgsync.Message) SyncedMessage {
		return syncedMessage("9990", SyncedConversation{ThreadID: "9991"}, m, map[string]model.ID{"AN": "9991"})
	}
	attached := func(kind int, a msgsync.Attachment) msgsync.Message {
		return msgsync.Message{SenderID: "AN", Type: kind, Meta: msgsync.Meta{Attachments: []msgsync.Attachment{a}}}
	}
	if m := read(attached(0, msgsync.Attachment{Title: "chào"})); m.Data.MsgType != "webchat" || !m.Data.Content.IsText() || m.Data.Content.Text != "chào" {
		t.Errorf("text: %+v", m)
	}
	styled := read(attached(0, msgsync.Attachment{Title: "chào", Action: "rtf", Params: `{"styles":[]}`}))
	if a, ok := styled.Data.Content.Attachment(); !ok || a.Action != "rtf" || a.Title != "chào" || styled.Data.MsgType != "webchat" {
		t.Errorf("text with styles: %+v", styled)
	}
	for kind, want := range map[int]string{4: "chat.photo", 6: "chat.voice", 19: "chat.video.msg", 22: "share.file", 20: "phone.20"} {
		if m := read(attached(kind, msgsync.Attachment{})); m.Data.MsgType != want || m.Recalled {
			t.Errorf("%d: %+v", kind, m)
		}
	}
	if m := read(attached(36, msgsync.Attachment{})); !m.Recalled {
		t.Errorf("recalled: %+v", m)
	}
}

func init() { syncForgottenTimeout = 30 * time.Millisecond }

func TestSyncMessagesAsleep(t *testing.T) {
	var chats string
	for i := range syncMaxQueries + 2 {
		chats += str(2, str(1, fmt.Sprintf("A%02d", i))+num(2, 1)+num(4, uint64(1750000099000-1000*i)))
	}
	message := func(chat string) string {
		return str(2, str(1, "oneone/"+chat)+str(2, str(1, chat)+num(2, 21)+num(5, 1750000002000)+num(6, 12)+str(7, "chào")))
	}
	quick := SyncMessagesOptions{From: time.UnixMilli(1750000000000), ConfirmTimeout: 300 * time.Millisecond, BatchTimeout: 300 * time.Millisecond}
	// start plays the phone until it was asked for the last two chats.
	start := func(t *testing.T) (*phone, phoneRequest, <-chan SyncMessagesResponse, <-chan error) {
		client, phone := startPhone(t)
		results, failures := make(chan SyncMessagesResponse, 1), make(chan error, 1)
		go func() {
			result, err := client.SyncMessages(t.Context(), quick)
			results <- result
			failures <- err
		}()
		phone.send(phone.next(0), chats)
		phone.next(0)
		phone.send(phone.next(0), message("A00"))
		phone.next(0)
		r := phone.next(0)
		if len(r.Request.Queries) != 2 {
			t.Errorf("asked for %+v", r.Request)
		}
		return phone, r, results, failures
	}
	status := func(p *phone, r phoneRequest, status int) {
		p.signal("transfer_status", map[string]any{"syncId": r.SyncID, "status": status})
	}

	t.Run("and back", func(t *testing.T) {
		t.Parallel()
		phone, r, results, failures := start(t)
		for range 2 {
			status(phone, r, 2)
			if wake := phone.next(0); wake.cmd != cmdSyncWakeUp {
				t.Errorf("not woken: %+v", wake)
			}
			status(phone, r, 1)
			if end := phone.next(0); end.cmd != cmdSyncEnd || end.SyncID != r.SyncID {
				t.Errorf("not ended: %+v", end)
			}
			again := phone.next(0)
			if again.cmd != cmdSync || again.SyncID == r.SyncID || !slices.Equal(again.Request.Queries, r.Request.Queries) {
				t.Errorf("first %+v, then %+v", r, again)
			}
			r = again
		}
		phone.send(r, message("A31"))
		phone.next(0)
		got, err := <-results, <-failures
		if err != nil || len(got.Conversations) != syncMaxQueries+2 || got.Missing != 0 || got.Stopped != nil || len(got.Conversations[31].Messages) != 1 {
			t.Errorf("got %+v, %v", got, err)
		}
	})

	t.Run("for good", func(t *testing.T) {
		t.Parallel()
		phone, r, results, failures := start(t)
		status(phone, r, 2)
		phone.next(0)
		phone.next(0)
		got, err := <-results, <-failures
		if err != nil || len(got.Conversations) != syncMaxQueries || got.Missing != 2 || !errors.Is(got.Stopped, errs.ErrSyncNoAnswer) ||
			len(got.Conversations[0].Messages) != 1 {
			t.Errorf("got %+v, %v", got, err)
		}
	})

	t.Run("declined", func(t *testing.T) {
		t.Parallel()
		phone, r, results, failures := start(t)
		status(phone, r, 7)
		phone.next(0)
		if got, err := <-results, <-failures; !errors.Is(err, errs.ErrSyncDeclined) || len(got.Conversations) != 0 {
			t.Errorf("got %+v, %v", got, err)
		}
	})
}

func TestSyncMessagesFails(t *testing.T) {
	quick := SyncMessagesOptions{ConfirmTimeout: 100 * time.Millisecond, BatchTimeout: 50 * time.Millisecond}
	for name, test := range map[string]struct {
		play   func(p *phone, r phoneRequest)
		refuse any
		want   error
	}{
		"declined": {play: func(p *phone, r phoneRequest) {
			p.signal("transfer_status", map[string]any{"syncId": r.SyncID, "status": 6})
		}, want: errs.ErrSyncDeclined},
		"offline": {play: func(*phone, phoneRequest) {}, want: errs.ErrSyncNoAnswer},
		"not confirmed": {play: func(p *phone, r phoneRequest) {
			p.signal("transfer_status", map[string]any{"syncId": r.SyncID, "status": 3})
		}, want: errs.ErrSyncNotConfirmed},
		"stops": {play: func(p *phone, r phoneRequest) {
			p.signal("upload_batch", map[string]any{"syncId": r.SyncID, "idx": 0, "isLast": false, "batchType": 2})
		}, want: errSyncStopped},
		"refused": {play: func(*phone, phoneRequest) {}, refuse: 211},
		"fails as a whole": {play: func(p *phone, r phoneRequest) {
			p.signal("transfer_error", map[string]any{"syncId": r.SyncID, "errorCode": "211"})
		}},
		"no keys": {play: func(p *phone, r phoneRequest) {
			p.signal("upload_batch", map[string]any{"syncId": r.SyncID, "idx": 0, "batchType": 2, "err": 211})
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			client, phone := startPhone(t)
			ended := make(chan error, 1)
			go func() {
				_, err := client.SyncMessages(t.Context(), quick)
				ended <- err
			}()
			test.play(phone, phone.next(test.refuse))
			if end := phone.next(0); end.cmd != cmdSyncEnd || end.Reason != 2 {
				t.Errorf("the phone is not let go: %+v", end)
			}
			err := <-ended
			var refused *errs.APIError
			if test.want != nil && !errors.Is(err, test.want) || test.want == nil && (!errors.As(err, &refused) || refused.Code != 211) {
				t.Errorf("got %v, want %v", err, test.want)
			}
		})
	}

	t.Run("a part fails", func(t *testing.T) {
		t.Parallel()
		client, phone := startPhone(t)
		ended := make(chan SyncMessagesResponse, 1)
		go func() {
			result, err := client.SyncMessages(t.Context(), SyncMessagesOptions{ConversationsOnly: true})
			if err != nil {
				t.Error(err)
			}
			ended <- result
		}()
		r := phone.next(0)
		phone.signal("transfer_error", map[string]any{"syncId": r.SyncID, "idx": 2, "errorCode": 5})
		phone.send(r, str(2, str(1, "AN")+num(2, 1)))
		phone.next(0)
		// The last part of the phone was number 1, so number 2 came on top.
		if got := <-ended; got.Failed != 1 || len(got.Conversations) != 1 {
			t.Errorf("got %+v", got)
		}
	})

	t.Run("nothing to send", func(t *testing.T) {
		t.Parallel()
		client, phone := startPhone(t)
		ended := make(chan error, 1)
		go func() {
			result, err := client.SyncMessages(t.Context(), SyncMessagesOptions{})
			if len(result.Conversations) != 0 {
				t.Errorf("got %+v", result)
			}
			ended <- err
		}()
		phone.signal("upload_batch", map[string]any{"syncId": phone.next(0).SyncID, "isLast": "1"})
		phone.next(0)
		if err := <-ended; err != nil {
			t.Error(err)
		}
	})

	t.Run("only some chats", func(t *testing.T) {
		t.Parallel()
		client, phone := startPhone(t)
		ended := make(chan SyncMessagesResponse, 1)
		go func() {
			result, err := client.SyncMessages(t.Context(), SyncMessagesOptions{MaxConversations: 1})
			if err != nil {
				t.Error(err)
			}
			ended <- result
		}()
		phone.send(phone.next(0), str(2, str(1, "AN")+num(2, 1)+num(4, 1))+str(2, str(1, "GR")+num(2, 2)+num(4, 2)))
		phone.next(0)
		r := phone.next(0)
		if len(r.Request.Queries) != 1 || r.Request.Queries[0].Partition != "group/GR" {
			t.Errorf("asked for %+v", r.Request.Queries)
		}
		phone.send(r, "")
		phone.next(0)
		if got := <-ended; len(got.Conversations) != 1 || got.Conversations[0].Type != model.ThreadGroup {
			t.Errorf("got %+v", got)
		}
	})

	t.Run("chosen chats", func(t *testing.T) {
		t.Parallel()
		client, phone := startPhone(t)
		type outcome struct {
			SyncMessagesResponse
			err error
		}
		ended := make(chan outcome, 1)
		var offered []model.ID
		go func() {
			result, err := client.SyncMessages(t.Context(), SyncMessagesOptions{
				MaxConversations: 1, // doesn't count
				Choose: func(_ context.Context, all []SyncedConversation) ([]SyncedConversation, error) {
					for _, chat := range all {
						offered = append(offered, chat.ThreadID)
					}
					return []SyncedConversation{all[3], all[1], all[2], {ThreadID: "another"}}, nil
				},
			})
			ended <- outcome{result, err}
		}()
		// The person and the group have the same number.
		phone.send(phone.next(0), str(2, str(1, "AN")+num(2, 1)+num(4, 1))+str(2, str(1, "AN")+num(2, 2)+num(4, 2))+
			str(2, str(1, "GONE")+num(2, 1)+num(4, 3))+str(2, str(1, "GR")+num(2, 2)+num(4, 4)))
		phone.next(0)
		r := phone.next(0)
		var asked []string
		for _, query := range r.Request.Queries {
			asked = append(asked, query.Partition)
		}
		if !slices.Equal(asked, []string{"group/AN", "oneone/AN"}) {
			t.Error("asked for", asked)
		}
		phone.send(r, "")
		phone.next(0)
		got := <-ended
		if got.err != nil || len(got.Conversations) != 2 || got.Conversations[0].Type != model.ThreadGroup {
			t.Errorf("got %+v", got)
		}
		if !slices.Equal(offered, []model.ID{"99900000000000gr", "", "99900000000000an", "99900000000000an"}) {
			t.Error("offered", offered)
		}
	})

	t.Run("choosing fails", func(t *testing.T) {
		t.Parallel()
		client, phone := startPhone(t)
		failed := errors.New("failed")
		ended := make(chan error, 1)
		go func() {
			_, err := client.SyncMessages(t.Context(), SyncMessagesOptions{
				Choose: func(context.Context, []SyncedConversation) ([]SyncedConversation, error) { return nil, failed },
			})
			ended <- err
		}()
		phone.send(phone.next(0), str(2, str(1, "AN")+num(2, 1)+num(4, 1)))
		phone.next(0)
		if err := <-ended; !errors.Is(err, failed) {
			t.Errorf("got %v", err)
		}
	})

	t.Run("not listening", func(t *testing.T) {
		client := login(t, fakezalo.New(t))
		if _, err := client.SyncMessages(t.Context(), quick); !errors.Is(err, errs.ErrNotListening) {
			t.Errorf("got %v", err)
		}
	})

	t.Run("connection breaks", func(t *testing.T) {
		client, phone := startPhone(t)
		ended := make(chan error, 1)
		go func() {
			_, err := client.currentLive().ask(t.Context(), cmdSync, nil, time.Minute)
			ended <- err
		}()
		waitFor(t, func() bool { return len(phone.zalo.Frames()) == 1 })
		phone.conn.Break()
		if err := <-ended; !errors.Is(err, errs.ErrDisconnected) {
			t.Errorf("got %v", err)
		}
	})
}
