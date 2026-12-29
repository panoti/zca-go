package api

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/panoti/zca-go/errs"
	"github.com/panoti/zca-go/internal/fakezalo"
	"github.com/panoti/zca-go/internal/session"
	"github.com/panoti/zca-go/model"
)

func mustParse(raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil {
		panic(err)
	}
	return u
}

func goodCookies() []*http.Cookie {
	return []*http.Cookie{{Name: fakezalo.SessionCookie, Value: "good-1", Domain: "zalo.me", Path: "/"}}
}

func waitFor(t *testing.T, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); !done(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("waited too long")
		}
	}
}

// login logs in to a pretend Zalo.
func login(t *testing.T, zalo *fakezalo.Server) *Client {
	t.Helper()
	s := session.New(session.Config{IMEI: "made-up-imei", UserAgent: "made-up-agent", Transport: zalo.Transport()})
	s.Jar.SetCookies(mustParse("https://chat.zalo.me/"), goodCookies())
	client, err := Login(t.Context(), s)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

// listen runs Listen and returns its events and its end.
func listen(ctx context.Context, client *Client) (<-chan model.Event, <-chan error) {
	events, ended := make(chan model.Event, 1000), make(chan error, 1)
	go func() { ended <- client.Listen(ctx, func(e model.Event) { events <- e }) }()
	return events, ended
}

func waitEnd(t *testing.T, ended <-chan error) error {
	t.Helper()
	select {
	case err := <-ended:
		return err
	case <-time.After(8 * time.Second):
		t.Fatal("Listen did not end")
		return nil
	}
}

func text(id, content string) map[string]any {
	return map[string]any{"data": map[string]any{"msgs": []any{map[string]any{
		"msgId": id, "uidFrom": "999000000000000002", "idTo": "0", "msgType": "webchat", "content": content,
	}}}}
}

func TestKickedIsFinal(t *testing.T) {
	for name, kick := range map[string]func(*fakezalo.Conn){
		"close 3000":      func(c *fakezalo.Conn) { c.Close(3000, "") },
		"close 3003":      func(c *fakezalo.Conn) { c.Close(3003, "") },
		"duplicate frame": func(c *fakezalo.Conn) { c.SendRaw(3000, 0, map[string]any{"error_code": 0}) },
	} {
		t.Run(name, func(t *testing.T) {
			zalo := fakezalo.New(t)
			// Even if Zalo's rules said to try again.
			zalo.SetSocket("close_and_retry_codes", []int{3000, 3003})
			zalo.SetSocket("retries", map[string]any{"3000": map[string]any{"max": 5, "times": 1}, "3003": map[string]any{"max": 5, "times": 1}})
			_, ended := listen(t.Context(), login(t, zalo))
			kick(zalo.Accept())
			if err := waitEnd(t, ended); !errors.Is(err, errs.ErrKicked) {
				t.Errorf("got %v", err)
			}
			if n := len(zalo.Dials()); n != 1 {
				t.Errorf("connected %d times", n)
			}
		})
	}
}

func TestReconnect(t *testing.T) {
	zalo := fakezalo.New(t)
	zalo.SetSocket("close_and_retry_codes", []int{1006, 4001})
	zalo.SetSocket("rotate_error_codes", []int{4001})
	zalo.SetSocket("retries", map[string]any{"1006": map[string]any{"max": 1, "times": 1}, "4001": map[string]any{"max": 2, "times": []int{1, 2}}})
	client := login(t, zalo)
	events, ended := listen(t.Context(), client)

	zalo.Accept().Break()
	conn := zalo.Accept()
	client.s.Jar.SetCookies(mustParse("https://chat.zalo.me/"), []*http.Cookie{{Name: fakezalo.SessionCookie, Value: "good-2", Domain: "zalo.me", Path: "/"}})
	conn.Close(4001, "move")
	conn = zalo.Accept()
	conn.Send(501, 0, 2, text("1", "still here"))
	conn.Break() // the second time with 1006, one more than allowed

	var closed *errs.CloseError
	if err := waitEnd(t, ended); !errors.As(err, &closed) || closed.Code != 1006 {
		t.Errorf("got %v", err)
	}
	dials := zalo.Dials()
	if len(dials) != 3 || dials[1].Host != "ws1.zalo.test" || dials[2].Host != "ws2.zalo.test" {
		t.Fatalf("connected to %v", dials)
	}
	if !strings.Contains(dials[1].Cookie, "good-1") || !strings.Contains(dials[2].Cookie, "good-2") {
		t.Errorf("the cookies are not read at every connect: %v", dials)
	}
	var got []string
	for len(events) > 0 {
		switch e := (<-events).(type) {
		case *model.Connected:
			got = append(got, "up")
		case *model.Disconnected:
			got = append(got, "down")
		case *model.Message:
			got = append(got, e.Data.Content.Text)
		}
	}
	if order := strings.Join(got, ","); order != "up,down,up,down,up,still here,down" {
		t.Errorf("events: %s", order)
	}
}

func TestStableConnectionForgetsFailures(t *testing.T) {
	defer func(d time.Duration) { stableAfter = d }(stableAfter)
	stableAfter = 0
	zalo := fakezalo.New(t)
	zalo.SetSocket("close_and_retry_codes", []int{1006})
	zalo.SetSocket("retries", map[string]any{"1006": map[string]any{"max": 1, "times": 1}})
	ctx, cancel := context.WithCancel(t.Context())
	_, ended := listen(ctx, login(t, zalo))
	for range 4 {
		zalo.Accept().Break()
	}
	zalo.Accept()
	cancel()
	if err := waitEnd(t, ended); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
}

func TestRefusedConnection(t *testing.T) {
	for status, wantRefused := range map[int]bool{401: true, 403: true, 500: false} {
		zalo := fakezalo.New(t)
		client := login(t, zalo)
		zalo.Handle("live", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) })
		_, ended := listen(t.Context(), client)
		err := waitEnd(t, ended)
		var answer *errs.APIError
		if errors.Is(err, errs.ErrSessionRefused) != wantRefused || !errors.As(err, &answer) || answer.Status != status {
			t.Errorf("%d: got %v", status, err)
		}
	}
}

