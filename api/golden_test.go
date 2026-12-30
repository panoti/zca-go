package api

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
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
	File    *sentFile         `json:"file,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

type sentFile struct {
	Field string `json:"field"`
	Name  string `json:"name"`
	Type  string `json:"type"`
	MD5   string `json:"md5"`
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
	if kind, more, _ := mime.ParseMediaType(request.Header.Get("Content-Type")); kind == "multipart/form-data" {
		body := multipart.NewReader(request.Body, more["boundary"])
		part, err := body.NextPart()
		if err != nil {
			r.t.Fatal(err)
		}
		content, err := io.ReadAll(part)
		if err != nil {
			r.t.Errorf("body of %s: %v", sent.URL, err)
		}
		if _, err = body.NextPart(); err != io.EOF {
			r.t.Errorf("body of %s has no end: %v", sent.URL, err)
		}
		sent.File = &sentFile{part.FormName(), part.FileName(), part.Header.Get("Content-Type"), fmt.Sprintf("%x", md5.Sum(content))}
	} else if request.Body != nil {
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
	if request.Method == http.MethodHead {
		return &http.Response{StatusCode: 200, Header: http.Header{}, ContentLength: 4321, Body: http.NoBody, Request: request}, nil
	}
	return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(bytes.NewBufferString(r.answer(sent))), Request: request}, nil
}

// answerWith sets the data of every answer.
func (r *recorder) answerWith(data json.RawMessage, plain bool) {
	if data == nil {
		data = json.RawMessage("null")
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, data); err != nil {
		r.t.Fatal(err)
	}
	text := `{"error_code":0,"data":` + compact.String() + `}`
	if !plain {
		sealed, err := wire.Seal(testSecret, []byte(text))
		if err != nil {
			r.t.Fatal(err)
		}
		text = `{"error_code":0,"data":"` + sealed + `"}`
	}
	r.answer = func(sentRequest) string { return text }
}

// newRecordedClient returns a client with the same made-up account as record.mjs.
func newRecordedClient(t *testing.T) (*Client, *recorder) {
	r := &recorder{t: t}
	r.answerWith(nil, false)
	s := session.New(session.Config{
		IMEI: "made-up-imei", UserAgent: "made-up-agent", APIType: 30, APIVersion: 695, Transport: r,
	})
	s.Now = func() time.Time { return time.UnixMilli(1750000000000) }
	s.NewZCIDExt = func() string { return "6b851eb8" }
	s.UID, s.SecretKey, s.PhonebookNo = testUID, testSecret, 7
	s.Services = map[string][]string{}
	for _, name := range []string{
		"profile", "group", "group_poll", "group_cloud_message", "chat", "friend", "file", "group_board", "conversation", "sticker",
		"catalog", "zimsg", "quick_message", "label", "auto_reply", "alias", "reaction", "friend_board", "aext",
	} {
		s.Services[name] = []string{"https://" + strings.ReplaceAll(name, "_", "-") + ".zalo.test"}
	}
	s.SendToMeID = "9995"
	s.Settings.Features.ShareFile = session.ShareFile{MaxFile: 50, MaxSizeV3: 1000, ChunkSize: 4, RestrictedExtFile: model.JSONText(`["exe"]`)}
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
	if i < len(a.list) && string(a.list[i]) != `"$undefined"` {
		if err := json.Unmarshal(a.list[i], value); err != nil {
			a.t.Fatalf("argument %d: %v", i, err)
		}
	}
}

// arg reads argument i. A missing one is the zero value.
func arg[T any](a arguments, i int) (value T) {
	a.t.Helper()
	a.read(i, &value)
	return value
}

// testFile is a file as the cases describe it.
type testFile struct {
	Name          string `json:"$file"`
	Size          int
	Width, Height int
}

func (f *testFile) source() model.AttachmentSource {
	if f == nil {
		return model.AttachmentSource{}
	}
	return model.AttachmentSource{Name: f.Name, Data: bytes.Repeat([]byte("a"), f.Size), Width: f.Width, Height: f.Height}
}

// ids reads one id or a list of ids.
func (a arguments) ids(i int) []model.ID {
	a.t.Helper()
	var list []model.ID
	if string(a.list[i]) == `"$undefined"` {
		return nil
	}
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
func compareCall(t *testing.T, name string, try func(ctx context.Context, c *Client, args arguments) error) {
	recordedCalls[name] = true
	var cases []struct {
		Title    string
		Args     []json.RawMessage
		Answer   json.RawMessage
		Plain    bool
		Refused  bool
		Requests []sentRequest
	}
	golden.Load(t, "calls/"+name+".json", &cases)
	for _, each := range cases {
		t.Run(each.Title, func(t *testing.T) {
			client, sent := newRecordedClient(t)
			client.live = &liveConnection{} // some calls need one
			sent.answerWith(each.Answer, each.Plain)
			var file struct{ FileID model.ID }
			if json.Unmarshal(each.Answer, &file) == nil && file.FileID != "" {
				client.uploads.arrived(file.FileID, "https://files.zalo.test/"+string(file.FileID))
			}
			err := try(t.Context(), client, arguments{t, each.Args})
			if (err != nil) != each.Refused {
				t.Fatalf("error %v, but zca-js refused: %v", err, each.Refused)
			}
			for i := range sent.requests {
				sent.requests[i] = openParams(t, sent.requests[i])
			}
			for _, difference := range golden.Diff(alikeIDs(t, each.Requests), alikeIDs(t, sent.requests)) {
				t.Error(difference)
			}
		})
	}
}

var clientID = regexp.MustCompile(`"clientId":("?)17500000000\d\d\b`)

// alikeIDs makes the client ids of several requests of one call the same. Ours are always different; those of zca-js are
// all the current time.
func alikeIDs(t *testing.T, requests []sentRequest) []sentRequest {
	if len(requests) < 2 {
		return append([]sentRequest{}, requests...)
	}
	text, err := json.Marshal(requests)
	if err != nil {
		t.Fatal(err)
	}
	var result []sentRequest
	if err := json.Unmarshal(clientID.ReplaceAll(text, []byte(`"clientId":${1}1`)), &result); err != nil {
		t.Fatal(err)
	}
	return result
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
	time.Local = time.UTC // as in record.mjs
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
