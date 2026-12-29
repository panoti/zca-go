package api

import (
	"cmp"
	"context"
	"encoding/json"

	"github.com/panoti/zca-go/internal/wire"
	"github.com/panoti/zca-go/model"
)

// GroupInvitation is an invitation to a group that waits for our answer.
type GroupInvitation struct {
	GroupInfo struct {
		model.GroupInfo
		// Topic is only in the answer of GetGroupInviteBoxInfo.
		Topic *model.GroupTopic `json:"topic"`
	} `json:"groupInfo"`
	InviterInfo   model.GroupCurrentMem `json:"inviterInfo"`
	GrCreatorInfo model.GroupCurrentMem `json:"grCreatorInfo"`
	// ExpiredTS is at most 7 days away.
	ExpiredTS model.Timestamp `json:"expiredTs"`
	Type      model.Int       `json:"type"`
}

// GroupInviteBoxInfoOptions are the pages of members in GetGroupInviteBoxInfo. 0 means the first page, and 10 members.
type GroupInviteBoxInfoOptions struct{ MPage, MCount int }

// GetGroupInviteBoxInfo returns the invitation to one group.
func (c *Client) GetGroupInviteBoxInfo(ctx context.Context, groupID model.ID, options GroupInviteBoxInfoOptions) (GroupInvitation, error) {
	result, err := invoke[GroupInvitation](ctx, c, call{service: "group", path: "/api/group/inv-box/inv-info", params: map[string]any{
		"grId": groupID, "mcount": cmp.Or(options.MCount, 10), "mpage": cmp.Or(options.MPage, 1),
	}})
	if topic := result.GroupInfo.Topic; topic != nil {
		topic.Params = unpackField(topic.Params, "extra")
	}
	return result, err
}

// unpackField unpacks one field of an object that is text with JSON in it.
func unpackField(object model.JSONText, name string) model.JSONText {
	var fields map[string]json.RawMessage
	if json.Unmarshal(object, &fields) != nil || fields[name] == nil {
		return object
	}
	var inner model.JSONText
	_ = inner.UnmarshalJSON(fields[name])
	fields[name] = json.RawMessage(inner)
	if text, err := wire.EncodeJSON(fields); err == nil {
		return model.JSONText(text)
	}
	return object
}

// GroupInviteBoxListOptions are the pages of GetGroupInviteBoxList. The first Page is 0, the first MPage (the members of
// each group) is 1. 0 means 12 invitations with 10 members each.
type GroupInviteBoxListOptions struct{ Page, InvPerPage, MPage, MCount int }

// GroupInviteBoxList is one page of invitations.
type GroupInviteBoxList struct {
	Invitations []GroupInvitation `json:"invitations"`
	Total       model.Int         `json:"total"`
	HasMore     model.Int         `json:"hasMore"`
}

// GetGroupInviteBoxList returns the invitations that wait for our answer.
func (c *Client) GetGroupInviteBoxList(ctx context.Context, options GroupInviteBoxListOptions) (GroupInviteBoxList, error) {
	return invoke[GroupInviteBoxList](ctx, c, call{service: "group", path: "/api/group/inv-box/list", params: map[string]any{
		"mpage":              cmp.Or(options.MPage, 1),
		"page":               options.Page,
		"invPerPage":         cmp.Or(options.InvPerPage, 12),
		"mcount":             cmp.Or(options.MCount, 10),
		"lastGroupId":        nil,
		"avatar_size":        120,
		"member_avatar_size": 120,
	}})
}

// JoinGroupInviteBox accepts the invitation to a group.
func (c *Client) JoinGroupInviteBox(ctx context.Context, groupID model.ID) error {
	return c.do(ctx, call{service: "group", path: "/api/group/inv-box/join", params: map[string]any{
		"grid": groupID, "lang": c.s.Language,
	}})
}

// DeletedInvitations is the answer of DeleteGroupInviteBox.
type DeletedInvitations struct {
	DelInvitationIDs []model.ID `json:"delInvitaionIds"` // Zalo's own spelling
	ErrMap           map[model.ID]struct {
		Err model.Int `json:"err"`
	} `json:"errMap"`
}

// DeleteGroupInviteBox declines invitations. blockFutureInvite also stops new ones to these groups.
func (c *Client) DeleteGroupInviteBox(ctx context.Context, groupIDs []model.ID, blockFutureInvite bool) (DeletedInvitations, error) {
	invitations := make([]map[string]model.ID, len(groupIDs))
	for i, id := range groupIDs {
		invitations[i] = map[string]model.ID{"grid": id}
	}
	return invoke[DeletedInvitations](ctx, c, call{service: "group", path: "/api/group/inv-box/mdel-inv", params: map[string]any{
		"invitations": jsonText(invitations), "block": oneIf(blockFutureInvite),
	}})
}
