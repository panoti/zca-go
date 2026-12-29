package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestSendSticker(t *testing.T) {
	compareCall(t, "sendSticker", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct{ ID, CateID, Type int }](a, 0)
		_, err := c.SendSticker(ctx, p.ID, p.CateID, p.Type, arg[model.ID](a, 1), arg[model.ThreadType](a, 2))
		return err
	})
}
