package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestRemoveUnreadMark(t *testing.T) {
	compareCall(t, "removeUnreadMark", func(ctx context.Context, c *Client, a arguments) error {
		id, err := c.RemoveUnreadMark(ctx, arg[model.ID](a, 0), arg[model.ThreadType](a, 1))
		if id != "7" {
			t.Error("wrong id", id)
		}
		return err
	})
}
