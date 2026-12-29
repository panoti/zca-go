package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestSendSeenEvent(t *testing.T) {
	compareCall(t, "sendSeenEvent", func(ctx context.Context, c *Client, a arguments) error {
		return c.SendSeenEvent(ctx, a.refs(0), arg[model.ThreadType](a, 1))
	})
}
