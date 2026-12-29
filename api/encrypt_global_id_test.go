package api

import (
	"context"
	"testing"
)

func TestEncryptGlobalID(t *testing.T) {
	compareCall(t, "encryptGlobalID", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.EncryptGlobalID(ctx, a.ids(0))
		return err
	})
}
