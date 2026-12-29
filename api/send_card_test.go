package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestSendCard(t *testing.T) {
	compareCall(t, "sendCard", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.SendCard(ctx, arg[SendCardOptions](a, 0), arg[model.ID](a, 1), arg[model.ThreadType](a, 2))
		return err
	})
}
