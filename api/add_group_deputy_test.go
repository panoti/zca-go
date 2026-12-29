package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestAddGroupDeputy(t *testing.T) {
	compareCall(t, "addGroupDeputy", func(ctx context.Context, c *Client, a arguments) error {
		return c.AddGroupDeputy(ctx, a.ids(0), arg[model.ID](a, 1))
	})
}
