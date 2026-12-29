package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestGetReminder(t *testing.T) {
	compareCall(t, "getReminder", func(ctx context.Context, c *Client, a arguments) error {
		result, err := c.GetReminder(ctx, arg[model.ID](a, 0))
		if result.ID != "9995" || result.Params.Title != "made up" {
			t.Error("the reminder is wrong:", result)
		}
		return err
	})
}
