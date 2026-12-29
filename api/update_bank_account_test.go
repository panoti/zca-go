package api

import (
	"context"
	"testing"
)

func TestUpdateBankAccount(t *testing.T) {
	compareCall(t, "updateBankAccount", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[testBankAccount](a, 0)
		_, err := c.UpdateBankAccount(ctx, p.AccountID, p.options())
		return err
	})
}
