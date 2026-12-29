package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestDisableGroupLink(t *testing.T) {
	compareCall(t, "disableGroupLink", func(ctx context.Context, c *Client, a arguments) error {
		return c.DisableGroupLink(ctx, arg[model.ID](a, 0))
	})
}
