package api

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/panoti/zca-go/errs"
	"github.com/panoti/zca-go/internal/golden"
)

// checkRequests compares login requests, headers too.
func checkRequests(t *testing.T, want, got []sentRequest) {
	t.Helper()
	for _, r := range want {
		// zca-js spells these two names in two ways and so sends its usual value and the
		// page's own one. A browser sends only the second, and so do we.
		for name, usual := range map[string]string{"accept": "application/json, text/plain, */*, ", "accept-language": "en-US,en;q=0.9, "} {
			if value, ok := strings.CutPrefix(r.Headers[name], usual); ok {
				r.Headers[name] = value
			}
		}
	}
	for _, list := range [][]sentRequest{want, got} {
		for i := range list {
			if list[i].Headers["cookie"] == "" {
				delete(list[i].Headers, "cookie") // zca-js sends an empty one
			}
		}
	}
	for _, difference := range golden.Diff(want, got) {
		t.Error(difference)
	}
}

func TestLoginRequests(t *testing.T) {
	var want struct {
		Session []sentRequest
	}
	golden.Load(t, "login.json", &want)
	client, sent := newRecordedClient(t)
	sent.answer = func(sentRequest) string { return `{"error_code":0,"data":""}` }
	_, _ = getServerInfo(t.Context(), client.s, serverInfoOptions{spMtn: -1, bkt: -1, sentViewer: "made-up-viewer"})
	_, _ = getLoginInfo(t.Context(), client.s)
	_, _ = getServerInfo(t.Context(), client.s, serverInfoOptions{spMtn: 3, bkt: 4, floatMenuPos: "null"})
	checkRequests(t, want.Session, sent.requests)
}

func TestScanQR(t *testing.T) {
	defer func(pause time.Duration) { pollPause = pause }(pollPause)
	pollPause = 0
	type event struct {
		Type *int
		Data struct {
			Code, Token, Image, Avatar string
			DisplayName                string `json:"display_name"`
		}
		Error string
	}
	var want struct {
		QR map[string]struct {
			Answers  map[string][]json.RawMessage
			Events   []event
			Requests []sentRequest
		}
	}
	golden.Load(t, "login.json", &want)
	wantErrors := map[string]error{"declined on the phone": errs.ErrQRDeclined, "expired after the scan": errs.ErrQRExpired}
	for title, flow := range want.QR {
		t.Run(title, func(t *testing.T) {
			client, sent := newRecordedClient(t)
			sent.answer = func(r sentRequest) string {
				u, _ := url.Parse(r.URL)
				list := flow.Answers[u.Path]
				if len(list) == 0 {
					t.Fatalf("a request too many to %s", r.URL)
				}
				flow.Answers[u.Path] = list[1:]
				var page string
				if json.Unmarshal(list[0], &page) == nil {
					return page
				}
				return string(list[0])
			}
			var events []QREvent
			err := ScanQR(t.Context(), client.s, func(e QREvent) { events = append(events, e) })

			// In zca-js 0 is a code to show and 2 a scan. Expired (1) and declined (3) are errors here.
			var wanted []event
			failed := false
			for _, e := range flow.Events {
				if e.Type != nil && (*e.Type == 0 || *e.Type == 2) {
					wanted = append(wanted, e)
				}
				failed = failed || e.Error != ""
			}
			if (err != nil) != failed {
				t.Errorf("error %v, but zca-js failed: %v", err, failed)
			}
			if special := wantErrors[title]; special != nil && !errors.Is(err, special) {
				t.Errorf("error %v, want %v", err, special)
			}
			if len(events) != len(wanted) {
				t.Fatalf("%d events, want %d", len(events), len(wanted))
			}
			for i, w := range wanted {
				got := QREvent{Type: QRCodeScanned, DisplayName: w.Data.DisplayName, Avatar: w.Data.Avatar}
				if *w.Type == 0 {
					image, _ := base64.StdEncoding.DecodeString(w.Data.Image)
					got = QREvent{Type: QRCodeGenerated, Code: w.Data.Code, Token: w.Data.Token, Image: image}
				}
				if differences := golden.Diff(got, events[i]); len(differences) > 0 {
					t.Errorf("event %d: %v", i, differences)
				}
			}
			checkRequests(t, flow.Requests, sent.requests)
		})
	}
}

func TestScanQRExpiresUnscanned(t *testing.T) {
	defer func(lifetime time.Duration) { qrLifetime = lifetime }(qrLifetime)
	qrLifetime = 20 * time.Millisecond
	client, sent := newRecordedClient(t)
	sent.answer = func(r sentRequest) string {
		switch r.URL {
		case accountURL:
			return `https://stc-zlogin.zdn.vn/main-1.js`
		case accountURL + "/authen/qr/generate":
			return `{"error_code":0,"data":{"code":"c","token":"t","image":""}}`
		}
		return `{"error_code":8}`
	}
	if err := ScanQR(t.Context(), client.s, nil); !errors.Is(err, errs.ErrQRExpired) {
		t.Errorf("got %v", err)
	}
}
