package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestForwardMessage(t *testing.T) {
	compareCall(t, "forwardMessage", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.ForwardMessage(ctx, arg[ForwardMessageOptions](a, 0), a.ids(1), arg[model.ThreadType](a, 2))
		return err
	})
}
