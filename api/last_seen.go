package api

import (
	"context"
	"encoding/json"

	"github.com/panoti/zca-go/model"
)

// lastSeenPerCall is how many people and how many groups Zalo Web asks about at once.
const lastSeenPerCall = 50

// GetLastSeen returns how far the account has read these chats. A chat that Zalo says nothing about is left out. If a later
// request fails, the answers of the earlier ones come with the error.
func (c *Client) GetLastSeen(ctx context.Context, users, groups []model.ID) ([]model.LastSeen, error) {
	next := func(ids *[]model.ID) []model.ID {
		n := min(len(*ids), lastSeenPerCall)
		some := (*ids)[:n:n]
		*ids = (*ids)[n:]
		if n == 0 {
			return []model.ID{}
		}
		return some
	}
	var seen []model.LastSeen
	for len(users)+len(groups) > 0 {
		answer, err := invoke[struct {
			ClearUnreadInfo []json.RawMessage `json:"clearUnreadInfo"`
		}](ctx, c, call{service: "chat", path: "/api/preloadconvers/get-last-seen", params: map[string]any{
			"param": jsonText(map[string]any{"group": next(&groups), "oneone": next(&users)}),
		}})
		if err != nil {
			return seen, err
		}
		seen = append(seen, readLastSeen(answer.ClearUnreadInfo)...)
	}
	return seen, nil
}
