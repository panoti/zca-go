package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestUpgradeGroupToCommunity(t *testing.T) {
	compareCall(t, "upgradeGroupToCommunity", func(ctx context.Context, c *Client, a arguments) error {
		return c.UpgradeGroupToCommunity(ctx, arg[model.ID](a, 0))
	})
}
