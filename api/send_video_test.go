package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestSendVideo(t *testing.T) {
	compareCall(t, "sendVideo", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.SendVideo(ctx, arg[SendVideoOptions](a, 0), arg[model.ID](a, 1), arg[model.ThreadType](a, 2))
		return err
	})
}
