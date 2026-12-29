package api

import (
	"context"
	"encoding/json"

	"github.com/panoti/zca-go/model"
)

// FriendOnline is a friend who is online.
type FriendOnline struct {
	UserID model.ID `json:"userId"`
	Status string   `json:"status"`
}

// FriendOnlines is the answer of GetFriendOnlines.
type FriendOnlines struct {
	Predefine   []string       `json:"predefine"`
	OwnerStatus string         `json:"ownerStatus"`
	Onlines     []FriendOnline `json:"onlines"`
}

// GetFriendOnlines returns the friends who are online.
func (c *Client) GetFriendOnlines(ctx context.Context) (FriendOnlines, error) {
	result, err := invoke[FriendOnlines](ctx, c, call{
		service: "profile", path: "/api/social/friend/onlines", params: map[string]any{"imei": c.s.IMEI},
	})
	for i, each := range result.Onlines {
		// The status is text with JSON in it.
		var inner struct{ Status *string }
		if json.Unmarshal([]byte(each.Status), &inner) == nil && inner.Status != nil {
			result.Onlines[i].Status = *inner.Status
		}
	}
	return result, err
}
