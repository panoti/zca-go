package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestUpdateAutoDeleteChat(t *testing.T) {
	compareCall(t, "updateAutoDeleteChat", func(ctx context.Context, c *Client, a arguments) error {
		return c.UpdateAutoDeleteChat(ctx, arg[ChatTTL](a, 0), arg[model.ID](a, 1), arg[model.ThreadType](a, 2))
	})
}
