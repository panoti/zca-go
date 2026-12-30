package api

import (
	"encoding/json"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/panoti/zca-go/internal/fakezalo"
	"github.com/panoti/zca-go/model"
)

func TestGetLastSeen(t *testing.T) {
	client, sent := newRecordedClient(t)
	// Zalo puts a whole answer as text into the answer.
	inner, _ := json.Marshal(`{"error_code":0,"error_message":"","data":{"clearUnreadInfo":[
		{"idTo":"9991","isGroup":false,"lastMsgId":"9995","lastCliMsgId":"9996"},
		{"idTo":9992,"isGroup":1,"lastMsgId":9997},
		{"idTo":"9993","isGroup":0,"lastMsgId":0}]}}`)
	sent.answerWith(json.RawMessage(`{"data":`+string(inner)+`}`), false)
	var users []model.ID
	for i := range 51 {
		users = append(users, model.ID(strconv.Itoa(999100+i)))
	}
	got, err := client.GetLastSeen(t.Context(), users, []model.ID{"9992"})
	one := []model.LastSeen{
		{Type: model.ThreadUser, ThreadID: "9991", MsgID: "9995", CliMsgID: "9996"},
		{Type: model.ThreadGroup, ThreadID: "9992", MsgID: "9997"},
	}
	if err != nil || !reflect.DeepEqual(got, append(one, one...)) {
		t.Errorf("got %+v, %v", got, err)
	}
	if len(sent.requests) != 2 {
		t.Fatalf("%d requests", len(sent.requests))
	}
	for i, want := range []struct{ people, groups int }{{50, 1}, {1, 0}} {
		request := openParams(t, sent.requests[i])
		if request.Method != "GET" || request.URL != "https://chat.zalo.test/api/preloadconvers/get-last-seen" {
			t.Error("asked", request.Method, request.URL)
		}
		var params struct{ Param string }
		var lists struct{ Group, OneOne []string }
		if json.Unmarshal(request.Params, &params) != nil || json.Unmarshal([]byte(params.Param), &lists) != nil {
			t.Fatalf("params: %s", request.Params)
		}
		if len(lists.OneOne) != want.people || len(lists.Group) != want.groups || lists.Group == nil {
			t.Errorf("request %d: %+v", i, lists)
		}
	}
	if got, err := client.GetLastSeen(t.Context(), nil, nil); got != nil || err != nil || len(sent.requests) != 2 {
		t.Error("asked about nothing", got, err)
	}
}

func TestOpenLastSeen(t *testing.T) {
	for answer, want := range map[string]int{
		`{"data":"{\"error_code\":0,\"data\":{\"clearUnreadInfo\":[{},{}]}}"}`: 2,
		`{"data":{"error_code":0,"data":{"clearUnreadInfo":[{}]}}}`:            1,
		`{"data":"{\"error_code\":0,\"data\":{}}"}`:                            0,
		`{"data":"{\"error_code\":114,\"error_message\":\"no\"}"}`:             -1,
		`{"data":"no JSON"}`:       -1,
		`{"clearUnreadInfo":[{}]}`: 1,
		`{"data":null}`:            0,
		`{}`:                       0,
		`null`:                     0,
		``:                         0,
		`{"other":[{}]}`:           -1,
		`[]`:                       -1,
	} {
		list, err := openLastSeen(json.RawMessage(answer))
		if (err != nil) != (want < 0) || err == nil && len(list) != want {
			t.Errorf("%s: %d, %v", answer, len(list), err)
		}
	}
}

func TestMuteUntil(t *testing.T) {
	var mutes Mutes
	err := json.Unmarshal([]byte(`{"chatEntries":[{"id":"9991","duration":3600,"systemTime":1750000000},{"id":"9992","duration":-1,"systemTime":"1750000000"}]}`), &mutes)
	if err != nil {
		t.Fatal(err)
	}
	if got := mutes.ChatEntries[0].Until(); !got.Equal(time.Unix(1750003600, 0)) {
		t.Error("an hour ends at", got)
	}
	if got := mutes.ChatEntries[1].Until(); !got.IsZero() {
		t.Error("forever ends at", got)
	}
}

// eventsOf returns what comes out of these frames, without the messages.
func eventsOf(t *testing.T, send func(*fakezalo.Conn)) (got []model.Event) {
	zalo := fakezalo.New(t)
	events, _ := listen(t.Context(), login(t, zalo))
	conn := zalo.Accept()
	send(conn)
	conn.Send(501, 0, 2, text("999000000000000101", "end"))
	for e := range events {
		switch e := e.(type) {
		case *model.Connected:
		case *model.Message:
			if e.Data.MsgID == "999000000000000101" {
				return got
			}
		default:
			got = append(got, e)
		}
	}
	return got
}

type object = map[string]any

