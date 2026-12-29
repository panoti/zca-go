package api

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/panoti/zca-go/model"
)

// RemoveFriend ends a friendship.
func (c *Client) RemoveFriend(ctx context.Context, friendID model.ID) error {
	return c.do(ctx, call{service: "friend", path: "/api/friend/remove", post: true, params: map[string]any{
		"fid": friendID, "imei": c.s.IMEI,
	}})
}

// BlockUser blocks a person.
func (c *Client) BlockUser(ctx context.Context, userID model.ID) error {
	return c.do(ctx, call{service: "friend", path: "/api/friend/block", post: true, params: map[string]any{
		"fid": userID, "imei": c.s.IMEI,
	}})
}

// UnblockUser takes a block back.
func (c *Client) UnblockUser(ctx context.Context, userID model.ID) error {
	return c.do(ctx, call{service: "friend", path: "/api/friend/unblock", post: true, params: map[string]any{
		"fid": userID, "imei": c.s.IMEI,
	}})
}

// BlockViewFeed hides our timeline from a friend, or shows it again.
func (c *Client) BlockViewFeed(ctx context.Context, block bool, userID model.ID) error {
	return c.do(ctx, call{service: "friend", path: "/api/friend/feed/block", post: true, params: map[string]any{
		"fid": userID, "isBlockFeed": oneIf(block), "imei": c.s.IMEI,
	}})
}

// GetCloseFriends returns our close friends.
func (c *Client) GetCloseFriends(ctx context.Context) ([]model.User, error) {
	return invoke[[]model.User](ctx, c, call{
		service: "profile", path: "/api/social/friend/getclosedfriends", params: map[string]any{},
	})
}

// GetRelatedFriendGroup returns the groups we share with friends, by friend. It is meant for business accounts.
func (c *Client) GetRelatedFriendGroup(ctx context.Context, friendIDs []model.ID) (map[model.ID][]model.ID, error) {
	answer, err := invoke[struct {
		GroupRelateds map[model.ID][]model.ID `json:"groupRelateds"`
	}](ctx, c, call{service: "friend", path: "/api/friend/group/related", post: true, params: map[string]any{
		"friend_ids": jsonText(friendIDs), "imei": c.s.IMEI,
	}})
	return answer.GroupRelateds, err
}

// ExtraFriendInfo is what the owner noted about a friend.
type ExtraFriendInfo struct {
	Purpose string   `json:"purpose"`
	Role    []string `json:"role"`
}

// GetExtraFriendInfo returns further information about friends, by user id.
func (c *Client) GetExtraFriendInfo(ctx context.Context, friendIDs []model.ID) (map[model.ID]ExtraFriendInfo, error) {
	if len(friendIDs) == 0 {
		return nil, errors.New("zalo: no friend id given")
	}
	return invoke[map[model.ID]ExtraFriendInfo](ctx, c, call{
		service: "friend", path: "/api/friend/context/multiget", post: true, params: map[string]any{"fids": friendIDs, "imei": c.s.IMEI},
	})
}

// FriendBoardList is the answer of GetFriendBoardList.
type FriendBoardList struct {
	Data    []json.RawMessage `json:"data"`
	Version model.Int         `json:"version"`
}

// GetFriendBoardList returns what is pinned in the chat with a friend.
func (c *Client) GetFriendBoardList(ctx context.Context, conversationID model.ID) (FriendBoardList, error) {
	return invoke[FriendBoardList](ctx, c, call{service: "friend_board", path: "/api/friendboard/list", params: map[string]any{
		"conversationId": conversationID, "version": 0, "imei": c.s.IMEI,
	}})
}
