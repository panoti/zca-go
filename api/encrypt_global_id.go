package api

import (
	"context"
	"errors"

	"github.com/panoti/zca-go/model"
)

// EncryptGlobalID turns global ids into user ids that are only for our account.
func (c *Client) EncryptGlobalID(ctx context.Context, globalIDs []model.ID) (map[model.ID]model.ID, error) {
	if len(globalIDs) == 0 {
		return nil, errors.New("zalo: no global id given")
	}
	answer, err := invoke[struct {
		Data map[model.ID]model.ID `json:"data"`
	}](ctx, c, call{service: "profile", path: "/api/gid/encrypt", params: map[string]any{"noiseUids": jsonText(globalIDs)}})
	return answer.Data, err
}
