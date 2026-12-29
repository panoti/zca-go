// Package jar is a cookie jar that can be saved and loaded again. Go's own jar can't: it gives back only names and
// values. The rules are those of RFC 6265, without a list of public suffixes: cookies come only from Zalo's hosts.
package jar

import (
	"cmp"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

// Cookie is one saved cookie.
type Cookie struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Domain   string `json:"domain"`
	Path     string `json:"path"`
	HostOnly bool   `json:"hostOnly,omitempty"`
	Secure   bool   `json:"secure,omitempty"`
	HTTPOnly bool   `json:"httpOnly,omitempty"`
	// Expires is zero for a cookie of this session.
	Expires time.Time `json:"expires,omitzero"`
}

// UnmarshalJSON also reads the cookies of zca-js ("key") and of browser extensions ("expirationDate" in seconds).
func (c *Cookie) UnmarshalJSON(data []byte) error {
	type plain Cookie
	raw := struct {
		*plain
		Key            string  `json:"key"`
		Expires        any     `json:"expires"`
		ExpirationDate float64 `json:"expirationDate"`
	}{plain: (*plain)(c)}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	c.Name = cmp.Or(c.Name, raw.Key)
	if text, ok := raw.Expires.(string); ok {
		c.Expires, _ = time.Parse(time.RFC3339, text) // zca-js writes "Infinity" for none
	} else if raw.ExpirationDate > 0 {
		c.Expires = time.UnixMilli(int64(raw.ExpirationDate * 1000))
	}
	return nil
}

type key struct{ domain, path, name string }

// Jar implements http.CookieJar.
type Jar struct {
	mu      sync.Mutex
	cookies map[key]Cookie
	now     func() time.Time
}

// New returns a jar with the saved cookies in it.
func New(cookies []Cookie) *Jar {
	j := &Jar{cookies: map[key]Cookie{}, now: time.Now}
	for _, c := range cookies {
		if c.Domain == "" {
			c.Domain = "chat.zalo.me"
		}
		c.Domain = normalizeHost(strings.TrimPrefix(c.Domain, "."))
		c.Path = cmp.Or(c.Path, "/")
		j.cookies[key{c.Domain, c.Path, c.Name}] = c
	}
	return j
}

// SetCookies stores the cookies of an answer.
func (j *Jar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	host := normalizeHost(u.Hostname())
	j.mu.Lock()
	defer j.mu.Unlock()
	now := j.now()
	for _, got := range cookies {
		c := Cookie{Name: got.Name, Value: got.Value, Path: got.Path, Secure: got.Secure, HTTPOnly: got.HttpOnly}
		c.Domain = normalizeHost(strings.TrimPrefix(got.Domain, "."))
		if c.Domain == "" {
			c.Domain, c.HostOnly = host, true
		} else if !matchDomain(host, c.Domain) || !strings.Contains(c.Domain, ".") {
			continue
		}
		if !strings.HasPrefix(c.Path, "/") {
			c.Path = defaultPath(u.Path)
		}
		switch {
		case got.MaxAge > 0:
			c.Expires = now.Add(time.Duration(got.MaxAge) * time.Second)
		case got.MaxAge < 0:
			c.Expires = now
		default:
			c.Expires = got.Expires
		}
		k := key{c.Domain, c.Path, c.Name}
		if isExpired(c, now) {
			delete(j.cookies, k)
		} else {
			j.cookies[k] = c
		}
	}
}

// Cookies returns what to send with a request.
func (j *Jar) Cookies(u *url.URL) []*http.Cookie {
	host, path := normalizeHost(u.Hostname()), cmp.Or(u.Path, "/")
	secure := u.Scheme == "https" || u.Scheme == "wss"
	var send []*http.Cookie
	for _, c := range j.All() {
		if c.HostOnly && host != c.Domain || !matchDomain(host, c.Domain) || !matchPath(path, c.Path) || c.Secure && !secure {
			continue
		}
		send = append(send, &http.Cookie{Name: c.Name, Value: c.Value})
	}
	return send
}

// All returns every cookie that is still valid, longest path first, for saving.
func (j *Jar) All() []Cookie {
	j.mu.Lock()
	defer j.mu.Unlock()
	now := j.now()
	all := make([]Cookie, 0, len(j.cookies))
	for k, c := range j.cookies {
		if isExpired(c, now) {
			delete(j.cookies, k)
			continue
		}
		all = append(all, c)
	}
	slices.SortFunc(all, func(a, b Cookie) int {
		return cmp.Or(cmp.Compare(len(b.Path), len(a.Path)), cmp.Compare(a.Domain, b.Domain), cmp.Compare(a.Name, b.Name), cmp.Compare(a.Path, b.Path))
	})
	return all
}

func isExpired(c Cookie, now time.Time) bool { return !c.Expires.IsZero() && !c.Expires.After(now) }

func normalizeHost(host string) string { return strings.ToLower(strings.TrimSuffix(host, ".")) }

func matchDomain(host, domain string) bool {
	return host == domain || strings.HasSuffix(host, "."+domain) && net.ParseIP(host) == nil
}

func matchPath(path, cookiePath string) bool {
	return path == cookiePath || strings.HasPrefix(path, cookiePath) &&
		(strings.HasSuffix(cookiePath, "/") || path[len(cookiePath)] == '/')
}

func defaultPath(path string) string {
	if i := strings.LastIndex(path, "/"); i > 0 {
		return path[:i]
	}
	return "/"
}
