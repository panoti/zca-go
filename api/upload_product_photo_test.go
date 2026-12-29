package api

import (
	"context"
	"testing"
)

func TestUploadProductPhoto(t *testing.T) {
	compareCall(t, "uploadProductPhoto", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct{ File testFile }](a, 0)
		_, err := c.UploadProductPhoto(ctx, p.File.source())
		return err
	})
}
