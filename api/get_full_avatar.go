package api

import (
	"context"

	"github.com/panoti/zca-go/model"
)

// FullAvatar has the addresses of a profile picture in full size.
type FullAvatar struct {
	BkFullAvatar string `json:"bk_full_avatar"`
	FullAvatar   string `json:"full_avatar"`
}

// GetFullAvatar returns the profile picture of a person in full size.
func (c *Client) GetFullAvatar(ctx context.Context, friendID model.ID) (FullAvatar, error) {
	return invoke[FullAvatar](ctx, c, call{
		service: "profile", path: "/api/social/profile/avatar", params: map[string]any{"fid": friendID, "imei": c.s.IMEI},
	})
}
