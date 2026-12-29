package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestDeleteChat(t *testing.T) {
	compareCall(t, "deleteChat", func(ctx context.Context, c *Client, a arguments) error {
		last := arg[struct{ OwnerID, CliMsgID, GlobalMsgID model.ID }](a, 0)
		return c.DeleteChat(ctx, model.MessageRef{UIDFrom: last.OwnerID, CliMsgID: last.CliMsgID, MsgID: last.GlobalMsgID}, arg[model.ID](a, 1), arg[model.ThreadType](a, 2))
	})
}
