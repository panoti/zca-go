// Package fakezalo is a pretend Zalo for tests: login pages, API and live connection, all on this computer. Requests
// reach it through Transport, whatever their host.
package fakezalo

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/panoti/zca-go/internal/wire"
)

const (
	// UID is the account that logs in.
	UID = "999000000000000001"
	// Secret is its session key.
	Secret = "MDEyMzQ1Njc4OWFiY2RlZg=="
	// EventKey encrypts the live events.
	EventKey = "ZmVkY2JhOTg3NjU0MzIxMA=="
	// SessionCookie is what a login gives, and what a request needs.
	SessionCookie = "zpw_sek"
)

// Server is a pretend Zalo.
type Server struct {
	http *httptest.Server
	t    testing.TB

	mu       sync.Mutex
	handlers map[string]http.HandlerFunc
	seen     []Seen
	settings map[string]any
	calls    map[string]func(params map[string]any) (any, int)
	frames   []Frame
	dials    []Dial
	conns    chan *Conn
}

// Seen is a request that arrived.
type Seen struct {
	Method, Place string
	Header        http.Header
	Query, Form   url.Values
}

// Dial is an attempt to open the live connection.
type Dial struct {
	Host, Cookie string
}

// Frame is a frame from the client.
type Frame struct {
	Header wire.Header
	Body   map[string]any
}

// Conn is a live connection, seen from Zalo.
type Conn struct {
	s  *Server
	ws *websocket.Conn
}

// New starts a pretend Zalo that ends with the test.
func New(t testing.TB) *Server {
	s := &Server{t: t, handlers: map[string]http.HandlerFunc{}, calls: map[string]func(map[string]any) (any, int){}, conns: make(chan *Conn, 16)}
	s.settings = map[string]any{
		"features":  map[string]any{"socket": map[string]any{"ping_interval": 3600000, "close_and_retry_codes": []int{}, "retries": map[string]any{}, "rotate_error_codes": []int{}}},
		"keepalive": map[string]any{},
	}
	s.http = httptest.NewUnstartedServer(http.HandlerFunc(s.serve))
	s.http.Config.ErrorLog = log.New(io.Discard, "", 0)
	s.http.Start()
	t.Cleanup(s.http.Close)
	s.addLogin()
	s.addQR()
	return s
}

type transport struct{ to *url.URL }

func (t transport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Host = r.URL.Host
	r.URL.Scheme, r.URL.Host = "http", t.to.Host
	return http.DefaultTransport.RoundTrip(r)
}

// Transport sends every request here.
func (s *Server) Transport() http.RoundTripper {
	to, _ := url.Parse(s.http.URL)
	return transport{to}
}

// Handle replaces the answer for one place, such as "id.zalo.me/account".
func (s *Server) Handle(place string, handler http.HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[place] = handler
}

// Answer makes a chat service answer with data, or with an error code if it is not 0. place is like
// "chat-test.chat.zalo.me/api/message/sms".
func (s *Server) Answer(place string, answer func(params map[string]any) (data any, code int)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls[place] = answer
}

// SetSocket changes a rule for the live connection. Call it before the login.
func (s *Server) SetSocket(name string, value any) {
	s.settings["features"].(map[string]any)["socket"].(map[string]any)[name] = value
}

// Seen returns the requests to one place.
func (s *Server) Seen(place string) []Seen {
	s.mu.Lock()
	defer s.mu.Unlock()
	var found []Seen
	for _, each := range s.seen {
		if each.Place == place {
			found = append(found, each)
		}
	}
	return found
}

// Dials returns all attempts to open the live connection.
func (s *Server) Dials() []Dial {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Dial{}, s.dials...)
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	place := r.Host + r.URL.Path
	if strings.HasPrefix(r.Host, "ws") {
		s.serveLive(w, r)
		return
	}
	_ = r.ParseForm()
	s.mu.Lock()
	s.seen = append(s.seen, Seen{Method: r.Method, Place: place, Header: r.Header.Clone(), Query: r.URL.Query(), Form: r.PostForm})
	handler, call := s.handlers[place], s.calls[place]
	s.mu.Unlock()
	switch {
	case handler != nil:
		handler(w, r)
	case call != nil:
		s.serveCall(w, r, call)
	default:
		http.Error(w, "no such place: "+place, http.StatusNotFound)
	}
}

func (s *Server) serveCall(w http.ResponseWriter, r *http.Request, call func(map[string]any) (any, int)) {
	if !hasSession(r) {
		http.Error(w, "no session", http.StatusUnauthorized)
		return
	}
	params := map[string]any{}
	if sealed := r.FormValue("params"); sealed != "" {
		text, err := wire.Open(Secret, sealed)
		if err != nil || json.Unmarshal(text, &params) != nil {
			http.Error(w, "params can't be read", http.StatusBadRequest)
			return
		}
	}
	data, code := call(params)
	text, _ := json.Marshal(map[string]any{"error_code": code, "error_message": "made up", "data": data})
	sealed, _ := wire.Seal(Secret, text)
	WriteJSON(w, map[string]any{"error_code": 0, "error_message": "", "data": sealed})
}

func hasSession(r *http.Request) bool {
	cookie, err := r.Cookie(SessionCookie)
	return err == nil && strings.HasPrefix(cookie.Value, "good")
}

// WriteJSON answers with JSON.
func WriteJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

