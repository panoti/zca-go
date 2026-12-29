package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestCreatePoll(t *testing.T) {
	compareCall(t, "createPoll", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.CreatePoll(ctx, arg[CreatePollOptions](a, 0), arg[model.ID](a, 1))
		return err
	})
}
