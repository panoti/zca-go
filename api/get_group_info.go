package api

import (
	"context"
	"errors"

	"github.com/panoti/zca-go/internal/wire"
	"github.com/panoti/zca-go/model"
)

// PendingApprove are people who wait to be let into a group.
type PendingApprove struct {
	Time model.Timestamp `json:"time"`
	UIDs []model.ID      `json:"uids"`
}

// GroupInfoEntry is a group in the answer of GetGroupInfo.
type GroupInfoEntry struct {
	model.GroupInfo
	// MemVerList are the members' ids, each with "_" and a version.
	MemVerList     []string       `json:"memVerList"`
	PendingApprove PendingApprove `json:"pendingApprove"`
}

// GroupInfoResponse is the answer of GetGroupInfo.
type GroupInfoResponse struct {
	RemovedsGroup   []model.ID                  `json:"removedsGroup"`
	UnchangedsGroup []model.ID                  `json:"unchangedsGroup"`
	GridInfoMap     map[model.ID]GroupInfoEntry `json:"gridInfoMap"`
}

// GetGroupInfo returns names, settings and members of groups.
func (c *Client) GetGroupInfo(ctx context.Context, groupIDs ...model.ID) (GroupInfoResponse, error) {
	if len(groupIDs) == 0 {
		return GroupInfoResponse{}, errors.New("zalo: no group id given")
	}
	versions := map[model.ID]int{}
	for _, id := range groupIDs {
		versions[id] = 0
	}
	text, err := wire.EncodeJSON(versions)
	if err != nil {
		return GroupInfoResponse{}, err
	}
	return invoke[GroupInfoResponse](ctx, c, call{
		service: "group", path: "/api/group/getmg-v2", post: true,
		params: map[string]any{"gridVerMap": string(text)},
	})
}
