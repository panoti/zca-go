package api

import (
	"cmp"
	"context"

	"github.com/panoti/zca-go/model"
)

// FindUserByUsername finds a person by user name. avatarSize 0 means large.
func (c *Client) FindUserByUsername(ctx context.Context, username string, avatarSize model.AvatarSize) (model.UserBasic, error) {
	return invoke[model.UserBasic](ctx, c, call{service: "friend", path: "/api/friend/search/by-user-name", params: map[string]any{
		"user_name": username, "avatar_size": cmp.Or(avatarSize, model.AvatarLarge),
	}})
}
