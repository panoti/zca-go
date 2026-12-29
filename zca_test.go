package zca

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/panoti/zca-go/internal/fakezalo"
	"github.com/panoti/zca-go/model"
)

// loginWithQR logs in to a pretend Zalo and returns the client and its log.
func loginWithQR(t *testing.T, zalo *fakezalo.Server) (*Client, *strings.Builder) {
	t.Helper()
	text := &strings.Builder{}
	logger := slog.New(slog.NewTextHandler(text, &slog.HandlerOptions{Level: slog.LevelDebug}))
	var steps []QREvent
	client, err := LoginQR(t.Context(), Options{Transport: zalo.Transport(), Logger: logger}, func(e QREvent) { steps = append(steps, e) })
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 2 || string(steps[0].Image) != "picture" || steps[1].DisplayName != "An" {
		t.Errorf("steps %+v", steps)
	}
	return client, text
}

func TestLoginQRThenLoginAgain(t *testing.T) {
	zalo := fakezalo.New(t)
	client, log := loginWithQR(t, zalo)
	if client.GetOwnID() != fakezalo.UID || client.SendToMeID() != "999000000000000009" {
		t.Errorf("logged in as %s", client.GetOwnID())
	}
	saved, err := json.Marshal(client.Credentials())
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"good-1", fakezalo.Secret, "made-up-viewer", client.Credentials().IMEI, "code-1", "token-1"} {
		if strings.Contains(log.String(), secret) {
			t.Errorf("the log has %q in it", secret)
		}
	}

	var credentials Credentials
	if err := json.Unmarshal(saved, &credentials); err != nil {
		t.Fatal(err)
	}
	scans := len(zalo.Seen("id.zalo.me/account/authen/qr/generate"))
	again, err := Login(t.Context(), credentials, Options{Transport: zalo.Transport()})
	if err != nil {
		t.Fatal(err)
	}
	if again.GetOwnID() != fakezalo.UID || len(zalo.Seen("id.zalo.me/account/authen/qr/generate")) != scans {
		t.Error("the second login needed a QR code")
	}
	logins := zalo.Seen("wpa.chat.zalo.me/api/login/getLoginInfo")
	if q := logins[len(logins)-1].Query; q.Get("client_version") != "701" || q.Get("type") != "32" {
		t.Errorf("version and type were not read from the page: %v", q)
	}
	infos := zalo.Seen("wpa.chat.zalo.me/api/login/getServerInfo")
	if q := infos[len(infos)-2].Query; q.Get("viewerKey") != "made-up-viewer" {
		t.Errorf("the saved viewer key was not used: %v", q)
	}
	if len(zalo.Seen("zalo-chat-static.zadn.vn/v1/default-embed-render.0a1b2c.js")) > 1 {
		t.Error("the script was loaded twice")
	}
}

func TestRefusedLogin(t *testing.T) {
	const place = "wpa.chat.zalo.me/api/login/getLoginInfo"
	credentials := Credentials{IMEI: "made-up", UserAgent: "made-up"}
	_ = json.Unmarshal([]byte(`[{"name":"zpw_sek","value":"good","domain":"zalo.me"}]`), &credentials.Cookies)
	for name, test := range map[string]struct {
		handler http.HandlerFunc
		refused bool
		code    int
		status  int
	}{
		"error code outside": {func(w http.ResponseWriter, _ *http.Request) {
			fakezalo.WriteJSON(w, map[string]any{"error_code": 102, "error_message": "over"})
		}, true, 102, 0},
		"error code inside": {func(w http.ResponseWriter, r *http.Request) {
			fakezalo.WriteLogin(w, r, map[string]any{"error_code": 103, "error_message": "over", "data": nil})
		}, true, 103, 0},
		"status 401": {func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(401) }, true, 0, 401},
		"status 401 with a good answer": {func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(401)
			fakezalo.WriteLogin(w, r, map[string]any{"error_code": 0, "data": fakezalo.LoginData()})
		}, true, 0, 401},
		"status 500": {func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(500) }, false, 0, 500},
		"not JSON":   {func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "<html>") }, false, 0, 0},
		"nothing in it": {func(w http.ResponseWriter, r *http.Request) {
			fakezalo.WriteLogin(w, r, map[string]any{"error_code": 0})
		}, false, 0, 0},
	} {
		t.Run(name, func(t *testing.T) {
			zalo := fakezalo.New(t)
			zalo.Handle(place, test.handler)
			_, err := Login(t.Context(), credentials, Options{Transport: zalo.Transport()})
			if err == nil {
				t.Fatal("logged in")
			}
			if errors.Is(err, ErrSessionRefused) != test.refused {
				t.Errorf("refused is wrong: %v", err)
			}
			var answer *APIError
			if errors.As(err, &answer) != (test.code != 0 || test.status != 0) || answer != nil && (answer.Code != test.code || answer.Status != test.status) {
				t.Errorf("got %v", err)
			}
		})
	}
}

