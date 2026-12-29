package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestDeleteCatalog(t *testing.T) {
	compareCall(t, "deleteCatalog", func(ctx context.Context, c *Client, a arguments) error {
		return c.DeleteCatalog(ctx, arg[model.ID](a, 0))
	})
}
