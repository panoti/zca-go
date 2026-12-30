package api

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/panoti/zca-go/internal/fakezalo"
	"github.com/panoti/zca-go/model"
)

func TestUploadVoice(t *testing.T) {
	recording := model.AttachmentSource{Name: "voice.aac", Data: []byte("\xff\xf1\x50\x40\x01\x02")} // two parts of up to 4 bytes
	for kind, want := range map[model.ThreadType][2]string{
		model.ThreadUser:  {"https://file.zalo.test/api/message/voice/upload 2", `"toid":"9991"`},
		model.ThreadGroup: {"https://file.zalo.test/api/group/voice/upload 11", `"grid":"9991"`},
	} {
		client, sent := newRecordedClient(t)
		client.live = &liveConnection{}
		sent.answerWith(json.RawMessage(`{"fileId":"9995","clientFileId":1,"finished":1}`), false)
		last := sent.answer
		sent.answerWith(json.RawMessage(`{"fileId":"-1"}`), false)
		first := sent.answer
		sent.answer = func(r sentRequest) string {
			if len(sent.requests) == 1 {
				return first(r)
			}
			return last(r)
		}
		client.uploads.arrived("9995", "https://voice.zalo.test/a.aac")
		file, err := client.UploadVoice(t.Context(), recording, "9991", kind)
		if err != nil || file.FileURL != "https://voice.zalo.test/a.aac" || file.FileType != FileVoice || file.TotalSize != 6 {
			t.Fatalf("got %+v, %v", file, err)
		}
		if len(sent.requests) != 2 {
			t.Fatalf("%d requests", len(sent.requests))
		}
		for i, request := range sent.requests {
			opened := openParams(t, request)
			if got := opened.URL + " " + opened.Query["type"]; got != want[0] || opened.Method != "POST" {
				t.Error("sent to", got)
			}
			params := string(opened.Params)
			for _, part := range []string{want[1], `"fileType":"aac"`, `"totalChunk":2`, `"totalSize":6`, `"fileName":"voice.aac"`, `"chunkId":` + string(rune('1'+i))} {
				if !strings.Contains(params, part) {
					t.Errorf("no %s in %s", part, params)
				}
			}
			if strings.Contains(params, "E2EE") || strings.Contains(params, "jxl") {
				t.Error("too much in", params)
			}
		}
	}
}

func TestUploadVoiceRefuses(t *testing.T) {
	client, sent := newRecordedClient(t)
	good := model.AttachmentSource{Name: "voice.aac", Data: []byte("\xff\xf9\x50\x60")}
	if _, err := client.UploadVoice(t.Context(), good, "9991", model.ThreadUser); err == nil {
		t.Error("uploaded without Listen")
	}
	client.live = &liveConnection{}
	for name, data := range map[string]string{"an MP4 file": "\x00\x00\x00\x1cftyp", "an MP3 file": "\xff\xfb\x90\x00", "nothing": ""} {
		if _, err := client.UploadVoice(t.Context(), model.AttachmentSource{Name: "voice.aac", Data: []byte(data)}, "9991", model.ThreadUser); err == nil {
			t.Error("took", name)
		}
	}
	if _, err := client.UploadVoice(t.Context(), good, "", model.ThreadUser); err == nil {
		t.Error("took no chat")
	}
	if len(sent.requests) != 0 {
		t.Errorf("%d requests were made", len(sent.requests))
	}
	sent.answerWith(json.RawMessage(`{"fileId":"9995"}`), false)
	client.uploads.arrived("9995", "")
	if _, err := client.UploadVoice(t.Context(), good, "9991", model.ThreadUser); err == nil {
		t.Error("took a recording without an address")
	}
}

func TestListenVoiceUploaded(t *testing.T) {
	zalo := fakezalo.New(t)
	events, _ := listen(t.Context(), login(t, zalo))
	conn := zalo.Accept()
	control := func(id string, data any) map[string]any {
		return map[string]any{"content": map[string]any{"act_type": "voice_aac_success", "fileId": id, "data": data}}
	}
	conn.Send(601, 0, 2, map[string]any{"data": map[string]any{"controls": []any{
		control("9991", map[string]any{"5": "https://voice.zalo.test/a.amr", "6": "https://voice.zalo.test/a.aac"}),
		control("9992", `{"6":"https://voice.zalo.test/b.aac"}`),
		control("9993", map[string]any{"5": "https://voice.zalo.test/c.amr"}),
	}}})
	conn.Send(501, 0, 2, text("999000000000000101", "end"))
	var got []string
	for e := range events {
		if file, ok := e.(*model.UploadAttachment); ok {
			got = append(got, string(file.FileID)+" "+strings.TrimPrefix(file.FileURL, "https://voice.zalo.test/"))
		}
		if _, ok := e.(*model.Message); ok {
			break
		}
	}
	if strings.Join(got, ", ") != "9991 a.aac, 9992 b.aac, 9993 c.amr" {
		t.Errorf("got %v", got)
	}
}
