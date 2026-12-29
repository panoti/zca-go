package api

import (
	"context"
	"errors"
	"strings"

	"github.com/panoti/zca-go/model"
)

// HiddenConversations are the hidden chats and the PIN that shows them.
type HiddenConversations struct {
	// Pin is encrypted, see model.ValidatePin.
	Pin     string `json:"pin"`
	Threads []struct {
		IsGroup  model.Int `json:"is_group"`
		ThreadID model.ID  `json:"thread_id"`
	} `json:"threads"`
}

// GetHiddenConversations returns the hidden chats.
func (c *Client) GetHiddenConversations(ctx context.Context) (HiddenConversations, error) {
	return invoke[HiddenConversations](ctx, c, call{
		service: "conversation", path: "/api/hiddenconvers/get-all", params: map[string]any{"imei": c.s.IMEI},
	})
}

// SetHiddenConversations hides chats, or shows them again. They must all be of the same type.
func (c *Client) SetHiddenConversations(ctx context.Context, hidden bool, threadIDs []model.ID, threadType model.ThreadType) error {
	if len(threadIDs) == 0 {
		return errors.New("zalo: no chat id given")
	}
	threads := make([]map[string]any, len(threadIDs))
	for i, id := range threadIDs {
		threads[i] = map[string]any{"thread_id": id, "is_group": oneIf(threadType == model.ThreadGroup)}
	}
	params := map[string]any{"add_threads": jsonText(threads), "del_threads": "[]", "imei": c.s.IMEI}
	if !hidden {
		params["add_threads"], params["del_threads"] = params["del_threads"], params["add_threads"]
	}
	return c.do(ctx, call{service: "conversation", path: "/api/hiddenconvers/add-remove", post: true, params: params})
}

// ResetHiddenConversPin removes the PIN of the hidden chats.
func (c *Client) ResetHiddenConversPin(ctx context.Context) error {
	return c.do(ctx, call{service: "conversation", path: "/api/hiddenconvers/reset", params: map[string]any{}})
}

// UpdateHiddenConversPin sets the PIN of the hidden chats: four digits.
func (c *Client) UpdateHiddenConversPin(ctx context.Context, pin string) error {
	if len(pin) != 4 || strings.Trim(pin, "0123456789") != "" {
		return errors.New("zalo: the PIN must have 4 digits")
	}
	return c.do(ctx, call{service: "conversation", path: "/api/hiddenconvers/update-pin", params: map[string]any{
		"new_pin": model.EncryptPin(pin), "imei": c.s.IMEI,
	}})
}
