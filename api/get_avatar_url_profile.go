package api

import (
	"cmp"
	"context"

	"github.com/panoti/zca-go/model"
)

// ProfileAvatar has the address of a profile picture.
type ProfileAvatar struct {
	Avatar string `json:"avatar"`
}

// GetAvatarURLProfile returns the profile pictures of people, by user id. avatarSize 0 means large.
func (c *Client) GetAvatarURLProfile(ctx context.Context, friendIDs []model.ID, avatarSize model.AvatarSize) (map[model.ID]ProfileAvatar, error) {
	return invoke[map[model.ID]ProfileAvatar](ctx, c, call{
		service: "profile", path: "/api/social/profile/avatar-url", params: map[string]any{
			"friend_ids": friendIDs, "avatar_size": cmp.Or(avatarSize, model.AvatarLarge), "srcReq": -1,
		},
	})
}
