package api

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"

	"github.com/panoti/zca-go/model"
)

// MiniProfileType tells people from official accounts.
type MiniProfileType int

const (
	MiniProfileUser MiniProfileType = 0
	// MiniProfileOA is an official account.
	MiniProfileOA MiniProfileType = 5
	// MiniProfileZOA is an official account of Zalo itself, such as zCloud.
	MiniProfileZOA MiniProfileType = 7
)

// MiniProfile is the short profile of a person or an official account.
type MiniProfile struct {
	UserID   model.ID               `json:"userId"`
	Avatar   string                 `json:"avatar"`
	GlobalID model.ID               `json:"globalId"`
	Type     model.Int              `json:"type"` // a MiniProfileType
	BizPkg   model.ZBusinessPackage `json:"bizPkg"`
	OAInfo   json.RawMessage        `json:"oaInfo"`
	ZaloName string                 `json:"zaloName"`
}

// GetMiniProfiles returns short profiles, also of people who are not friends. avatarSize 0 means medium.
func (c *Client) GetMiniProfiles(ctx context.Context, userIDs []model.ID, avatarSize model.AvatarSize) (map[model.ID]MiniProfile, error) {
	if len(userIDs) == 0 {
		return nil, errors.New("zalo: no user id given")
	}
	return invoke[map[model.ID]MiniProfile](ctx, c, call{
		service: "profile", path: "/api/social/friend/getminiprofiles", post: true, params: map[string]any{
			"friend_ids": userIDs, "avatar_size": cmp.Or(avatarSize, model.AvatarMedium), "incInvalid": 1, "srcReq": 5,
		},
	})
}
