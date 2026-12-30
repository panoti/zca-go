package api

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/panoti/zca-go/internal/fakezalo"
	"github.com/panoti/zca-go/model"
)

func TestGetInstalledStickers(t *testing.T) {
	client, sent := newRecordedClient(t)
	sent.answerWith(json.RawMessage(`{"sticker_cates":[99902,"99901"],"version":7,"expired_time":3600}`), false)
	got, err := client.GetInstalledStickers(t.Context())
	want := InstalledStickers{CategoryIDs: []model.Int{99902, 99901}, Version: 7, ExpiredTime: 3600}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v", got, err)
	}
	request := openParams(t, sent.requests[0])
	if request.Method != "GET" || request.URL != "https://sticker.zalo.test/api/message/sticker/personalized/list" ||
		string(request.Params) != `{"imei":"made-up-imei"}` {
		t.Error("wrong request", request)
	}
}

func TestGetStickerStore(t *testing.T) {
	client, sent := newRecordedClient(t)
	client.s.Jar.SetCookies(mustParse("https://chat.zalo.me/"), goodCookies())
	where := func(address string) {
		sent.answerWith(json.RawMessage(`{"dataUrl":"`+address+`","exCateIds":[99902]}`), false)
	}
	where("https://files.zalo.me/store")
	first := sent.answer
	list := `[{"id":99901,"name":"Một"},{"id":99902,"name":"Thử"},{"id":99903,"name":"Ba"}]`
	sent.answer = func(r sentRequest) string {
		if r.URL == "https://files.zalo.me/store" {
			return list
		}
		return first(r)
	}
	sets, err := client.GetStickerStore(t.Context())
	if err != nil || len(sets) != 2 || sets[0].Name != "Một" || sets[1].ID != 99903 {
		t.Errorf("got %v, %v", sets, err)
	}
	if headers := sent.requests[1].Headers; headers["cookie"] != "" || headers["referer"] != "" {
		t.Error("the file was asked for with", headers)
	}
	list = "<html>"
	if _, err := client.GetStickerStore(t.Context()); err == nil {
		t.Error("a page was taken for a list")
	}
	where("http://files.zalo.me/store")
	if _, err := client.GetStickerStore(t.Context()); err == nil || !strings.Contains(err.Error(), "address") {
		t.Error("an address without https was used:", err)
	}
}

func TestListenStickers(t *testing.T) {
	zalo := fakezalo.New(t)
	events, _ := listen(t.Context(), login(t, zalo))
	conn := zalo.Accept()
	control := func(act string, data any) map[string]any {
		return map[string]any{"content": map[string]any{"act_type": "sticker", "act": act, "data": data}}
	}
	conn.Send(601, 0, 2, map[string]any{"data": map[string]any{"controls": []any{
		control("sync", map[string]any{"version": 8, "stickerCates": []any{99901, "99903"}}),
		control("sync", `{"version":9,"stickerCates":null}`),
		control("sync", map[string]any{"stickerCates": []any{99901}}), // Zalo Web leaves this out too
		control("other", map[string]any{"version": 10}),
	}}})
	conn.Send(501, 0, 2, text("999000000000000101", "end"))
	var got []*model.StickersChanged
	for e := range events {
		if changed, ok := e.(*model.StickersChanged); ok {
			got = append(got, changed)
		}
		if _, ok := e.(*model.Message); ok {
			break
		}
	}
	want := []*model.StickersChanged{{Version: 8, CategoryIDs: []model.Int{99901, 99903}}, {Version: 9}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}
