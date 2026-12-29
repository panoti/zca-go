package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestRemoveGroupDeputy(t *testing.T) {
	compareCall(t, "removeGroupDeputy", func(ctx context.Context, c *Client, a arguments) error {
		return c.RemoveGroupDeputy(ctx, a.ids(0), arg[model.ID](a, 1))
	})
}
