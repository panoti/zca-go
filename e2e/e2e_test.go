//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	zca "github.com/panoti/zca-go"
	"github.com/panoti/zca-go/api"
	"github.com/panoti/zca-go/model"
)

// client is shared: every login is one more thing for Zalo to look at.
var client *zca.Client

func TestMain(m *testing.M) {
	code, err := run(m)
	if err != nil {
		fmt.Fprintln(os.Stderr, "e2e:", err)
		code = 1
	}
	os.Exit(code)
}

func run(m *testing.M) (int, error) {
	file := os.Getenv("ZCA_SESSION")
	if file == "" {
		return 0, errors.New("ZCA_SESSION is not set; make a session with examples/login")
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return 0, err
	}
	var credentials zca.Credentials
	if err := json.Unmarshal(data, &credentials); err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if client, err = zca.Login(ctx, credentials, zca.Options{}); err != nil {
		return 0, err
	}
	code := m.Run()
	if data, err = json.Marshal(client.Credentials()); err != nil {
		return code, err
	}
	return code, os.WriteFile(file, data, 0o600)
}

func TestLists(t *testing.T) {
	ctx := t.Context()
	me, err := client.FetchAccountInfo(ctx)
	if err != nil || me.Profile.UserID != client.GetOwnID() {
		t.Errorf("account info is not ours: %v", err)
	}
	friends, err := client.GetAllFriends(ctx, api.GetAllFriendsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d friends", len(friends))
	for _, f := range friends {
		if f.UserID == "" || f.DisplayName == "" {
			t.Error("a friend without an id or a name")
		}
	}
	if len(friends) > 0 {
		info, err := client.GetUserInfo(ctx, []model.ID{friends[0].UserID}, 0)
		if err != nil || len(info.ChangedProfiles) != 1 {
			t.Errorf("%d profiles, want 1: %v", len(info.ChangedProfiles), err)
		}
	}
	groups, err := client.GetAllGroups(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d groups", len(groups.GridVerMap))
	for id := range groups.GridVerMap {
		info, err := client.GetGroupInfo(ctx, model.ID(id))
		if err != nil || len(info.GridInfoMap) != 1 {
			t.Errorf("%d groups, want 1: %v", len(info.GridInfoMap), err)
		}
		break
	}
}

// TestSendAndReceive sends a text to each chat and waits until the live connection reports it, then asks for old messages.
func TestSendAndReceive(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	events, ended := make(chan zca.Event, 1000), make(chan error, 1)
	go func() { ended <- client.Listen(ctx, func(e zca.Event) { events <- e }) }()
	wait := func(what string, found func(zca.Event) bool) {
		t.Helper()
		for {
			select {
			case e := <-events:
				if found(e) {
					return
				}
			case err := <-ended:
				t.Fatalf("waiting for %s: Listen ended: %v", what, err)
			}
		}
	}
	wait("the connection", func(e zca.Event) bool { _, ok := e.(*model.Connected); return ok })

	type chat struct {
		name string
		id   model.ID
		kind model.ThreadType
	}
	chats := []chat{{"cloud chat", client.SendToMeID(), model.ThreadUser}}
	if group := os.Getenv("ZCA_GROUP"); group != "" {
		chats = append(chats, chat{"group", model.ID(group), model.ThreadGroup})
	} else {
		t.Log("ZCA_GROUP is not set, so nothing is sent to a group")
	}
	for _, c := range chats {
		text := fmt.Sprintf("zca-go test %s 😀", time.Now().Format(time.TimeOnly))
		sent, err := client.SendMessage(ctx, model.MessageContent{Msg: text}, c.id, c.kind)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		wait("our message in the "+c.name, func(e zca.Event) bool {
			m, ok := e.(*model.Message)
			if !ok || m.Data.MsgID != sent.Message.MsgID {
				return false
			}
			if !m.IsSelf || m.ThreadID != c.id || m.Type != c.kind || m.Data.Content.Text != text {
				t.Errorf("%s: came back different: self %v, same chat %v, type %v", c.name, m.IsSelf, m.ThreadID == c.id, m.Type)
			}
			return true
		})
		if err := client.RequestOldMessages(ctx, c.kind, ""); err != nil {
			t.Fatal(err)
		}
		wait("old messages, "+c.name, func(e zca.Event) bool {
			old, ok := e.(*model.OldMessages)
			if ok {
				t.Logf("%d old messages (%s)", len(old.Messages), c.name)
			}
			return ok && old.Type == c.kind
		})
	}
	cancel()
	if err := <-ended; !errors.Is(err, context.Canceled) {
		t.Errorf("Listen ended with %v", err)
	}
}
