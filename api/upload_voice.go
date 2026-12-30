package api

import (
	"context"
	"errors"
	"fmt"

	"github.com/panoti/zca-go/model"
)

// UploadVoice uploads a recording for SendVoice. It has to be bare AAC (ADTS), as the Zalo apps record it. It needs Listen,
// like UploadAttachment.
//
// Not in zca-js, which uploads a recording like any file. Zalo accepts such a voice message, but its apps can't play it.
func (c *Client) UploadVoice(ctx context.Context, source model.AttachmentSource, threadID model.ID, threadType model.ThreadType) (UploadedAttachment, error) {
	if threadID == "" {
		return UploadedAttachment{}, errors.New("zalo: no chat id given")
	}
	if err := c.checkFile(source); err != nil {
		return UploadedAttachment{}, err
	}
	if len(source.Data) < 2 || source.Data[0] != 0xff || source.Data[1]&0xf6 != 0xf0 {
		return UploadedAttachment{}, fmt.Errorf("zalo: %q is not bare AAC", source.Name)
	}
	if err := c.needListening(); err != nil {
		return UploadedAttachment{}, err
	}
	file := UploadedAttachment{FileType: FileVoice, FileName: source.Name, TotalSize: len(source.Data)}
	err := c.upload(ctx, source, &file, threadID, threadType)
	if err == nil && file.FileURL == "" {
		err = errors.New("no address for the recording")
	}
	if err != nil {
		return UploadedAttachment{}, fmt.Errorf("zalo: uploading %q: %w", source.Name, err)
	}
	return file, nil
}
