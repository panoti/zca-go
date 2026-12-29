package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestGetListBoard(t *testing.T) {
	compareCall(t, "getListBoard", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct{ Page, Count int }](a, 0)
		board, err := c.GetListBoard(ctx, arg[model.ID](a, 1), p.Page, p.Count)
		if len(board.Items) != 2 || board.Items[0].Poll.Question != "Made up?" || string(board.Items[1].Topic.Params) != `{"title":"made up"}` {
			t.Error("the board is wrong:", board)
		}
		return err
	})
}
