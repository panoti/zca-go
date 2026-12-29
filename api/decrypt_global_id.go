package api

import (
	"context"
	"errors"

	"github.com/panoti/zca-go/internal/wire"
	"github.com/panoti/zca-go/model"
)

// DecryptGlobalID finds the usual ids behind the ones the phone uses in SyncMessages. Unknown ids are missing in the answer.
func (c *Client) DecryptGlobalID(ctx context.Context, globalIDs []string) (map[string]model.ID, error) {
	if len(globalIDs) == 0 {
		return nil, errors.New("zalo: no global id given")
	}
	list, err := wire.EncodeJSON(globalIDs)
	if err != nil {
		return nil, err
	}
	answer, err := invoke[struct {
		Data map[string]model.ID `json:"data"`
	}](ctx, c, call{service: "profile", path: "/api/gid/decrypt", params: map[string]any{"globalUids": string(list)}})
	return answer.Data, err
}
