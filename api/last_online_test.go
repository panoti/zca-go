package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestLastOnline(t *testing.T) {
	compareCall(t, "lastOnline", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.LastOnline(ctx, arg[model.ID](a, 0))
		return err
	})
}
