package api

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCustom(t *testing.T) {
	client, sent := newRecordedClient(t)
	sent.answerWith(json.RawMessage(`{"a":1}`), false)
	answer, err := client.Custom(t.Context(), CustomCall{Service: "chat", Path: "/api/made/up", Post: true, Params: map[string]any{"b": 2}})
	if string(answer) != `{"a":1}` || err != nil {
		t.Error(string(answer), err)
	}
	request := openParams(t, sent.requests[0])
	if request.Method != "POST" || !strings.HasSuffix(request.URL, "/api/made/up") || string(request.Params) != `{"b":2}` {
		t.Error("wrong request", request)
	}
}
