package api

import (
	"context"
	"testing"
)

func TestGetListBank(t *testing.T) {
	compareCall(t, "getListBank", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetListBank(ctx)
		return err
	})
}
