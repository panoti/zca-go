package api

import (
	"context"
	"testing"
)

func TestUpdateSettings(t *testing.T) {
	compareCall(t, "updateSettings", func(ctx context.Context, c *Client, a arguments) error {
		return c.UpdateSettings(ctx, arg[UpdateSettingsType](a, 0), arg[int](a, 1))
	})
}
