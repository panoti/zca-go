package api

import (
	"cmp"
	"context"
	"encoding/json"

	"github.com/panoti/zca-go/model"
)

// AddUserToGroupResponse says who could not be added.
type AddUserToGroupResponse struct {
	ErrorMembers []model.ID            `json:"errorMembers"`
	ErrorData    map[string][]model.ID `json:"error_data"`
}

// AddUserToGroup adds people to a group, or invites them if they don't let us add them.
func (c *Client) AddUserToGroup(ctx context.Context, memberIDs []model.ID, groupID model.ID) (AddUserToGroupResponse, error) {
	types := make([]int, len(memberIDs))
	for i := range types {
		types[i] = -1
	}
	return invoke[AddUserToGroupResponse](ctx, c, call{service: "group", path: "/api/group/invite/v2", post: true, params: map[string]any{
		"grid": groupID, "members": memberIDs, "memberTypes": types, "imei": c.s.IMEI, "clientLang": c.s.Language,
	}})
}

// RemoveUserFromGroup removes people from a group and returns those it could not remove. Zalo may answer with error 165
// (they are not in the group) or 166 (we may not do this).
func (c *Client) RemoveUserFromGroup(ctx context.Context, memberIDs []model.ID, groupID model.ID) (failed []model.ID, err error) {
	answer, err := invoke[struct {
		ErrorMembers []model.ID `json:"errorMembers"`
	}](ctx, c, call{service: "group", path: "/api/group/kickout", post: true, params: map[string]any{
		"grid": groupID, "members": memberIDs, "imei": c.s.IMEI,
	}})
	return answer.ErrorMembers, err
}

// InviteResult says whether an invitation to one group worked. ErrorCode 0 means it did.
type InviteResult struct {
	ErrorCode    model.Int       `json:"error_code"`
	ErrorMessage string          `json:"error_message"`
	Data         json.RawMessage `json:"data"`
}

// InviteUserToGroups invites one person to several groups. The answer is by group.
func (c *Client) InviteUserToGroups(ctx context.Context, userID model.ID, groupIDs []model.ID) (map[model.ID]InviteResult, error) {
	answer, err := invoke[struct {
		GridMessageMap map[model.ID]InviteResult `json:"grid_message_map"`
	}](ctx, c, call{service: "group", path: "/api/group/invite/multi", params: map[string]any{
		"grids": groupIDs, "member": userID, "memberType": -1, "srcInteraction": 2, "clientLang": c.s.Language,
	}})
	return answer.GridMessageMap, err
}

// AddGroupBlockedMember blocks people from a group.
func (c *Client) AddGroupBlockedMember(ctx context.Context, memberIDs []model.ID, groupID model.ID) error {
	return c.do(ctx, call{service: "group", path: "/api/group/blockedmems/add", params: map[string]any{
		"grid": groupID, "members": memberIDs,
	}})
}

// RemoveGroupBlockedMember takes the block of people from a group back.
func (c *Client) RemoveGroupBlockedMember(ctx context.Context, memberIDs []model.ID, groupID model.ID) error {
	return c.do(ctx, call{service: "group", path: "/api/group/blockedmems/remove", params: map[string]any{
		"grid": groupID, "members": memberIDs,
	}})
}

// GroupBlockedMembers is one page of the people a group has blocked.
type GroupBlockedMembers struct {
	BlockedMembers []model.GroupCurrentMem `json:"blocked_members"`
	HasMore        model.Int               `json:"has_more"`
}

// GetGroupBlockedMember returns the people a group has blocked. count 0 means 50, the first page is 1 (or 0).
func (c *Client) GetGroupBlockedMember(ctx context.Context, groupID model.ID, page, count int) (GroupBlockedMembers, error) {
	return invoke[GroupBlockedMembers](ctx, c, call{service: "group", path: "/api/group/blockedmems/list", params: map[string]any{
		"grid": groupID, "page": cmp.Or(page, 1), "count": cmp.Or(count, 50), "imei": c.s.IMEI,
	}})
}

// AddGroupDeputy makes members deputies of the group's owner.
func (c *Client) AddGroupDeputy(ctx context.Context, memberIDs []model.ID, groupID model.ID) error {
	return c.do(ctx, call{service: "group", path: "/api/group/admins/add", params: map[string]any{
		"grid": groupID, "members": memberIDs, "imei": c.s.IMEI,
	}})
}

// RemoveGroupDeputy makes deputies normal members again.
func (c *Client) RemoveGroupDeputy(ctx context.Context, memberIDs []model.ID, groupID model.ID) error {
	return c.do(ctx, call{service: "group", path: "/api/group/admins/remove", params: map[string]any{
		"grid": groupID, "members": memberIDs, "imei": c.s.IMEI,
	}})
}

// PendingGroupMembers are the people who asked to join a group.
type PendingGroupMembers struct {
	Time  model.Timestamp `json:"time"`
	Users []struct {
		UID        model.ID        `json:"uid"`
		Dpn        string          `json:"dpn"`
		Avatar     string          `json:"avatar"`
		UserSubmit json.RawMessage `json:"user_submit"`
	} `json:"users"`
}

// GetPendingGroupMembers returns the people who asked to join a group. Only its owner and deputies may.
func (c *Client) GetPendingGroupMembers(ctx context.Context, groupID model.ID) (PendingGroupMembers, error) {
	return invoke[PendingGroupMembers](ctx, c, call{service: "group", path: "/api/group/pending-mems/list", params: map[string]any{
		"grid": groupID, "imei": c.s.IMEI,
	}})
}

// ReviewPendingMemberRequestStatus says what happened to one request to join.
type ReviewPendingMemberRequestStatus = model.Int

const (
	ReviewSuccess                ReviewPendingMemberRequestStatus = 0
	ReviewInsufficientPermission ReviewPendingMemberRequestStatus = 166
	ReviewNotInPendingList       ReviewPendingMemberRequestStatus = 170
	ReviewAlreadyInGroup         ReviewPendingMemberRequestStatus = 178
)

// ReviewPendingMemberRequest lets people into a group or turns them away. The answer is by person.
func (c *Client) ReviewPendingMemberRequest(ctx context.Context, memberIDs []model.ID, approve bool, groupID model.ID) (map[model.ID]ReviewPendingMemberRequestStatus, error) {
	return invoke[map[model.ID]ReviewPendingMemberRequestStatus](ctx, c, call{
		service: "group", path: "/api/group/pending-mems/review",
		params: map[string]any{"grid": groupID, "members": memberIDs, "isApprove": oneIf(approve)},
	})
}
