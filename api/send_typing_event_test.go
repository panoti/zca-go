package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestSendTypingEvent(t *testing.T) {
	compareCall(t, "sendTypingEvent", func(ctx context.Context, c *Client, a arguments) error {
		return c.SendTypingEvent(ctx, arg[model.ID](a, 0), arg[model.ThreadType](a, 1), arg[model.DestType](a, 2))
	})
}
