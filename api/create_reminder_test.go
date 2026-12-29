package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestCreateReminder(t *testing.T) {
	compareCall(t, "createReminder", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.CreateReminder(ctx, arg[ReminderOptions](a, 0), arg[model.ID](a, 1), arg[model.ThreadType](a, 2))
		return err
	})
}
