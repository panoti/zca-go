package api

import (
	"context"
	"testing"
)

func TestCreateCatalog(t *testing.T) {
	compareCall(t, "createCatalog", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.CreateCatalog(ctx, arg[string](a, 0))
		return err
	})
}
