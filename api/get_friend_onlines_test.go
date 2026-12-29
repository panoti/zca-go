package api

import (
	"context"
	"testing"
)

func TestGetFriendOnlines(t *testing.T) {
	compareCall(t, "getFriendOnlines", func(ctx context.Context, c *Client, a arguments) error {
		result, err := c.GetFriendOnlines(ctx)
		if len(result.Onlines) != 2 || result.Onlines[0].Status != "busy" || result.Onlines[1].Status != "{}" {
			t.Error("the status is not unpacked:", result.Onlines)
		}
		return err
	})
}
