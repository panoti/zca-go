package api

import (
	"context"

	"github.com/panoti/zca-go/model"
)

// AutoReplyOptions describe an automatic answer. The times are in milliseconds; it is used every day between them.
type AutoReplyOptions struct {
	Content            string
	IsEnable           bool
	StartTime, EndTime int64
	Scope              model.AutoReplyScope
	// UIDs are the friends for AutoReplySpecificFriends and AutoReplyFriendsExcept.
	UIDs []model.ID
}

// AutoReplyResponse is the answer after an automatic answer was saved.
type AutoReplyResponse struct {
	Item    model.AutoReplyItem `json:"item"`
	Version model.Int           `json:"version"`
}

// CreateAutoReply saves an automatic answer, for business accounts.
func (c *Client) CreateAutoReply(ctx context.Context, options AutoReplyOptions) (AutoReplyResponse, error) {
	return invoke[AutoReplyResponse](ctx, c, call{
		service: "auto_reply", path: "/api/autoreply/create", post: true, params: c.autoReply(options),
	})
}

// UpdateAutoReply changes an automatic answer. All of options is written.
func (c *Client) UpdateAutoReply(ctx context.Context, id int, options AutoReplyOptions) (AutoReplyResponse, error) {
	params := c.autoReply(options)
	params["id"] = id
	return invoke[AutoReplyResponse](ctx, c, call{service: "auto_reply", path: "/api/autoreply/update", post: true, params: params})
}

func (c *Client) autoReply(options AutoReplyOptions) map[string]any {
	uids := []model.ID{}
	if options.Scope == model.AutoReplySpecificFriends || options.Scope == model.AutoReplyFriendsExcept {
		uids = append(uids, options.UIDs...)
	}
	return map[string]any{
		"cliLang":    c.s.Language,
		"enable":     options.IsEnable,
		"content":    options.Content,
		"startTime":  options.StartTime,
		"endTime":    options.EndTime,
		"recurrence": []string{"RRULE:FREQ=DAILY;"},
		"scope":      options.Scope,
		"uids":       uids,
	}
}

// DeleteAutoReply deletes an automatic answer.
func (c *Client) DeleteAutoReply(ctx context.Context, id int) error {
	return c.do(ctx, call{service: "auto_reply", path: "/api/autoreply/delete", post: true, params: map[string]any{
		"cliLang": c.s.Language, "id": id,
	}})
}

// AutoReplyList are all automatic answers.
type AutoReplyList struct {
	Item    []model.AutoReplyItem `json:"item"`
	Version model.Int             `json:"version"`
}

// GetAutoReplyList returns all automatic answers.
func (c *Client) GetAutoReplyList(ctx context.Context) (AutoReplyList, error) {
	return invoke[AutoReplyList](ctx, c, call{service: "auto_reply", path: "/api/autoreply/list", params: map[string]any{
		"version": 0, "cliLang": c.s.Language,
	}})
}
