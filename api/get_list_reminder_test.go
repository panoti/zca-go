package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestGetListReminder(t *testing.T) {
	compareCall(t, "getListReminder", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct{ Page, Count int }](a, 0)
		list, err := c.GetListReminder(ctx, arg[model.ID](a, 1), arg[model.ThreadType](a, 2), p.Page, p.Count)
		if len(list) != 1 || list[0].ReminderID != "9995" {
			t.Error("the list is not unpacked:", list)
		}
		return err
	})
}
