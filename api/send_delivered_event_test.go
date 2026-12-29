package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestSendDeliveredEvent(t *testing.T) {
	compareCall(t, "sendDeliveredEvent", func(ctx context.Context, c *Client, a arguments) error {
		return c.SendDeliveredEvent(ctx, arg[bool](a, 0), a.refs(1), arg[model.ThreadType](a, 2))
	})
}
