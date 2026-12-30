package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/panoti/zca-go/internal/session"
	"github.com/panoti/zca-go/internal/wire"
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
		answer, err := invoke[json.RawMessage](ctx, c, call{service: "chat", path: "/api/preloadconvers/get-last-seen", params: map[string]any{
			"param": jsonText(map[string]any{"group": next(&groups), "oneone": next(&users)}),
		}})
		if err != nil {
			return seen, err
		}
		list, err := openLastSeen(answer)
		if err != nil {
			return seen, err
		}
		seen = append(seen, readLastSeen(list)...)
	}
	return seen, nil
}

// openLastSeen gets the list out of the answer. Other than in all other answers, there is a second one in it, as text.
func openLastSeen(answer json.RawMessage) ([]json.RawMessage, error) {
	type list struct {
		ClearUnreadInfo []json.RawMessage `json:"clearUnreadInfo"`
	}
	var outer struct {
		list
		Data model.JSONText `json:"data"`
	}
	if len(answer) == 0 || string(answer) == "null" {
		return nil, nil
	}
	if err := wire.DecodeJSON(answer, &outer); err != nil {
		return nil, errors.New("zalo: the answer about what was read is not the JSON we expect")
	}
	if len(outer.Data) == 0 || string(outer.Data) == "null" {
		var fields map[string]json.RawMessage
		if json.Unmarshal(answer, &fields) == nil && len(fields) > 0 && outer.Data == nil && outer.ClearUnreadInfo == nil {
			return nil, fmt.Errorf("zalo: the answer about what was read has only %q", slices.Sorted(maps.Keys(fields)))
		}
		return outer.ClearUnreadInfo, nil
	}
	var inner struct {
		session.Reply
		Data list `json:"data"`
	}
	if err := wire.DecodeJSON(outer.Data, &inner); err != nil {
		return nil, errors.New("zalo: the inner answer about what was read is not the JSON we expect")
	}
	return inner.Data.ClearUnreadInfo, inner.Err()
}
