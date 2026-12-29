package api

import (
	"cmp"
	"context"

	"github.com/panoti/zca-go/model"
)

// GroupLink is the link that lets people join a group. Enabled is 1 if it works.
type GroupLink struct {
	Link           string          `json:"link"`
	ExpirationDate model.Timestamp `json:"expiration_date"`
	Enabled        model.Int       `json:"enabled"`
}

// EnableGroupLink makes a new link for a group.
func (c *Client) EnableGroupLink(ctx context.Context, groupID model.ID) (GroupLink, error) {
	return invoke[GroupLink](ctx, c, call{service: "group", path: "/api/group/link/new", params: map[string]any{
		"grid": groupID, "imei": c.s.IMEI,
	}})
}

// DisableGroupLink turns the link of a group off.
func (c *Client) DisableGroupLink(ctx context.Context, groupID model.ID) error {
	return c.do(ctx, call{service: "group", path: "/api/group/link/disable", params: map[string]any{"grid": groupID}})
}

// GetGroupLinkDetail returns the link of a group.
func (c *Client) GetGroupLinkDetail(ctx context.Context, groupID model.ID) (GroupLink, error) {
	return invoke[GroupLink](ctx, c, call{service: "group", path: "/api/group/link/detail", params: map[string]any{
		"grid": groupID, "imei": c.s.IMEI,
	}})
}

// GetGroupLinkInfo returns the group behind a link. The first page of members is 1 (or 0).
func (c *Client) GetGroupLinkInfo(ctx context.Context, link string, memberPage int) (model.GroupInfo, error) {
	return invoke[model.GroupInfo](ctx, c, call{service: "group", path: "/api/group/link/ginfo", params: map[string]any{
		"link": link, "avatar_size": 120, "member_avatar_size": 120, "mpage": cmp.Or(memberPage, 1),
	}})
}

// JoinGroupLink joins the group behind a link. Zalo answers with error 240 if someone must let us in first, and 178 if we
// are a member already.
func (c *Client) JoinGroupLink(ctx context.Context, link string) error {
	return c.do(ctx, call{service: "group", path: "/api/group/link/join", params: map[string]any{
		"link": link, "clientLang": c.s.Language,
	}})
}
