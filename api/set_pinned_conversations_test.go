package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestSetPinnedConversations(t *testing.T) {
	compareCall(t, "setPinnedConversations", func(ctx context.Context, c *Client, a arguments) error {
		return c.SetPinnedConversations(ctx, arg[bool](a, 0), a.ids(1), arg[model.ThreadType](a, 2))
	})
}
