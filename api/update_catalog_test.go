package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestUpdateCatalog(t *testing.T) {
	compareCall(t, "updateCatalog", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct {
			CatalogID   model.ID
			CatalogName string
		}](a, 0)
		_, err := c.UpdateCatalog(ctx, p.CatalogID, p.CatalogName)
		return err
	})
}
