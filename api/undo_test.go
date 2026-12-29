package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestUndo(t *testing.T) {
	compareCall(t, "undo", func(ctx context.Context, c *Client, a arguments) error {
		return c.Undo(ctx, arg[model.MessageRef](a, 0), arg[model.ID](a, 1), arg[model.ThreadType](a, 2))
	})
}
