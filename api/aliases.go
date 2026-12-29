package api

import (
	"cmp"
	"context"

	"github.com/panoti/zca-go/model"
)

// ChangeFriendAlias sets the name we gave a friend.
func (c *Client) ChangeFriendAlias(ctx context.Context, alias string, friendID model.ID) error {
	return c.do(ctx, call{service: "alias", path: "/api/alias/update", params: map[string]any{
		"friendId": friendID, "alias": alias, "imei": c.s.IMEI,
	}})
}

// RemoveFriendAlias removes the name we gave a friend.
func (c *Client) RemoveFriendAlias(ctx context.Context, friendID model.ID) error {
	return c.do(ctx, call{service: "alias", path: "/api/alias/remove", params: map[string]any{"friendId": friendID}})
}

// FriendAlias is the name we gave a friend.
type FriendAlias struct {
	UserID model.ID `json:"userId"`
	Alias  string   `json:"alias"`
}

// AliasList is the answer of GetAliasList.
type AliasList struct {
	Items      []FriendAlias   `json:"items"`
	UpdateTime model.Timestamp `json:"updateTime"`
}

// GetAliasList returns the names we gave our friends. count 0 means 100, the first page is 1 (or 0).
func (c *Client) GetAliasList(ctx context.Context, count, page int) (AliasList, error) {
	return invoke[AliasList](ctx, c, call{service: "alias", path: "/api/alias/list", params: map[string]any{
		"page": cmp.Or(page, 1), "count": cmp.Or(count, 100), "imei": c.s.IMEI,
	}})
}
