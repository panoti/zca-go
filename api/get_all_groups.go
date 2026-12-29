package api

import (
	"context"

	"github.com/panoti/zca-go/model"
)

// GetAllGroupsResponse is the answer of GetAllGroups: the group ids, each with its version.
type GetAllGroupsResponse struct {
	Version    model.ID              `json:"version"`
	GridVerMap map[model.ID]model.ID `json:"gridVerMap"`
}

// GetAllGroups returns the ids of all groups of the account. GetGroupInfo has their names.
func (c *Client) GetAllGroups(ctx context.Context) (GetAllGroupsResponse, error) {
	return invoke[GetAllGroupsResponse](ctx, c, call{service: "group_poll", path: "/api/group/getlg/v4"})
}
