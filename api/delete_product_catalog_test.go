package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestDeleteProductCatalog(t *testing.T) {
	compareCall(t, "deleteProductCatalog", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct {
			ProductIDs []model.ID
			CatalogID  model.ID
		}](a, 0)
		_, err := c.DeleteProductCatalog(ctx, p.ProductIDs, p.CatalogID)
		return err
	})
}
