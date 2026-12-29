package api

import (
	"context"
	"testing"
)

func TestDecryptGlobalID(t *testing.T) {
	compareCall(t, "decryptGlobalID", func(ctx context.Context, c *Client, args arguments) error {
		var one string
		var ids []string
		if len(args.list) > 0 && len(args.list[0]) > 0 && args.list[0][0] == '[' {
			args.read(0, &ids)
		} else if args.read(0, &one); one != "" {
			ids = []string{one}
		}
		_, err := c.DecryptGlobalID(ctx, ids)
		return err
	})
}
