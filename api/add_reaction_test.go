package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestAddReaction(t *testing.T) {
	compareCall(t, "addReaction", func(ctx context.Context, c *Client, a arguments) error {
		to := arg[struct {
			Data     model.MessageRef
			ThreadID model.ID
			Type     model.ThreadType
		}](a, 1)
		var ids []model.ID
		var err error
		if a.list[0][0] == '{' {
			ids, err = c.AddCustomReaction(ctx, arg[CustomReaction](a, 0), to.Data, to.ThreadID, to.Type)
		} else {
			ids, err = c.AddReaction(ctx, arg[model.ReactionIcon](a, 0), to.Data, to.ThreadID, to.Type)
		}
		if len(ids) != 1 || ids[0] != "9990003" {
			t.Error("wrong ids", ids)
		}
		return err
	})
}
