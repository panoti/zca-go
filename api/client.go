// Package api has the calls of a logged-in account, one file per call. The names are those of zca-js: addReaction there
// is AddReaction here, in add_reaction.go. Get a Client with zca.Login or zca.LoginQR.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/panoti/zca-go/internal/jar"
	"github.com/panoti/zca-go/internal/session"
	"github.com/panoti/zca-go/internal/wire"
	"github.com/panoti/zca-go/model"
)

// Client is a logged-in account. Its methods can be used from several goroutines.
type Client struct {
	s *session.Session

	mu   sync.Mutex
	live *liveConnection

	uploads uploads
}

// Credentials are what is needed to log in again without a QR code. They give full access to the account: store them
// like a password.
type Credentials struct {
	IMEI      string       `json:"imei"`
	Cookies   []jar.Cookie `json:"cookies"`
	UserAgent string       `json:"userAgent"`
	Language  string       `json:"language,omitempty"`
	ViewerKey string       `json:"viewerKey,omitempty"`
}

// Credentials returns the current ones. Zalo changes the cookies, so save them after the login and every few hours.
func (c *Client) Credentials() Credentials {
	return Credentials{
		IMEI: c.s.IMEI, Cookies: c.s.Jar.All(), UserAgent: c.s.UserAgent, Language: c.s.Language, ViewerKey: c.s.ViewerKey,
	}
}

// SendToMeID is the chat with oneself, "Cloud của tôi". It is empty if Zalo didn't tell.
func (c *Client) SendToMeID() model.ID { return c.s.SendToMeID }

// do makes a call whose answer has nothing to read.
func (c *Client) do(ctx context.Context, r call) error {
	_, err := invoke[nothing](ctx, c, r)
	return err
}

// call is a request to one of Zalo's chat services.
type call struct {
	// service is the name in Zalo's list of addresses, or for a few calls the address itself.
	service string
	path    string
	// post sends params in the body, otherwise they are part of the address.
	post  bool
	query map[string]string
	// params are encrypted. nil sends none.
	params any
	// file is the body. The params are part of the address then.
	file *session.File
	// allow is an error code that still comes with an answer.
	allow int
	// inAddress sends the params of a post in the address, both sends them in the body too.
	inAddress, both bool
	// plain is for the few answers that are not encrypted.
	plain bool
}

// unpacked is a value that Zalo sends as JSON or as text with the JSON in it.
type unpacked[T any] struct{ value T }

func (p *unpacked[T]) UnmarshalJSON(data []byte) (err error) {
	p.value, err = readData[T](data)
	return err
}

// jsonText returns a value as text with JSON in it, which some parameters are.
func jsonText(value any) string {
	text, err := wire.EncodeJSON(value)
	if err != nil {
		return ""
	}
	return string(text)
}

// oneIf returns 1 for true, as Zalo writes it.
func oneIf(on bool) int {
	if on {
		return 1
	}
	return 0
}

// nothing is the answer of calls that only say whether they worked.
type nothing = json.RawMessage

// invoke makes a call and returns the decrypted answer.
func invoke[T any](ctx context.Context, c *Client, r call) (T, error) {
	var result T
	addresses := c.s.Services[r.service]
	if strings.HasPrefix(r.service, "https://") {
		addresses = []string{r.service}
	}
	if len(addresses) == 0 {
		return result, fmt.Errorf("zalo: Zalo gave no address for the service %q", r.service)
	}
	address, err := c.s.AddVersion(addresses[0] + r.path)
	if err != nil {
		return result, err
	}
	request := session.Request{Method: http.MethodGet, URL: address, Query: map[string]string{}}
	for name, value := range r.query {
		request.Query[name] = value
	}
	if r.file != nil {
		request.Method, request.File, request.Timeout = http.MethodPost, r.file, uploadTimeout
	} else if r.post {
		request.Method, request.Form = http.MethodPost, map[string]string{}
	}
	if r.params != nil {
		text, err := wire.EncodeJSON(r.params)
		if err != nil {
			return result, err
		}
		sealed, err := wire.Seal(c.s.SecretKey, text)
		if err != nil {
			return result, err
		}
		if request.Form != nil && !r.inAddress {
			request.Form["params"] = sealed
		}
		if request.Form == nil || r.inAddress || r.both {
			request.Query["params"] = sealed
		}
	}
	answer, err := c.s.Do(ctx, request)
	if err != nil {
		return result, err
	}
	if r.plain {
		return plainAnswer[T](answer)
	}
	return openAnswer[T](c.s.SecretKey, answer, r.allow)
}

// openAnswer checks both frames around the answer: the outer one and the encrypted one inside.
func openAnswer[T any](secret string, answer *session.Answer, allow int) (T, error) {
	var result T
	if err := answer.Check(); err != nil {
		return result, err
	}
	var outer struct {
		session.Reply
		Data string `json:"data"`
	}
	if err := answer.Decode(&outer); err != nil {
		return result, err
	}
	if err := outer.Err(); err != nil {
		return result, err
	}
	text, err := wire.Open(secret, outer.Data)
	if err != nil {
		return result, err
	}
	var inner struct {
		session.Reply
		Data json.RawMessage `json:"data"`
	}
	if err := wire.DecodeJSON(text, &inner); err != nil {
		return result, errors.New("zalo: the answer is not the JSON we expect")
	}
	if err := inner.Err(); err != nil && inner.ErrorCode != allow {
		return result, err
	}
	return readData[T](inner.Data)
}

func plainAnswer[T any](answer *session.Answer) (T, error) {
	var result T
	if err := answer.Check(); err != nil {
		return result, err
	}
	var frame struct {
		session.Reply
		Data json.RawMessage `json:"data"`
	}
	if err := answer.Decode(&frame); err != nil {
		return result, err
	}
	if err := frame.Err(); err != nil {
		return result, err
	}
	return readData[T](frame.Data)
}

func readData[T any](raw json.RawMessage) (T, error) {
	var result T
	// Some answers are text with the JSON in it.
	var data model.JSONText
	_ = data.UnmarshalJSON(raw)
	if len(data) > 0 && string(data) != `""` {
		if err := wire.DecodeJSON(data, &result); err != nil {
			return result, errors.New("zalo: the answer is not the JSON we expect")
		}
	}
	return result, nil
}
