package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestGetGroupLinkDetail(t *testing.T) {
	compareCall(t, "getGroupLinkDetail", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetGroupLinkDetail(ctx, arg[model.ID](a, 0))
		return err
	})
}
