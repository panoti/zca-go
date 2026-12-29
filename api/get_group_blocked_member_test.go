package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestGetGroupBlockedMember(t *testing.T) {
	compareCall(t, "getGroupBlockedMember", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct{ Page, Count int }](a, 0)
		_, err := c.GetGroupBlockedMember(ctx, arg[model.ID](a, 1), p.Page, p.Count)
		return err
	})
}
