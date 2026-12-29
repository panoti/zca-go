package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestSendBankCard(t *testing.T) {
	compareCall(t, "sendBankCard", func(ctx context.Context, c *Client, a arguments) error {
		return c.SendBankCard(ctx, arg[testBankAccount](a, 0).options(), arg[model.ID](a, 1), arg[model.ThreadType](a, 2))
	})
}
