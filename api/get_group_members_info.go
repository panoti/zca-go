package api

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/panoti/zca-go/model"
)

// GroupMemberProfile is a person in a group, who may not be a friend.
type GroupMemberProfile struct {
	DisplayName    string          `json:"displayName"`
	ZaloName       string          `json:"zaloName"`
	Avatar         string          `json:"avatar"`
	AccountStatus  model.Int       `json:"accountStatus"`
	Type           model.Int       `json:"type"`
	LastUpdateTime model.Timestamp `json:"lastUpdateTime"`
	GlobalID       model.ID        `json:"globalId"`
	ID             model.ID        `json:"id"`
}

// GetGroupMembersInfoResponse is the answer of GetGroupMembersInfo.
type GetGroupMembersInfoResponse struct {
	Profiles          map[model.ID]GroupMemberProfile `json:"profiles"`
	UnchangedsProfile []json.RawMessage               `json:"unchangeds_profile"`
}

// GetGroupMembersInfo returns the profiles of group members.
func (c *Client) GetGroupMembersInfo(ctx context.Context, memberIDs ...model.ID) (GetGroupMembersInfoResponse, error) {
	if len(memberIDs) == 0 {
		return GetGroupMembersInfoResponse{}, errors.New("zalo: no member id given")
	}
	versions := make([]string, len(memberIDs))
	for i, id := range memberIDs {
		versions[i] = strings.TrimSuffix(string(id), "_0") + "_0"
	}
	return invoke[GetGroupMembersInfoResponse](ctx, c, call{
		service: "profile", path: "/api/social/group/members",
		params: map[string]any{"friend_pversion_map": versions},
	})
}
