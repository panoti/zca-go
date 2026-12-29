package api

import (
	"context"
	"testing"
)

func TestFetchAccountInfo(t *testing.T) {
	compareCall(t, "fetchAccountInfo", func(ctx context.Context, c *Client, _ arguments) error {
		_, err := c.FetchAccountInfo(ctx)
		return err
	})
}
