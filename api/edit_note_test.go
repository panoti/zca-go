package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestEditNote(t *testing.T) {
	compareCall(t, "editNote", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct {
			Title   string
			TopicID model.ID
			PinAct  bool
		}](a, 0)
		result, err := c.EditNote(ctx, p.TopicID, p.Title, p.PinAct, arg[model.ID](a, 1))
		if string(result.Params) != `{"title":"made up"}` {
			t.Errorf("the note is not unpacked: %s", result.Params)
		}
		return err
	})
}
