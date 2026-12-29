package api

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/panoti/zca-go/errs"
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
