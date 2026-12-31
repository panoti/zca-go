package api

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/panoti/zca-go/internal/fakezalo"
	"github.com/panoti/zca-go/model"
)

const pinnedItems = `[
	{"id":9991,"type":2,"creatorId":"9998","params":"{\"client_msg_id\":\"9995\",\"global_msg_id\":\"9996\",\"senderUid\":\"9997\",\"senderName\":\"An\",\"title\":\"chào\",\"msg_type\":1,\"extra\":\"{\\\"a\\\":1}\"}"},
	{"id":"9992","type":"3","params":{"pollId":9994,"question":"Khi nào?"}},
	{"id":"9993","type":0,"params":""}]`

func TestGetPinnedMessages(t *testing.T) {
	for _, each := range []struct {
		kind         model.ThreadType
		answer, path string
		params       string
		limit        model.Int
	}{
		{model.ThreadGroup, `{"items":` + pinnedItems + `,"boardVersion":7,"pinLimit":10}`, "https://group-board.zalo.test/api/board/pin/list",
			`{"groupId":"999","boardVersion":0,"imei":"made-up-imei"}`, 10},
		{model.ThreadUser, `{"data":` + pinnedItems + `,"version":"7"}`, "https://friend-board.zalo.test/api/friendboard/list",
			`{"conversationId":"999","version":0}`, 0},
	} {
		client, sent := newRecordedClient(t)
		sent.answerWith(json.RawMessage(each.answer), false)
		got, err := client.GetPinnedMessages(t.Context(), "999", each.kind)
		if err != nil || got.Version != 7 || got.Limit != each.limit || len(got.Items) != 3 {
			t.Fatalf("got %+v, %v", got, err)
		}
		message, ok := got.Items[0].Pinned()
		want := model.PinnedContent{ClientMsgID: "9995", GlobalMsgID: "9996", SenderUID: "9997", SenderName: "An", Title: "chào", MsgType: 1,
			Extra: model.JSONText(`{"a":1}`)}
		if !ok || !reflect.DeepEqual(message, want) {
			t.Errorf("message %+v", message)
		}
		if poll, ok := got.Items[1].Pinned(); !ok || poll.PollID != "9994" || poll.Question != "Khi nào?" {
			t.Errorf("poll %+v", poll)
		}
		if _, ok := got.Items[2].Pinned(); ok {
			t.Error("read nothing as something")
		}
		if ref := got.Items[1].Ref(); ref != (model.PinnedTopicRef{TopicID: "9992", TopicType: 3}) {
			t.Error("ref", ref)
		}
		checkRequest(t, sent, "GET", each.path, each.params)
	}
}

func TestNothingEverPinned(t *testing.T) {
	for _, kind := range []model.ThreadType{model.ThreadGroup, model.ThreadUser} {
		client, sent := newRecordedClient(t)
		sent.answer = func(sentRequest) string { return `{"error_code":265,"error_message":"Your data is up to date"}` }
		if got, err := client.GetPinnedMessages(t.Context(), "999", kind); err != nil || len(got.Items) != 0 || got.Version != 0 {
			t.Errorf("up to date: %+v, %v", got, err)
		}
		client, sent = newRecordedClient(t)
		sent.answer = func(sentRequest) string { return `{"error_code":164,"error_message":"no"}` }
		if _, err := client.GetPinnedMessages(t.Context(), "999", kind); err == nil {
			t.Error("a refusal counts as no pins")
		}
	}
}

func checkRequest(t *testing.T, sent *recorder, method, address, params string) {
	t.Helper()
	if len(sent.requests) != 1 {
		t.Fatalf("%d requests", len(sent.requests))
	}
	request := openParams(t, sent.requests[0])
	if request.Method != method || request.URL != address {
		t.Error("asked", request.Method, request.URL)
	}
	var got, want any
	if json.Unmarshal(request.Params, &got) != nil || json.Unmarshal([]byte(params), &want) != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("params %s\nwant   %s", request.Params, params)
	}
}

