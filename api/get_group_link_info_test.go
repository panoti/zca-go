package api

import (
	"context"
	"testing"
)

func TestGetGroupLinkInfo(t *testing.T) {
	compareCall(t, "getGroupLinkInfo", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct {
			Link       string
			MemberPage int
		}](a, 0)
		_, err := c.GetGroupLinkInfo(ctx, p.Link, p.MemberPage)
		return err
	})
}
