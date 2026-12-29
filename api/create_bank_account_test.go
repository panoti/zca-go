package api

import (
	"context"
	"testing"
)

func TestCreateBankAccount(t *testing.T) {
	compareCall(t, "createBankAccount", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.CreateBankAccount(ctx, arg[testBankAccount](a, 0).options())
		return err
	})
}
