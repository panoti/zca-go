package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestUpdateGroupSettings(t *testing.T) {
	compareCall(t, "updateGroupSettings", func(ctx context.Context, c *Client, a arguments) error {
		return c.UpdateGroupSettings(ctx, arg[UpdateGroupSettingsOptions](a, 0), arg[model.ID](a, 1))
	})
}
