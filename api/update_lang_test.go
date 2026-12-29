package api

import (
	"context"
	"testing"
)

func TestUpdateLang(t *testing.T) {
	compareCall(t, "updateLang", func(ctx context.Context, c *Client, a arguments) error {
		return c.UpdateLang(ctx, arg[string](a, 0))
	})
}
