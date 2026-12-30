package api

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/panoti/zca-go/errs"
	"github.com/panoti/zca-go/internal/wire"
	"github.com/panoti/zca-go/model"
)

func testFiles(t *testing.T, raw json.RawMessage) (sources []model.AttachmentSource) {
	var files []testFile
	if len(raw) > 0 && raw[0] == '{' {
		files = make([]testFile, 1)
		if err := json.Unmarshal(raw, &files[0]); err != nil {
			t.Fatal(err)
		}
	} else if len(raw) > 0 && json.Unmarshal(raw, &files) != nil {
		t.Fatal("not a list of files")
	}
	for _, file := range files {
		sources = append(sources, file.source())
	}
	return sources
}

func TestUploadAttachment(t *testing.T) {
	compareCall(t, "uploadAttachment", func(ctx context.Context, c *Client, a arguments) error {
		files, err := c.UploadAttachment(ctx, testFiles(t, a.list[0]), arg[model.ID](a, 1), arg[model.ThreadType](a, 2))
		for _, file := range files {
			if file.FileType != FileImage && (file.FileURL != "https://files.zalo.test/9996" || len(file.Checksum) != 32) {
				t.Error("wrong file", file)
			}
		}
		return err
	})
}

func TestUploadNeedsListening(t *testing.T) {
	client, sent := newRecordedClient(t)
	_, err := client.UploadAttachment(t.Context(), []model.AttachmentSource{{Name: "a.pdf", Data: []byte("a")}}, "9991", model.ThreadUser)
	if !errors.Is(err, errs.ErrNotListening) || len(sent.requests) != 0 {
		t.Error(err, sent.requests)
	}
}

func TestUploadInParts(t *testing.T) {
	client, sent := newRecordedClient(t)
	client.live = &liveConnection{}
	sent.answerWith(json.RawMessage(`{"fileId":"-1"}`), false)
	source := []model.AttachmentSource{{Name: "a.pdf", Data: []byte("123456789")}}
	if _, err := client.UploadAttachment(t.Context(), source, "9991", model.ThreadUser); err == nil {
		t.Error("a file without an id was accepted")
	}
	if len(sent.requests) != 3 || sent.requests[2].File.MD5 != fmt.Sprintf("%x", md5.Sum([]byte("9"))) {
		t.Error("wrong parts", sent.requests)
	}
}

func TestUploadPictureAgain(t *testing.T) {
	picture := []model.AttachmentSource{{Name: "a.jpg", Data: []byte("123456"), Width: 1, Height: 1}} // two parts
	answers := func(texts ...string) (*Client, *recorder) {
		client, sent := newRecordedClient(t)
		sent.answer = func(sentRequest) string {
			sealed, err := wire.Seal(testSecret, []byte(texts[len(sent.requests)-1]))
			if err != nil {
				t.Fatal(err)
			}
			return `{"error_code":0,"data":"` + sealed + `"}`
		}
		return client, sent
	}
	part := `{"error_code":0,"data":{"photoId":"-1"}}`
	client, sent := answers(part, `{"error_code":1,"error_message":"already there","data":{"photoId":"9995","normalUrl":"https://photo.zalo.test/a"}}`)
	got, err := client.UploadAttachment(t.Context(), picture, "9991", model.ThreadUser)
	if err != nil || len(sent.requests) != 2 || got[0].PhotoID != "9995" || got[0].NormalURL != "https://photo.zalo.test/a" {
		t.Errorf("got %+v, %v", got, err)
	}
	client, _ = answers(part, `{"error_code":1,"data":null}`)
	if _, err := client.UploadAttachment(t.Context(), picture, "9991", model.ThreadUser); err == nil {
		t.Error("a picture without an id was accepted")
	}
	client, _ = answers(part, `{"error_code":115,"error_message":"no","data":null}`)
	_, err = client.UploadAttachment(t.Context(), picture, "9991", model.ThreadUser)
	var refused *errs.APIError
	if !errors.As(err, &refused) || refused.Code != 115 || !strings.Contains(err.Error(), "part 2 of 2") {
		t.Error("got", err)
	}
}
