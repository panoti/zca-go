package api

import (
	"cmp"
	"context"
	"errors"
	"strings"

	"github.com/panoti/zca-go/model"
)

// FindUser finds a person by phone number. avatarSize 0 means large. Zalo returns empty fields for a person who does not
// want to be found.
func (c *Client) FindUser(ctx context.Context, phoneNumber string, avatarSize model.AvatarSize) (model.UserBasic, error) {
	if phoneNumber == "" {
		return model.UserBasic{}, errors.New("zalo: no phone number given")
	}
	return invoke[model.UserBasic](ctx, c, call{service: "friend", path: "/api/friend/profile/get", allow: 216, params: map[string]any{
		"phone":       c.fullPhone(phoneNumber),
		"avatar_size": cmp.Or(avatarSize, model.AvatarLarge),
		"language":    c.s.Language,
		"imei":        c.s.IMEI,
		"reqSrc":      40,
	}})
}

// fullPhone puts the country in front of a Vietnamese number.
func (c *Client) fullPhone(number string) string {
	if rest, ok := strings.CutPrefix(number, "0"); ok && c.s.Language == "vi" {
		return "84" + rest
	}
	return number
}
