package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestDisperseGroup(t *testing.T) {
	compareCall(t, "disperseGroup", func(ctx context.Context, c *Client, a arguments) error {
		return c.DisperseGroup(ctx, arg[model.ID](a, 0))
	})
}
