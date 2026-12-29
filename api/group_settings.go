package api

import (
	"context"
	"errors"
	"strconv"

	"github.com/panoti/zca-go/model"
)

// ChangeGroupName renames a group. An empty name becomes the time in milliseconds.
func (c *Client) ChangeGroupName(ctx context.Context, name string, groupID model.ID) error {
	if name == "" {
		name = strconv.FormatInt(c.s.Now().UnixMilli(), 10)
	}
	return c.do(ctx, call{service: "group", path: "/api/group/updateinfo", post: true, params: map[string]any{
		"grid": groupID, "gname": name, "imei": c.s.IMEI,
	}})
}

// ChangeGroupOwner gives a group to another member. We lose our rights as its owner.
func (c *Client) ChangeGroupOwner(ctx context.Context, memberID, groupID model.ID) error {
	return c.do(ctx, call{service: "group", path: "/api/group/change-owner", params: map[string]any{
		"grid": groupID, "newAdminId": memberID, "imei": c.s.IMEI, "language": c.s.Language,
	}})
}

// DisperseGroup closes a group for everyone.
func (c *Client) DisperseGroup(ctx context.Context, groupID model.ID) error {
	return c.do(ctx, call{service: "group", path: "/api/group/disperse", post: true, params: map[string]any{
		"grid": groupID, "imei": c.s.IMEI,
	}})
}

// LeaveGroup leaves a group. silent does not tell the members. Zalo may answer with error 166 if we are not in it.
func (c *Client) LeaveGroup(ctx context.Context, groupID model.ID, silent bool) error {
	return c.do(ctx, call{service: "group", path: "/api/group/leave", post: true, params: map[string]any{
		"grids": []model.ID{groupID}, "imei": c.s.IMEI, "silent": oneIf(silent), "language": c.s.Language,
	}})
}

// UpgradeGroupToCommunity turns a group into a community. The account must be verified and its owner over 18. Zalo
// answers with error 185 if we own too many.
func (c *Client) UpgradeGroupToCommunity(ctx context.Context, groupID model.ID) error {
	return c.do(ctx, call{service: "group", path: "/api/group/upgrade/community", params: map[string]any{
		"grId": groupID, "language": c.s.Language,
	}})
}

// UpdateGroupSettingsOptions are all the switches of a group. UpdateGroupSettings also turns off what is false here.
type UpdateGroupSettingsOptions struct {
	// BlockName stops members from changing the name and the picture.
	BlockName bool
	// SignAdminMsg highlights messages of the owner and the deputies.
	SignAdminMsg bool
	// SetTopicOnly stops pinning messages, notes and polls to the top of the chat.
	SetTopicOnly bool
	// EnableMsgHistory lets new members read the latest messages.
	EnableMsgHistory bool
	// JoinAppr means that new members must be let in.
	JoinAppr bool
	// LockCreatePost stops members from making notes and reminders.
	LockCreatePost bool
	// LockCreatePoll stops members from making polls.
	LockCreatePoll bool
	// LockSendMsg stops members from writing.
	LockSendMsg bool
	// LockViewMember hides the list of members, only in communities.
	LockViewMember bool
}

// UpdateGroupSettings sets all switches of a group. Zalo may answer with error 166 if we may not.
func (c *Client) UpdateGroupSettings(ctx context.Context, options UpdateGroupSettingsOptions, groupID model.ID) error {
	return c.do(ctx, call{service: "group", path: "/api/group/setting/update", params: map[string]any{
		"blockName":        oneIf(options.BlockName),
		"signAdminMsg":     oneIf(options.SignAdminMsg),
		"setTopicOnly":     oneIf(options.SetTopicOnly),
		"enableMsgHistory": oneIf(options.EnableMsgHistory),
		"joinAppr":         oneIf(options.JoinAppr),
		"lockCreatePost":   oneIf(options.LockCreatePost),
		"lockCreatePoll":   oneIf(options.LockCreatePoll),
		"lockSendMsg":      oneIf(options.LockSendMsg),
		"lockViewMember":   oneIf(options.LockViewMember),
		// zca-js always sends these like this.
		"bannFeature": 0, "dirtyMedia": 0, "banDuration": 0, "blocked_members": []model.ID{},
		"grid": groupID, "imei": c.s.IMEI,
	}})
}

// ExtraGroupInfo is what the owner of the account noted about a group.
type ExtraGroupInfo struct {
	Purpose string   `json:"purpose"`
	Role    []string `json:"role"`
}

// GetExtraGroupInfo returns further information about groups, by group.
func (c *Client) GetExtraGroupInfo(ctx context.Context, groupIDs []model.ID) (map[model.ID]ExtraGroupInfo, error) {
	if len(groupIDs) == 0 {
		return nil, errors.New("zalo: no group id given")
	}
	return invoke[map[model.ID]ExtraGroupInfo](ctx, c, call{
		service: "group", path: "/api/group/userctx/multiget", post: true, params: map[string]any{"grids": groupIDs, "imei": c.s.IMEI},
	})
}
