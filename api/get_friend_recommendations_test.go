package api

import (
	"context"
	"testing"
)

func TestGetFriendRecommendations(t *testing.T) {
	compareCall(t, "getFriendRecommendations", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetFriendRecommendations(ctx)
		return err
	})
}
