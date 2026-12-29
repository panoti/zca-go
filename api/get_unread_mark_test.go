package api

import (
	"context"
	"testing"
)

func TestGetUnreadMark(t *testing.T) {
	compareCall(t, "getUnreadMark", func(ctx context.Context, c *Client, a arguments) error {
		marks, err := c.GetUnreadMark(ctx)
		if len(marks.ConvsUser) != 1 || marks.ConvsUser[0].ID != "9991" {
			t.Error("the marks are not unpacked:", marks)
		}
		return err
	})
}
