package session

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/panoti/zca-go/errs"
	"github.com/panoti/zca-go/internal/wire"
)

const (
	defaultTimeout = time.Minute
	maxAnswer      = 64 << 20
	maxRedirects   = 10
)

// Request is one request to Zalo.
type Request struct {
	Method string
	URL    string
	Query  map[string]string
	// Form is sent as the body, if set.
	Form map[string]string
	// Header is added to the usual headers and wins over them.
	Header map[string]string
	// Timeout is one minute if not set.
	Timeout time.Duration
	// Bare leaves out our headers and cookies: for files on other servers.
	Bare bool
}

// Answer is what came back, whatever its status.
type Answer struct {
	Status int
	Body   []byte
}

// Check returns an error unless the status is a success.
func (a *Answer) Check() error {
	if a.Status < 200 || a.Status > 299 {
		return &errs.APIError{Status: a.Status}
	}
	return nil
}

// AddVersion adds the API version, as every address needs it except the login page and the server information.
func (s *Session) AddVersion(address string) (string, error) {
	u, err := url.Parse(address)
	if err != nil {
		return "", errors.New("zalo: Zalo gave an address that can't be read")
	}
	query := u.Query()
	query.Set("zpw_ver", cmp.Or(query.Get("zpw_ver"), strconv.Itoa(s.APIVersion)))
	query.Set("zpw_type", cmp.Or(query.Get("zpw_type"), strconv.Itoa(s.APIType)))
	u.RawQuery = query.Encode()
	return u.String(), nil
}

// Do makes a request. An error means there was no answer.
func (s *Session) Do(ctx context.Context, r Request) (*Answer, error) {
	ctx, cancel := context.WithTimeout(ctx, cmp.Or(r.Timeout, defaultTimeout))
	defer cancel()
	u, err := url.Parse(r.URL)
	if err != nil {
		return nil, errors.New("zalo: Zalo gave an address that can't be read")
	}
	if len(r.Query) > 0 {
		query := u.Query()
		for name, value := range r.Query {
			query.Set(name, value)
		}
		u.RawQuery = query.Encode()
	}
	place := u.Host + u.Path

	var body io.Reader
	if r.Form != nil {
		form := url.Values{}
		for name, value := range r.Form {
			form.Set(name, value)
		}
		body = bytes.NewBufferString(form.Encode())
	}
	request, err := http.NewRequestWithContext(ctx, cmp.Or(r.Method, http.MethodGet), u.String(), body)
	if err != nil {
		return nil, errors.New("zalo: the request to " + place + " can't be built")
	}
	// Accept-Encoding is left to Go: setting it would stop it from unpacking the answer.
	headers := map[string]string{
		"Accept":          "application/json, text/plain, */*",
		"Accept-Language": "en-US,en;q=0.9",
		"Content-Type":    "application/x-www-form-urlencoded",
		"Origin":          "https://chat.zalo.me",
		"Referer":         "https://chat.zalo.me/",
		"User-Agent":      s.UserAgent,
	}
	client := http.Client{Transport: s.Transport, Jar: s.Jar, CheckRedirect: checkRedirect}
	if r.Bare {
		client.Jar, headers = nil, map[string]string{"User-Agent": s.UserAgent}
	}
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	for name, value := range r.Header {
		request.Header.Set(name, value)
	}

	start := time.Now()
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("zalo: no answer from %s: %w", place, WithoutURL(err))
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, maxAnswer+1))
	if err != nil {
		return nil, fmt.Errorf("zalo: answer from %s broke off: %w", place, WithoutURL(err))
	}
	if len(data) > maxAnswer {
		return nil, fmt.Errorf("zalo: answer from %s is too large", place)
	}
	s.Log.Debug("zalo request", "method", request.Method, "to", place, "status", response.StatusCode, "took", time.Since(start))
	return &Answer{Status: response.StatusCode, Body: data}, nil
}

func checkRedirect(request *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return errors.New("too many redirects")
	}
	request.Header.Set("Referer", "https://id.zalo.me/")
	return nil
}

// WithoutURL takes the address out of a network error: its query has the device id and encrypted parameters.
func WithoutURL(err error) error {
	var withURL *url.Error
	if errors.As(err, &withURL) {
		return withURL.Err
	}
	return err
}

// Reply is the frame around every answer.
type Reply struct {
	ErrorCode    int    `json:"error_code"`
	ErrorMessage string `json:"error_message"`
}

// Err returns the refusal in the answer, if it is one.
func (r Reply) Err() error {
	if r.ErrorCode == 0 {
		return nil
	}
	return &errs.APIError{Code: r.ErrorCode, Message: r.ErrorMessage}
}

// Decode reads JSON in an answer.
func (a *Answer) Decode(value any) error {
	if err := wire.DecodeJSON(a.Body, value); err != nil {
		return errors.New("zalo: the answer is not the JSON we expect")
	}
	return nil
}
