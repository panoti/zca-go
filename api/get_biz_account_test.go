package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestGetBizAccount(t *testing.T) {
	compareCall(t, "getBizAccount", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetBizAccount(ctx, arg[model.ID](a, 0))
		return err
	})
}
