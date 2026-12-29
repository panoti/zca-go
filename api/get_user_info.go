package api

import (
	"cmp"
	"context"
	"errors"
	"strings"

	"github.com/panoti/zca-go/model"
)

// UserInfoResponse is the answer of GetUserInfo. The keys are the ids, some with "_0" at the end.
type UserInfoResponse struct {
	UnchangedProfiles map[string]model.UnchangedProfile `json:"unchanged_profiles"`
	PhonebookVersion  model.Int                         `json:"phonebook_version"`
	ChangedProfiles   map[string]model.User             `json:"changed_profiles"`
}

// GetUserInfo returns the profiles of people. avatarSize 0 means small.
func (c *Client) GetUserInfo(ctx context.Context, userIDs []model.ID, avatarSize model.AvatarSize) (UserInfoResponse, error) {
	if len(userIDs) == 0 {
		return UserInfoResponse{}, errors.New("zalo: no user id given")
	}
	versions := make([]string, len(userIDs))
	for i, id := range userIDs {
		versions[i] = string(id)
		if !strings.Contains(versions[i], "_") {
			versions[i] += "_0"
		}
	}
	return invoke[UserInfoResponse](ctx, c, call{
		service: "profile", path: "/api/social/friend/getprofiles/v2", post: true,
		params: map[string]any{
			"phonebook_version":   c.s.PhonebookNo,
			"friend_pversion_map": versions,
			"avatar_size":         cmp.Or(avatarSize, model.AvatarSmall),
			"language":            c.s.Language,
			"show_online_status":  1,
			"imei":                c.s.IMEI,
		},
	})
}
