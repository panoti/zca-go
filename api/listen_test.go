package api

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/panoti/zca-go/internal/fakezalo"
	"github.com/panoti/zca-go/internal/golden"
	"github.com/panoti/zca-go/model"
)

// emitted is an event as zca-js reports it.
type emitted struct {
	Event string `json:"event"`
	Args  []any  `json:"args"`
}

// asEmitted writes one of our events the way zca-js does.
func asEmitted(t *testing.T, event model.Event) emitted {
	switch e := event.(type) {
	case *model.Message:
		return emitted{"message", []any{e}}
	case *model.Undo:
		return emitted{"undo", []any{e}}
	case *model.Reaction:
		return emitted{"reaction", []any{e}}
	case *model.Typing:
		return emitted{"typing", []any{e}}
	case *model.SeenMessages:
		return emitted{"seen_messages", []any{e.Messages}}
	case *model.DeliveredMessages:
		return emitted{"delivered_messages", []any{e.Messages}}
	case *model.OldMessages:
		return emitted{"old_messages", []any{e.Messages, e.Type}}
	case *model.OldReactions:
		return emitted{"old_reactions", []any{e.Reactions, e.IsGroup}}
	case *model.UploadAttachment:
		return emitted{"upload_attachment", []any{e}}
	case *model.SyncEvent:
		return emitted{"sync_event", []any{e}}
	case *model.GroupEvent:
		return emitted{"group_event", []any{e}}
	case *model.FriendEvent:
		return emitted{"friend_event", []any{e}}
	}
	t.Errorf("unexpected event %T", event)
	return emitted{}
}

func TestListenMatchesZcaJS(t *testing.T) {
	var want struct {
		Frames []struct {
			Title   string
			Cmd     uint16
			SubCmd  byte
			Encrypt int
			Data    json.RawMessage
			Events  []emitted
		}
		Sent []struct {
			Header []int
			Data   map[string]any
		}
	}
	golden.Load(t, "listen.json", &want)
	zalo := fakezalo.New(t)
	client, _ := newRecordedClient(t)
	client.s.Transport = zalo.Transport()
	client.s.Jar.SetCookies(mustParse("https://chat.zalo.me/"), goodCookies())
	client.s.SocketURLs = []string{"wss://ws1.zalo.test/"}

	events := make(chan model.Event, 100)
	ended := make(chan error, 1)
	go func() { ended <- client.Listen(t.Context(), func(e model.Event) { events <- e }) }()
	conn := zalo.Accept()
	next := func() model.Event {
		select {
		case e := <-events:
			return e
		case <-time.After(5 * time.Second):
			t.Fatal("no event came")
			return nil
		}
	}
	if _, ok := next().(*model.Connected); !ok {
		t.Fatal("the first event is not Connected")
	}
	for _, frame := range want.Frames {
		t.Run(frame.Title, func(t *testing.T) {
			conn.Send(frame.Cmd, frame.SubCmd, frame.Encrypt, frame.Data)
			// The marker shows that nothing else came out of this frame.
			conn.Send(602, 0, 0, map[string]any{"data": map[string]any{"actions": []any{map[string]string{"act_type": "typing", "act": "typing", "data": `"uid":"marker"`}}}})
			got := []emitted{}
			for {
				e := next()
				if typing, ok := e.(*model.Typing); ok && typing.ThreadID == "marker" {
					break
				}
				got = append(got, asEmitted(t, e))
			}
			for _, difference := range golden.DiffLoose(frame.Events, got) {
				t.Error(difference)
			}
		})
	}

	for _, threadType := range []model.ThreadType{model.ThreadUser, model.ThreadGroup} {
		for _, err := range []error{
			client.RequestOldMessages(t.Context(), threadType, "9990001"),
			client.RequestOldMessages(t.Context(), threadType, ""),
			client.RequestOldReactions(t.Context(), threadType, "9990002"),
		} {
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	waitFor(t, func() bool { return len(zalo.Frames()) == len(want.Sent) })
	for i, frame := range zalo.Frames() {
		h := want.Sent[i].Header
		if int(frame.Header.Version) != h[0] || int(frame.Header.Cmd) != h[1]|h[2]<<8 || int(frame.Header.SubCmd) != h[3] {
			t.Errorf("frame %d has header %v, want %v", i, frame.Header, h)
		}
		for _, difference := range golden.Diff(want.Sent[i].Data, frame.Body) {
			t.Errorf("frame %d%s", i, difference)
		}
	}
	conn.Close(1000, "")
	if err := <-ended; err == nil {
		t.Error("Listen returned nothing")
	}
}
