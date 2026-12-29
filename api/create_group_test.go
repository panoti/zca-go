package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestCreateGroup(t *testing.T) {
	compareCall(t, "createGroup", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct {
			Name         string
			Members      []model.ID
			AvatarSource *testFile
		}](a, 0)
		options := CreateGroupOptions{Name: p.Name, Members: p.Members}
		if p.AvatarSource != nil {
			avatar := p.AvatarSource.source()
			options.Avatar = &avatar
		}
		_, err := c.CreateGroup(ctx, options)
		return err
	})
}
