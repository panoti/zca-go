package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestGetGroupInviteBoxInfo(t *testing.T) {
	compareCall(t, "getGroupInviteBoxInfo", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct {
			GroupID model.ID
			GroupInviteBoxInfoOptions
		}](a, 0)
		result, err := c.GetGroupInviteBoxInfo(ctx, p.GroupID, p.GroupInviteBoxInfoOptions)
		if topic := result.GroupInfo.Topic; topic == nil || string(topic.Params) != `{"extra":{"a":1},"title":"made up"}` {
			t.Error("the topic is not unpacked:", topic)
		}
		return err
	})
}
