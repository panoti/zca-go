package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestGetReminderResponses(t *testing.T) {
	compareCall(t, "getReminderResponses", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetReminderResponses(ctx, arg[model.ID](a, 0))
		return err
	})
}
