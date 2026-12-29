package api

import (
	"context"

	"github.com/panoti/zca-go/model"
)

// GetQR returns addresses of the QR codes of people, by user id.
func (c *Client) GetQR(ctx context.Context, userIDs []model.ID) (map[model.ID]string, error) {
	return invoke[map[model.ID]string](ctx, c, call{
		service: "friend", path: "/api/friend/mget-qr", post: true, params: map[string]any{"fids": userIDs},
	})
}
