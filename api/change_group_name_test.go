package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestChangeGroupName(t *testing.T) {
	compareCall(t, "changeGroupName", func(ctx context.Context, c *Client, a arguments) error {
		return c.ChangeGroupName(ctx, arg[string](a, 0), arg[model.ID](a, 1))
	})
}
