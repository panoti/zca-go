package api

import (
	"context"

	"github.com/panoti/zca-go/model"
)

// PinnedConversations are the chats at the top of the list.
type PinnedConversations struct {
	// Conversations are ids with "u" in front for a person and "g" for a group.
	Conversations []string  `json:"conversations"`
	Version       model.Int `json:"version"`
}

// GetPinConversations returns the chats that are pinned to the top of the list.
func (c *Client) GetPinConversations(ctx context.Context) (PinnedConversations, error) {
	return invoke[PinnedConversations](ctx, c, call{
		service: "conversation", path: "/api/pinconvers/list", params: map[string]any{"imei": c.s.IMEI},
	})
}

// SetPinnedConversations pins chats to the top of the list, or lets them go. They must all be of the same type.
func (c *Client) SetPinnedConversations(ctx context.Context, pinned bool, threadIDs []model.ID, threadType model.ThreadType) error {
	prefix := "u"
	if threadType == model.ThreadGroup {
		prefix = "g"
	}
	conversations := make([]string, len(threadIDs))
	for i, id := range threadIDs {
		conversations[i] = prefix + string(id)
	}
	return c.do(ctx, call{service: "conversation", path: "/api/pinconvers/updatev2", post: true, params: map[string]any{
		"actionType": 2 - oneIf(pinned), "conversations": conversations,
	}})
}