func controls(contents ...object) object {
	var list []any
	for _, content := range contents {
		list = append(list, object{"controlId": 1, "content": content})
	}
	return object{"data": object{"controls": list}}
}

func compareEvents(t *testing.T, got []model.Event, want ...model.Event) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		g, _ := json.Marshal(got)
		w, _ := json.Marshal(want)
		t.Errorf("got  %s\nwant %s", g, w)
	}
}

func TestListenMute(t *testing.T) {
	soon := time.Now().Unix() + 60
	got := eventsOf(t, func(conn *fakezalo.Conn) {
		mute := func(act string, data any) object { return object{"act_type": "mute", "act": act, "data": data} }
		conn.Send(601, 0, 2, controls(
			mute("set", object{"toId": "9991", "muteType": 1, "duration": -1, "systemTime": soon}),
			mute("set", `{"toId":"9992","muteType":"2","duration":60,"systemTime":`+strconv.FormatInt(soon, 10)+`}`),
			mute("set", object{"toId": "9993", "muteType": 1, "duration": 60, "systemTime": soon - 600}), // over already
			mute("unset", object{"toId": "9991", "muteType": 1}),
			mute("other", object{"toId": "9991"}),
			mute("set", object{"duration": -1}),
		))
	})
	compareEvents(t, got,
		&model.MuteChanged{Type: model.ThreadUser, ThreadID: "9991", Muted: true},
		&model.MuteChanged{Type: model.ThreadGroup, ThreadID: "9992", Muted: true, Until: time.Unix(soon+60, 0)},
		&model.MuteChanged{Type: model.ThreadUser, ThreadID: "9991"},
	)
}

func TestListenUnreadMark(t *testing.T) {
	got := eventsOf(t, func(conn *fakezalo.Conn) {
		mark := func(act string, content any) object {
			return object{"act_type": "mark_unread", "act": act, "content": content}
		}
		conn.Send(601, 0, 2, controls(
			mark("add", `{"convsUser":[{"id":"9991","cliMsgId":"1","fromUid":"0","ts":1}],"convsGroup":[{"id":9992,"cliMsgId":"1"}]}`),
			mark("remove", `{"convsUser":["9991",null],"convsGroup":[]}`),
			mark("remove", `{"convsGroup":["9992"]}`),
			mark("add", `{"convsUser":[],"convsGroup":[]}`),
			mark("other", `{"convsUser":["9991"]}`),
			mark("add", "[]"),
		))
	})
	compareEvents(t, got,
		&model.UnreadMarkChanged{Marked: true, Users: []model.ID{"9991"}, Groups: []model.ID{"9992"}},
		&model.UnreadMarkChanged{Users: []model.ID{"9991"}, Groups: []model.ID{}},
		&model.UnreadMarkChanged{Groups: []model.ID{"9992"}},
	)
}

func TestListenReadElsewhere(t *testing.T) {
	seen := []any{
		object{"idTo": "9991", "isGroup": false, "lastMsgId": "9995", "lastCliMsgId": "9996"},
		object{"idTo": "9992", "isGroup": true, "lastMsgId": "9997"},
		object{"type": 2, "sct": 1, "idTo": "9993", "isGroup": 0, "lastMsgId": "9995"}, // a folder
		object{"idTo": "9994", "isGroup": 0, "lastMsgId": 0},
	}
	got := eventsOf(t, func(conn *fakezalo.Conn) {
		conn.Send(521, 0, 2, object{"data": object{"groupMsgs": []any{}, "clearUnreads": seen}})
		conn.Send(502, 0, 2, object{"data": object{"clearUnreads": seen[:1]}})
		conn.Send(501, 0, 2, object{"data": object{"clearUnreads": seen[2:]}})
		conn.Send(612, 0, 2, object{"data": object{"clearUnreads": seen}}) // about reactions
		conn.Send(601, 0, 2, object{"data": object{"clearUnreads": seen}})
	})
	an := model.LastSeen{Type: model.ThreadUser, ThreadID: "9991", MsgID: "9995", CliMsgID: "9996"}
	compareEvents(t, got,
		&model.ReadElsewhere{Chats: []model.LastSeen{an, {Type: model.ThreadGroup, ThreadID: "9992", MsgID: "9997"}}},
		&model.ReadElsewhere{Chats: []model.LastSeen{an}},
	)
}

func TestListenOldReactionPages(t *testing.T) {
	got := eventsOf(t, func(conn *fakezalo.Conn) {
		conn.Send(610, 1, 2, object{"data": object{"reacts": []any{}, "more": 1, "lastActionId": "9995"}})
		conn.Send(611, 1, 2, object{"data": object{"reactGroups": []any{}, "more": 0, "lastActionId": 9996}})
	})
	compareEvents(t, got,
		&model.OldReactions{More: true, LastActionID: "9995"},
		&model.OldReactions{IsGroup: true, LastActionID: "9996"},
	)
}
