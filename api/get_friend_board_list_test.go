package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestGetFriendBoardList(t *testing.T) {
	compareCall(t, "getFriendBoardList", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetFriendBoardList(ctx, arg[model.ID](a, 0))
		return err
	})
}
