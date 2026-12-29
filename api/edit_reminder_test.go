package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestEditReminder(t *testing.T) {
	compareCall(t, "editReminder", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct {
			TopicID model.ID
			ReminderOptions
		}](a, 0)
		_, err := c.EditReminder(ctx, p.TopicID, p.ReminderOptions, arg[model.ID](a, 1), arg[model.ThreadType](a, 2))
		return err
	})
}
