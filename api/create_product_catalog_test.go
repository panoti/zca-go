package api

import (
	"context"
	"testing"
)

func TestCreateProductCatalog(t *testing.T) {
	compareCall(t, "createProductCatalog", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[testProduct](a, 0)
		_, err := c.CreateProductCatalog(ctx, p.options(), p.CatalogID)
		return err
	})
}
