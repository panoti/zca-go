package api

import (
	"context"
	"testing"
)

func TestRegisterCatalog(t *testing.T) {
	compareCall(t, "registerCatalog", func(ctx context.Context, c *Client, a arguments) error {
		return c.RegisterCatalog(ctx, arg[bool](a, 0))
	})
}
