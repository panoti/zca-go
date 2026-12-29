package api

import (
	"cmp"
	"context"
	"errors"

	"github.com/panoti/zca-go/model"
)

// GetMultiUsersByPhones finds people by phone number. The keys are the numbers. avatarSize 0 means large.
func (c *Client) GetMultiUsersByPhones(ctx context.Context, phoneNumbers []string, avatarSize model.AvatarSize) (map[string]model.UserBasic, error) {
	if len(phoneNumbers) == 0 {
		return nil, errors.New("zalo: no phone number given")
	}
	phones := make([]string, len(phoneNumbers))
	for i, number := range phoneNumbers {
		phones[i] = c.fullPhone(number)
	}
	return invoke[map[string]model.UserBasic](ctx, c, call{service: "friend", path: "/api/friend/profile/multiget", params: map[string]any{
		"phones": phones, "avatar_size": cmp.Or(avatarSize, model.AvatarLarge), "language": c.s.Language,
	}})
}