func TestHandlerCanMakeCallsAndWait(t *testing.T) {
	zalo := fakezalo.New(t)
	zalo.Answer("chat-test.chat.zalo.me/api/message/sms", func(map[string]any) (any, int) { return map[string]any{"msgId": 9990000000101}, 0 })
	client := login(t, zalo)
	conn := make(chan *fakezalo.Conn, 1)
	go func() { conn <- zalo.Accept() }()
	var handled, sent atomic.Int32
	ended := make(chan error, 1)
	go func() {
		ended <- client.Listen(t.Context(), func(e model.Event) {
			m, ok := e.(*model.Message)
			if !ok {
				return
			}
			time.Sleep(time.Millisecond)
			if response, err := client.SendMessage(t.Context(), model.MessageContent{Msg: "ok"}, m.ThreadID, m.Type); err == nil && response.Message.MsgID == "9990000000101" {
				sent.Add(1)
			}
			handled.Add(1)
		})
	}()
	c := <-conn
	for range 50 {
		c.Send(501, 0, 2, text("1", strings.Repeat("x", 100_000))) // more than the 32 KiB the library allows by default
	}
	c.Close(1000, "bye")
	waitEnd(t, ended)
	if handled.Load() != 50 || sent.Load() != 50 {
		t.Errorf("handled %d and answered %d of 50", handled.Load(), sent.Load())
	}
}

