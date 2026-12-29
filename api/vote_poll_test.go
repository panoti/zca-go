package api

import (
	"context"
	"testing"
)

func TestVotePoll(t *testing.T) {
	compareCall(t, "votePoll", func(ctx context.Context, c *Client, a arguments) error {
		var options []int
		if a.list[1][0] == '[' {
			options = arg[[]int](a, 1)
		} else {
			options = []int{arg[int](a, 1)}
		}
		_, err := c.VotePoll(ctx, arg[int](a, 0), options...)
		return err
	})
}
