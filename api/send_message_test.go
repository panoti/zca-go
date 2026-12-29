package api

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestSendMessage(t *testing.T) {
	compareCall(t, "sendMessage", func(ctx context.Context, c *Client, args arguments) error {
		var content model.MessageContent
		if args.list[0][0] == '"' {
			args.read(0, &content.Msg)
		} else {
			args.read(0, &content)
			var files struct{ Attachments json.RawMessage }
			args.read(0, &files)
			content.Attachments = testFiles(t, files.Attachments)
		}
		var threadType model.ThreadType
		args.read(2, &threadType)
		_, err := c.SendMessage(ctx, content, args.ids(1)[0], threadType)
		return err
	})
}
