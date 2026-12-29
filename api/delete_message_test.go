package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestDeleteMessage(t *testing.T) {
	compareCall(t, "deleteMessage", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct {
			Data     model.MessageRef
			ThreadID model.ID
			Type     model.ThreadType
		}](a, 0)
		return c.DeleteMessage(ctx, p.Data, arg[bool](a, 1), p.ThreadID, p.Type)
	})
}
