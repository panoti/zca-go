package api

import (
	"context"
	"encoding/json"

	"github.com/panoti/zca-go/model"
)

// ArchivedChats are the chats in the archive.
type ArchivedChats struct {
	Items   []json.RawMessage `json:"items"`
	Version model.Int         `json:"version"`
}

// GetArchivedChatList returns the chats in the archive.
func (c *Client) GetArchivedChatList(ctx context.Context) (ArchivedChats, error) {
	return invoke[ArchivedChats](ctx, c, call{service: "label", path: "/api/archivedchat/list", params: map[string]any{
		"version": 1, "imei": c.s.IMEI,
	}})
}

// Conversation names a chat.
type Conversation struct {
	ID   model.ID         `json:"id"`
	Type model.ThreadType `json:"type"`
}

// UpdateArchivedChatListResponse is the answer of UpdateArchivedChatList.
type UpdateArchivedChatListResponse struct {
	NeedResync model.Int `json:"needResync"`
	Version    model.Int `json:"version"`
}

// UpdateArchivedChatList puts chats in the archive, or takes them out.
func (c *Client) UpdateArchivedChatList(ctx context.Context, archived bool, conversations ...Conversation) (UpdateArchivedChatListResponse, error) {
	return invoke[UpdateArchivedChatListResponse](ctx, c, call{
		service: "label", path: "/api/archivedchat/update", post: true, params: map[string]any{
			"actionType": 1 - oneIf(archived), "ids": conversations, "imei": c.s.IMEI, "version": c.s.Now().UnixMilli(),
		},
	})
}
