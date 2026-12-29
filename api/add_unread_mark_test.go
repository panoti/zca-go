package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestAddUnreadMark(t *testing.T) {
	compareCall(t, "addUnreadMark", func(ctx context.Context, c *Client, a arguments) error {
		id, err := c.AddUnreadMark(ctx, arg[model.ID](a, 0), arg[model.ThreadType](a, 1))
		if id != "7" {
			t.Error("wrong id", id)
		}
		return err
	})
}
