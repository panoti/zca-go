package api

import (
	"context"
	"testing"
)

func TestUpdateProductCatalog(t *testing.T) {
	compareCall(t, "updateProductCatalog", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[testProduct](a, 0)
		_, err := c.UpdateProductCatalog(ctx, p.ProductID, p.options(), p.CreateTime, p.CatalogID)
		return err
	})
}
