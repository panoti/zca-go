package api

import (
	"context"
	"testing"
)

func TestGetCatalogList(t *testing.T) {
	compareCall(t, "getCatalogList", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetCatalogList(ctx, arg[CatalogListOptions](a, 0))
		return err
	})
}
