package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestRemoveReminder(t *testing.T) {
	compareCall(t, "removeReminder", func(ctx context.Context, c *Client, a arguments) error {
		return c.RemoveReminder(ctx, arg[model.ID](a, 0), arg[model.ID](a, 1), arg[model.ThreadType](a, 2))
	})
}
