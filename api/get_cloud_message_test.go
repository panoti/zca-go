package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestGetCloudMessage(t *testing.T) {
	compareCall(t, "getCloudMessage", func(ctx context.Context, c *Client, args arguments) error {
		var given struct {
			IsOld       model.Int
			LocalMsgIDs []model.ID
			IsOA        bool
		}
		var o GetCloudMessageOptions
		args.read(1, &o.LastMsgID)
		args.read(2, &given)
		o.IsOld, o.LocalMsgIDs, o.IsOA = given.IsOld == 1, given.LocalMsgIDs, given.IsOA
		_, err := c.GetCloudMessage(ctx, args.ids(0)[0], o)
		return err
	})
}
