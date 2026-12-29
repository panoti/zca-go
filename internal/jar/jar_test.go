package jar

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"
)

func parse(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func names(cookies []*http.Cookie) string {
	text := ""
	for _, c := range cookies {
		text += c.Name + "=" + c.Value + ";"
	}
	return text
}

func TestScope(t *testing.T) {
	j := New(nil)
	j.SetCookies(parse(t, "https://id.zalo.me/account/login"), []*http.Cookie{
		{Name: "wide", Value: "1", Domain: ".zalo.me", Path: "/"},
		{Name: "host", Value: "2", Path: "/"},
		{Name: "deep", Value: "3"},
		{Name: "secure", Value: "4", Domain: "zalo.me", Path: "/", Secure: true},
		{Name: "foreign", Value: "5", Domain: "example.com", Path: "/"},
		{Name: "top", Value: "6", Domain: "me", Path: "/"},
		{Name: "gone", Value: "7", Path: "/", MaxAge: -1},
		{Name: "old", Value: "8", Path: "/", Expires: time.Unix(1, 0)},
	})
	for raw, want := range map[string]string{
		"https://id.zalo.me/account/x":  "deep=3;host=2;secure=4;wide=1;",
		"https://id.zalo.me/accounts":   "host=2;secure=4;wide=1;",
		"https://chat.zalo.me/":         "secure=4;wide=1;",
		"http://chat.zalo.me":           "wide=1;",
		"wss://ws.chat.zalo.me/?t=1":    "secure=4;wide=1;",
		"https://notzalo.me/":           "",
		"https://zalo.me.example.com/x": "",
	} {
		if got := names(j.Cookies(parse(t, raw))); got != want {
			t.Errorf("%s: got %q, want %q", raw, got, want)
		}
	}
}

func TestReplaceAndExpire(t *testing.T) {
	j, u := New(nil), parse(t, "https://chat.zalo.me/")
	now := time.Unix(1000, 0)
	j.now = func() time.Time { return now }
	j.SetCookies(u, []*http.Cookie{{Name: "a", Value: "1", MaxAge: 60}})
	j.SetCookies(u, []*http.Cookie{{Name: "a", Value: "2", MaxAge: 60}})
	if got := names(j.Cookies(u)); got != "a=2;" {
		t.Errorf("got %q", got)
	}
	now = now.Add(61 * time.Second)
	if got := names(j.Cookies(u)); got != "" {
		t.Errorf("expired, but got %q", got)
	}
}

func TestSaveAndLoad(t *testing.T) {
	j, u := New(nil), parse(t, "https://chat.zalo.me/")
	j.SetCookies(u, []*http.Cookie{{Name: "host", Value: "1"}, {Name: "wide", Value: "2", Domain: "zalo.me", Path: "/", MaxAge: 3600, Secure: true}})
	saved, err := json.Marshal(j.All())
	if err != nil {
		t.Fatal(err)
	}
	var cookies []Cookie
	if err := json.Unmarshal(saved, &cookies); err != nil {
		t.Fatal(err)
	}
	loaded := New(cookies)
	if got := names(loaded.Cookies(u)); got != "host=1;wide=2;" {
		t.Errorf("got %q", got)
	}
	if got := names(loaded.Cookies(parse(t, "https://id.zalo.me/"))); got != "wide=2;" {
		t.Errorf("host-only was lost: %q", got)
	}
}

func TestOtherFormats(t *testing.T) {
	var cookies []Cookie
	err := json.Unmarshal([]byte(`[
		{"key":"tough","value":"1","domain":"zalo.me","path":"/","expires":"Infinity","hostOnly":false},
		{"key":"dated","value":"2","domain":"zalo.me","path":"/","expires":"2999-01-01T00:00:00.000Z"},
		{"name":"browser","value":"3","domain":".zalo.me","path":"/","expirationDate":32503680000.5},
		{"name":"past","value":"4","domain":".zalo.me","path":"/","expirationDate":1000}]`), &cookies)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(New(cookies).Cookies(parse(t, "https://chat.zalo.me/"))); got != "browser=3;dated=2;tough=1;" {
		t.Errorf("got %q", got)
	}
}