func TestPinMessage(t *testing.T) {
	message := model.PinnedContent{ClientMsgID: "9995", GlobalMsgID: "9996", SenderUID: "9997", SenderName: "An", Title: "chào",
		MsgType: model.MessageRef{MsgType: "share.file"}.PinType(), Extra: model.JSONText(`{"a":1}`)}
	const content = `"{\"client_msg_id\":\"9995\",\"global_msg_id\":\"9996\",\"senderUid\":\"9997\",\"senderName\":\"An\",\"msg_type\":46,\"title\":\"chào\",\"extra\":\"{\\\"a\\\":1}\"}"`
	const topic = `"type":2,"color":-16777216,"emoji":"📌","startTime":-1,"duration":-1,"pinAct":1,"src":-1,"params":` + content

	client, sent := newRecordedClient(t)
	if err := client.PinMessage(t.Context(), message, 7, "999", model.ThreadGroup); err != nil {
		t.Fatal(err)
	}
	checkRequest(t, sent, "POST", "https://group-board.zalo.test/api/board/topic/createv2",
		`{"grid":"999","repeat":0,"imei":"made-up-imei",`+topic+`}`)

	client, sent = newRecordedClient(t)
	if err := client.PinMessage(t.Context(), message, 7, "999", model.ThreadUser); err != nil {
		t.Fatal(err)
	}
	checkRequest(t, sent, "GET", "https://friend-board.zalo.test/api/friendboard/create",
		`{"conversationId":"999","version":7,"lang":"vi","topic":{`+topic+`}}`)
}

func TestUnpinMessage(t *testing.T) {
	item := model.PinnedTopicRef{TopicID: "9991", TopicType: 2}
	client, sent := newRecordedClient(t)
	if err := client.UnpinMessage(t.Context(), item, 7, "999", model.ThreadGroup); err != nil {
		t.Fatal(err)
	}
	checkRequest(t, sent, "GET", "https://group-board.zalo.test/api/board/unpinv2",
		`{"grid":"999","imei":"made-up-imei","boardVersion":7,"topic":{"topicId":"9991","topicType":2}}`)

	client, sent = newRecordedClient(t)
	if err := client.UnpinMessage(t.Context(), item, 7, "999", model.ThreadUser); err != nil {
		t.Fatal(err)
	}
	checkRequest(t, sent, "GET", "https://friend-board.zalo.test/api/friendboard/multi_unpin",
		`{"conversationId":"999","version":7,"lang":"vi","topics":[{"topicId":"9991","topicType":2}]}`)
}

func TestListenPins(t *testing.T) {
	got := eventsOf(t, func(conn *fakezalo.Conn) {
		chats := func(act string, data any) object {
			return object{"act_type": "pinned_convers", "act": act, "data": data}
		}
		friend := func(act string, data any) object { return object{"act_type": "fr", "act": act, "data": data} }
		conn.Send(601, 0, 2, controls(
			chats("update", object{"action": 1, "pinIds": []any{"u9991", "g9992"}, "ts": 1}),
			chats("update", `{"action":2,"pinIds":["g9992"]}`),
			chats("update", object{"action": 1, "pinIds": []any{}}),
			chats("other", object{"action": 1, "pinIds": []any{"u9991"}}),
			friend("pin_reorder", object{"conversationId": "9991", "actorId": "9998"}),
			friend("pin_force_sync", object{"conversationIds": []any{"9991"}}),
		))
	})
	if len(got) != 4 {
		t.Fatalf("%d events", len(got))
	}
	compareEvents(t, got[:2],
		&model.PinnedChatsChanged{Pinned: true, Users: []model.ID{"9991"}, Groups: []model.ID{"9992"}},
		&model.PinnedChatsChanged{Groups: []model.ID{"9992"}},
	)
	if e, ok := got[2].(*model.FriendEvent); !ok || e.Type != model.FriendPinReorder || e.ThreadID != "9991" || e.IsSelf {
		t.Errorf("got %+v", got[2])
	}
	if e, ok := got[3].(*model.FriendEvent); !ok || e.Type != model.FriendPinForceSync || !reflect.DeepEqual(e.Data.ConversationIDs, []model.ID{"9991"}) {
		t.Errorf("got %+v", got[3])
	}
}
