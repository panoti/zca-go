package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestSendVoice(t *testing.T) {
	compareCall(t, "sendVoice", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.SendVoice(ctx, arg[SendVoiceOptions](a, 0), arg[model.ID](a, 1), arg[model.ThreadType](a, 2))
		return err
	})
}