// LoginData is the answer of a good login.
func LoginData() map[string]any {
	services := map[string][]string{}
	for _, name := range []string{"chat", "group", "group_poll", "group_cloud_message", "profile"} {
		services[name] = []string{"https://" + strings.ReplaceAll(name, "_", "-") + "-test.chat.zalo.me"}
	}
	return map[string]any{
		"uid": UID, "zpw_enk": Secret, "zpw_service_map_v3": services, "viewerkey": "made-up-viewer", "send2me_id": "999000000000000009",
		"zpw_ws": []string{"wss://ws1.zalo.test/", "wss://ws2.zalo.test/"},
	}
}

// WriteLogin answers a login with the encryption the client asked for.
func WriteLogin(w http.ResponseWriter, r *http.Request, answer any) {
	key := wire.DeriveLoginKey(r.FormValue("zcid"), r.FormValue("zcid_ext"))
	if _, err := key.Open(r.FormValue("params")); err != nil {
		http.Error(w, "params can't be read", http.StatusBadRequest)
		return
	}
	text, _ := json.Marshal(answer)
	WriteJSON(w, map[string]any{"error_code": 0, "error_message": "", "data": key.Seal(text)})
}

func (s *Server) addLogin() {
	s.Handle("chat.zalo.me/", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `<script>window.__ZaBUNDLENAME__ = "WEB"</script><script src="https://other.test/a.js"></script>
			<script defer src="https://zalo-chat-static.zadn.vn/v1/main.0a1b.js"></script>
			<script defer src="https://zalo-chat-static.zadn.vn/v1/default-embed-render.0a1b2c.js"></script>`)
	})
	s.Handle("zalo-chat-static.zadn.vn/v1/default-embed-render.0a1b2c.js", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `x={apiVersion:701,apiType:"embed"===__ZaBUNDLENAME__?31:32}`)
	})
	s.Handle("wpa.chat.zalo.me/api/login/getServerInfo", func(w http.ResponseWriter, _ *http.Request) {
		WriteJSON(w, map[string]any{"error_code": 0, "data": map[string]any{"setttings": s.settings, "extra_ver": map[string]any{"phonebook": 7}}})
	})
	s.Handle("wpa.chat.zalo.me/api/login/getLoginInfo", func(w http.ResponseWriter, r *http.Request) {
		if !hasSession(r) {
			WriteJSON(w, map[string]any{"error_code": 102, "error_message": "session is over", "data": nil})
			return
		}
		WriteLogin(w, r, map[string]any{"error_code": 0, "error_message": "", "data": LoginData()})
	})
}

func (s *Server) addQR() {
	s.Handle("id.zalo.me/account", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `<script src="https://stc-zlogin.zdn.vn/main-5.6.7.js"></script>`)
	})
	reply := func(data any) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			WriteJSON(w, map[string]any{"error_code": 0, "data": data})
		}
	}
	s.Handle("id.zalo.me/account/logininfo", reply(map[string]any{}))
	s.Handle("id.zalo.me/account/authen/qr/generate", reply(map[string]any{
		"code": "code-1", "token": "token-1", "image": "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("picture")),
	}))
	s.Handle("id.zalo.me/account/authen/qr/waiting-scan", reply(map[string]any{"display_name": "An", "avatar": "https://avatar.zalo.test/a"}))
	s.Handle("id.zalo.me/account/authen/qr/waiting-confirm", reply(nil))
	// The session cookie comes on the way, with a redirect.
	s.Handle("id.zalo.me/account/checksession", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "zpsid", Value: "made-up", Domain: "zalo.me", Path: "/", Secure: true})
		http.Redirect(w, r, "https://chat.zalo.me/index.html", http.StatusFound)
	})
	s.Handle("chat.zalo.me/index.html", func(w http.ResponseWriter, _ *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: SessionCookie, Value: "good-1", Domain: "chat.zalo.me", Path: "/", Secure: true, HttpOnly: true, Expires: time.Now().Add(time.Hour)})
	})
	s.Handle("jr.chat.zalo.me/jr/userinfo", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, map[string]any{"error_code": 0, "data": map[string]any{"logged": hasSession(r)}})
	})
}

func (s *Server) serveLive(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.dials = append(s.dials, Dial{Host: r.Host, Cookie: r.Header.Get("Cookie")})
	handler := s.handlers["live"]
	s.mu.Unlock()
	if handler != nil {
		handler(w, r)
		return
	}
	if !hasSession(r) {
		http.Error(w, "no session", http.StatusUnauthorized)
		return
	}
	ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		return
	}
	defer ws.CloseNow()
	conn := &Conn{s: s, ws: ws}
	conn.send(wire.Header{Version: 1, Cmd: 1, SubCmd: 1}, map[string]any{"key": EventKey})
	s.conns <- conn
	for {
		_, frame, err := ws.Read(r.Context())
		if err != nil {
			return
		}
		header, body, err := wire.UnpackFrame(frame)
		if err != nil {
			s.t.Errorf("bad frame from the client: %v", err)
			return
		}
		got := Frame{Header: header}
		_ = json.Unmarshal(body, &got.Body)
		s.mu.Lock()
		s.frames = append(s.frames, got)
		s.mu.Unlock()
	}
}

// Frames returns the frames that came from the client.
func (s *Server) Frames() []Frame {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Frame{}, s.frames...)
}

// Accept waits for the next live connection.
func (s *Server) Accept() *Conn {
	s.t.Helper()
	select {
	case conn := <-s.conns:
		return conn
	case <-time.After(5 * time.Second):
		s.t.Fatal("the client did not connect")
		return nil
	}
}
