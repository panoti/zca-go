package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/panoti/zca-go/internal/golden"
	"github.com/panoti/zca-go/internal/session"
	"github.com/panoti/zca-go/internal/wire"
	"github.com/panoti/zca-go/model"
)

const (
	testUID    = "999000000000000001"
	testSecret = "MDEyMzQ1Njc4OWFiY2RlZg=="
)

// sentRequest is a request as upstream/record.mjs writes it.
type sentRequest struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Query   map[string]string `json:"query"`
	Form    map[string]string `json:"form,omitempty"`
	Params  json.RawMessage   `json:"params,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

// recorder is a transport that writes requests down and answers without a network.
type recorder struct {
	t        *testing.T
	requests []sentRequest
	answer   func(sentRequest) string
}

func (r *recorder) RoundTrip(request *http.Request) (*http.Response, error) {
	flat := func(values map[string][]string) map[string]string {
		one := map[string]string{}
		for name, value := range values {
			one[name] = strings.Join(value, ", ")
		}
		return one
	}
	sent := sentRequest{Method: request.Method, URL: "https://" + request.URL.Host + request.URL.Path, Query: flat(request.URL.Query())}
	if request.Body != nil {
		body, _ := io.ReadAll(request.Body)
		form, err := url.ParseQuery(string(body))
		if err != nil {
			r.t.Errorf("body of %s: %v", sent.URL, err)
		}
		sent.Form = flat(form)
	}
	sent.Headers = map[string]string{}
	for name, value := range flat(request.Header) {
		sent.Headers[strings.ToLower(name)] = value
	}
	r.requests = append(r.requests, sent)
	return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(bytes.NewBufferString(r.answer(sent))), Request: request}, nil
}

// newRecordedClient returns a client with the same made-up account as record.mjs.
func newRecordedClient(t *testing.T) (*Client, *recorder) {
	sealed, err := wire.Seal(testSecret, []byte(`{"error_code":0,"data":null}`))
	if err != nil {
		t.Fatal(err)
	}
	r := &recorder{t: t, answer: func(sentRequest) string { return `{"error_code":0,"data":"` + sealed + `"}` }}
	s := session.New(session.Config{
		IMEI: "made-up-imei", UserAgent: "made-up-agent", APIType: 30, APIVersion: 695, Transport: r,
	})
	s.Now = func() time.Time { return time.UnixMilli(1750000000000) }
	s.NewZCIDExt = func() string { return "6b851eb8" }
	s.UID, s.SecretKey, s.PhonebookNo = testUID, testSecret, 7
	s.Services = map[string][]string{}
	for _, name := range []string{"profile", "group", "group_poll", "group_cloud_message", "chat"} {
		s.Services[name] = []string{"https://" + strings.ReplaceAll(name, "_", "-") + ".zalo.test"}
	}
	return &Client{s: s}, r
}

// arguments are the arguments of a recorded call.
type arguments struct {
	t    *testing.T
	list []json.RawMessage
}

// read reads argument i into value. A missing one leaves it as it is.
func (a arguments) read(i int, value any) {
	a.t.Helper()
	if i < len(a.list) {
		if err := json.Unmarshal(a.list[i], value); err != nil {
			a.t.Fatalf("argument %d: %v", i, err)
		}
	}
}

// ids reads one id or a list of ids.
func (a arguments) ids(i int) []model.ID {
	a.t.Helper()
	var list []model.ID
	if a.list[i][0] != '[' {
		list = make([]model.ID, 1)
		a.read(i, &list[0])
	} else {
		a.read(i, &list)
	}
	return list
}

// recordedCalls notes which recordings have a test.
var recordedCalls = map[string]bool{}

// compareCall makes every recorded call of zca-js with this library and compares the requests.
func compareCall(t *testing.T, name string, invoke func(ctx context.Context, c *Client, args arguments) error) {
	recordedCalls[name] = true
	var cases []struct {
		Title    string
		Args     []json.RawMessage
		Refused  bool
		Requests []sentRequest
	}
	golden.Load(t, "calls/"+name+".json", &cases)
	for _, each := range cases {
		t.Run(each.Title, func(t *testing.T) {
			client, sent := newRecordedClient(t)
			err := invoke(t.Context(), client, arguments{t, each.Args})
			if (err != nil) != each.Refused {
				t.Fatalf("error %v, but zca-js refused: %v", err, each.Refused)
			}
			for i := range sent.requests {
				sent.requests[i] = openParams(t, sent.requests[i])
			}
			for _, difference := range golden.Diff(each.Requests, append([]sentRequest{}, sent.requests...)) {
				t.Error(difference)
			}
		})
	}
}

// openParams decrypts the parameters, as record.mjs does.
func openParams(t *testing.T, r sentRequest) sentRequest {
	holder := r.Query
	if r.Form["params"] != "" {
		holder = r.Form
	}
	r.Params, r.Headers = json.RawMessage("null"), nil
	if sealed := holder["params"]; sealed != "" {
		text, err := wire.Open(testSecret, sealed)
		if err != nil {
			t.Fatal(err)
		}
		r.Params = text
		delete(holder, "params")
	}
	return r
}

// TestMain checks that no recording is without a test.
func TestMain(m *testing.M) {
	code := m.Run()
	if code == 0 && !isFiltered() {
		files, _ := filepath.Glob("../upstream/golden/calls/*.json")
		for _, file := range files {
			if name := strings.TrimSuffix(filepath.Base(file), ".json"); !recordedCalls[name] {
				os.Stderr.WriteString("no test compares the recording of " + name + "\n")
				code = 1
			}
		}
	}
	os.Exit(code)
}

func isFiltered() bool {
	for _, arg := range os.Args {
		if strings.HasPrefix(arg, "-test.run=") || strings.HasPrefix(arg, "-test.skip=") || strings.HasPrefix(arg, "-test.list=") {
			return true
		}
	}
	return false
}
