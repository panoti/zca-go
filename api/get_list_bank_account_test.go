package api

import (
	"context"
	"testing"
)

func TestGetListBankAccount(t *testing.T) {
	compareCall(t, "getListBankAccount", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetListBankAccount(ctx, arg[int](a, 0), arg[int](a, 1))
		return err
	})
}
