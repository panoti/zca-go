package api

import (
	"context"
	"testing"
)

func TestDeleteBankAccount(t *testing.T) {
	compareCall(t, "deleteBankAccount", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct {
			AccountID int
			IsDefault bool
		}](a, 0)
		_, err := c.DeleteBankAccount(ctx, p.AccountID, p.IsDefault)
		return err
	})
}
