package api

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestReviewPendingMemberRequest(t *testing.T) {
	compareCall(t, "reviewPendingMemberRequest", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct {
			Members   json.RawMessage
			IsApprove bool
		}](a, 0)
		_, err := c.ReviewPendingMemberRequest(ctx, arguments{t, []json.RawMessage{p.Members}}.ids(0), p.IsApprove, arg[model.ID](a, 1))
		return err
	})
}
