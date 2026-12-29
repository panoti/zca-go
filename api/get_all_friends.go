package api

import (
	"cmp"
	"context"

	"github.com/panoti/zca-go/model"
)

// GetAllFriendsOptions are optional: the zero value asks for everyone.
type GetAllFriendsOptions struct {
	// Count is the size of a page. 0 means 20000.
	Count int
	// Page starts at 1. 0 means 1.
	Page int
	// AvatarSize 0 means small.
	AvatarSize model.AvatarSize
}

// GetAllFriends returns the friends of the account.
func (c *Client) GetAllFriends(ctx context.Context, options GetAllFriendsOptions) ([]model.User, error) {
	return invoke[[]model.User](ctx, c, call{
		service: "profile", path: "/api/social/friend/getfriends",
		params: map[string]any{
			"incInvalid":  1,
			"page":        cmp.Or(options.Page, 1),
			"count":       cmp.Or(options.Count, 20000),
			"avatar_size": cmp.Or(options.AvatarSize, model.AvatarSmall),
			"actiontime":  0,
			"imei":        c.s.IMEI,
		},
	})
}
