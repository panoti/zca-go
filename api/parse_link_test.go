package api

import (
	"context"
	"testing"
)

func TestParseLink(t *testing.T) {
	compareCall(t, "parseLink", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.ParseLink(ctx, arg[string](a, 0))
		return err
	})
}
