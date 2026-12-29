package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestChangeFriendAlias(t *testing.T) {
	compareCall(t, "changeFriendAlias", func(ctx context.Context, c *Client, a arguments) error {
		return c.ChangeFriendAlias(ctx, arg[string](a, 0), arg[model.ID](a, 1))
	})
}