func TestRefusedServerInfo(t *testing.T) {
	for name, handler := range map[string]http.HandlerFunc{
		"error code": func(w http.ResponseWriter, _ *http.Request) {
			fakezalo.WriteJSON(w, map[string]any{"error_code": 7, "error_message": "no", "data": map[string]any{"setttings": map[string]any{}}})
		},
		"no settings": func(w http.ResponseWriter, _ *http.Request) {
			fakezalo.WriteJSON(w, map[string]any{"error_code": 0, "data": map[string]any{}})
		},
	} {
		zalo := fakezalo.New(t)
		client, _ := loginWithQR(t, zalo)
		zalo.Handle("wpa.chat.zalo.me/api/login/getServerInfo", handler)
		if _, err := Login(t.Context(), client.Credentials(), Options{Transport: zalo.Transport()}); err == nil || errors.Is(err, ErrSessionRefused) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

type deadNetwork struct{}

func (deadNetwork) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, &net.OpError{Op: "dial", Err: errors.New("no route")}
}

func TestDeadNetwork(t *testing.T) {
	credentials := Credentials{IMEI: "secret-imei", UserAgent: "made-up"}
	_ = json.Unmarshal([]byte(`[{"name":"zpw_sek","value":"good","domain":"zalo.me"}]`), &credentials.Cookies)
	_, err := Login(t.Context(), credentials, Options{Transport: deadNetwork{}})
	var network *net.OpError
	if !errors.As(err, &network) || errors.Is(err, ErrSessionRefused) {
		t.Errorf("got %v", err)
	}
	if text := err.Error(); strings.Contains(text, "secret-imei") || strings.Contains(text, "zcid") {
		t.Errorf("the error has the address in it: %s", text)
	}
	var withURL *url.Error
	if errors.As(err, &withURL) {
		t.Error("the error still holds the address")
	}
	if _, err := LoginQR(t.Context(), Options{Transport: deadNetwork{}}, nil); err == nil {
		t.Error("logged in without a network")
	}
	if _, err := Login(t.Context(), Credentials{}, Options{}); err == nil {
		t.Error("logged in without credentials")
	}
}

func TestReceiveAnswerAndEcho(t *testing.T) {
	zalo := fakezalo.New(t)
	client, _ := loginWithQR(t, zalo)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	events, ended := make(chan Event, 10), make(chan error, 1)
	go func() { ended <- client.Listen(ctx, func(e Event) { events <- e }) }()
	conn := zalo.Accept()
	zalo.Answer("group-test.chat.zalo.me/api/group/quote", func(params map[string]any) (any, int) {
		// Zalo reports the message back to its sender, here even before the call is answered.
		conn.Send(521, 0, 2, map[string]any{"data": map[string]any{"groupMsgs": []any{map[string]any{
			"msgId": "2", "cliMsgId": params["clientId"], "uidFrom": "0", "idTo": params["grid"], "content": params["message"], "msgType": "webchat",
		}}}})
		return map[string]any{"msgId": 2}, 0
	})
	conn.Send(521, 0, 2, map[string]any{"data": map[string]any{"groupMsgs": []any{map[string]any{
		"msgId": "1", "cliMsgId": "11", "uidFrom": "999000000000000002", "idTo": "999000000000000100", "content": "hi", "msgType": "webchat", "ts": "1750000000000",
	}}}})
	next := func() *model.Message {
		for e := range events {
			if m, ok := e.(*model.Message); ok {
				return m
			}
		}
		return nil
	}
	got := next()
	sent, err := client.SendMessage(ctx, model.MessageContent{Msg: "hello", Quote: model.NewQuote(got)}, got.ThreadID, got.Type)
	if err != nil {
		t.Fatal(err)
	}
	echo := next()
	if echo.Data.MsgID != sent.Message.MsgID || !echo.IsSelf || echo.ThreadID != got.ThreadID || echo.Data.UIDFrom != fakezalo.UID {
		t.Errorf("echo %+v", echo)
	}
	cancel()
	if err := <-ended; !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
}

func TestRefusedCall(t *testing.T) {
	zalo := fakezalo.New(t)
	client, _ := loginWithQR(t, zalo)
	zalo.Answer("chat-test.chat.zalo.me/api/message/sms", func(map[string]any) (any, int) { return nil, 114 })
	_, err := client.SendMessage(t.Context(), model.MessageContent{Msg: "x"}, "999000000000000002", model.ThreadUser)
	var answer *APIError
	if !errors.As(err, &answer) || answer.Code != 114 {
		t.Errorf("got %v", err)
	}
	if _, err := client.GetAllFriends(t.Context(), struct {
		Count, Page int
		AvatarSize  model.AvatarSize
	}{}); err == nil {
		t.Error("a missing place gave no error")
	}
}
