package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestGetProductCatalogList(t *testing.T) {
	compareCall(t, "getProductCatalogList", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct {
			CatalogID      model.ID
			VersionCatalog int
			CatalogListOptions
		}](a, 0)
		_, err := c.GetProductCatalogList(ctx, p.CatalogID, p.CatalogListOptions, p.VersionCatalog)
		return err
	})
}