func TestBrokenEventsAreSkipped(t *testing.T) {
	zalo := fakezalo.New(t)
	events, ended := listen(t.Context(), login(t, zalo))
	conn := zalo.Accept()
	conn.SendRaw(501, 0, "not an event")
	conn.SendRaw(501, 0, map[string]any{"encrypt": 2, "data": "nonsense"})
	conn.SendRaw(501, 0, map[string]any{"encrypt": 9, "data": "nonsense"})
	conn.SendRaw(501, 0, map[string]any{"data": "nonsense"})
	conn.Send(501, 0, 0, "text")
	conn.Send(601, 0, 2, map[string]any{"data": map[string]any{"controls": []any{1, map[string]any{"content": "odd"}, map[string]any{"content": map[string]any{"act_type": "group", "act": "join", "data": "odd"}}}}})
	conn.Send(999, 0, 2, text("0", "unknown command"))
	conn.Send(501, 0, 2, map[string]any{"data": map[string]any{"msgs": []any{7, map[string]any{"msgId": 5, "uidFrom": 999000000000000002, "ts": true, "dName": 3, "content": "odd fields"}}}})
	conn.Send(501, 0, 2, text("1", "good"))
	conn.Close(1000, "")
	waitEnd(t, ended)
	var texts []string
	for len(events) > 0 {
		if m, ok := (<-events).(*model.Message); ok {
			texts = append(texts, m.Data.Content.Text+" from "+string(m.ThreadID))
		}
	}
	if got := strings.Join(texts, ","); got != " from ,odd fields from 999000000000000002,good from 999000000000000002" &&
		got != "odd fields from 999000000000000002,good from 999000000000000002" {
		t.Errorf("got %q", got)
	}
}

func TestPing(t *testing.T) {
	zalo := fakezalo.New(t)
	zalo.SetSocket("ping_interval", 5)
	ctx, cancel := context.WithCancel(t.Context())
	_, ended := listen(ctx, login(t, zalo))
	zalo.Accept()
	waitFor(t, func() bool { return len(zalo.Frames()) >= 3 })
	if f := zalo.Frames()[0]; f.Header.Cmd != 2 || f.Header.SubCmd != 1 || f.Body["eventId"] == nil {
		t.Errorf("got %v", f)
	}
	cancel()
	waitEnd(t, ended)
}

func TestListenLeavesNothingRunning(t *testing.T) {
	zalo := fakezalo.New(t)
	client := login(t, zalo)
	if err := client.RequestOldMessages(t.Context(), model.ThreadUser, ""); !errors.Is(err, errs.ErrNotListening) {
		t.Errorf("got %v", err)
	}
	run := func() {
		ctx, cancel := context.WithCancel(t.Context())
		_, ended := listen(ctx, client)
		zalo.Accept()
		if err := client.Listen(ctx, nil); !errors.Is(err, errs.ErrAlreadyListening) {
			t.Errorf("got %v", err)
		}
		cancel()
		if err := waitEnd(t, ended); !errors.Is(err, context.Canceled) {
			t.Errorf("got %v", err)
		}
	}
	run()
	http.DefaultTransport.(*http.Transport).CloseIdleConnections()
	before := runtime.NumGoroutine()
	for range 5 {
		run()
	}
	http.DefaultTransport.(*http.Transport).CloseIdleConnections()
	waitFor(t, func() bool { return runtime.NumGoroutine() <= before })
}

func TestLogoutEndsListen(t *testing.T) {
	zalo := fakezalo.New(t)
	zalo.Handle("id.zalo.me/jr/logout-token", func(w http.ResponseWriter, _ *http.Request) {
		fakezalo.WriteJSON(w, map[string]any{"error_code": 0, "data": map[string]any{"token": "made-up"}})
	})
	zalo.Handle("id.zalo.me/account/logout", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<script>x={listSetSidUrls : ["https:\/\/chat.zalo.me\/setsid"]}</script>`))
	})
	zalo.Handle("chat.zalo.me/setsid", func(w http.ResponseWriter, _ *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: fakezalo.SessionCookie, Domain: "zalo.me", Path: "/", MaxAge: -1})
	})
	client := login(t, zalo)
	_, ended := listen(t.Context(), client)
	zalo.Accept()
	if err := client.Logout(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := waitEnd(t, ended); !errors.Is(err, errs.ErrLoggedOut) {
		t.Errorf("got %v", err)
	}
	if n := len(client.Credentials().Cookies); n != 0 {
		t.Errorf("%d cookies are left", n)
	}
	if got := zalo.Seen("id.zalo.me/account/logout")[0].Form.Get("token"); got != "made-up" {
		t.Errorf("token %q", got)
	}
}
