package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestSetHiddenConversations(t *testing.T) {
	compareCall(t, "setHiddenConversations", func(ctx context.Context, c *Client, a arguments) error {
		return c.SetHiddenConversations(ctx, arg[bool](a, 0), a.ids(1), arg[model.ThreadType](a, 2))
	})
}
