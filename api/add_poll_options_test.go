package api

import (
	"context"
	"testing"
)

func TestAddPollOptions(t *testing.T) {
	compareCall(t, "addPollOptions", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct {
			PollID         int
			Options        []NewPollOption
			VotedOptionIDs []int
		}](a, 0)
		_, err := c.AddPollOptions(ctx, p.PollID, p.Options, p.VotedOptionIDs)
		return err
	})
}
