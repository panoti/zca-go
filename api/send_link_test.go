package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestSendLink(t *testing.T) {
	compareCall(t, "sendLink", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.SendLink(ctx, arg[SendLinkOptions](a, 0), arg[model.ID](a, 1), arg[model.ThreadType](a, 2))
		return err
	})
}
