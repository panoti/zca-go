package api

import (
	"context"
	"errors"

	"github.com/panoti/zca-go/model"
)

// CreatePollOptions describe a new poll.
type CreatePollOptions struct {
	Question string
	Options  []string
	// ExpiredTime is when the poll ends, in milliseconds. 0 means never.
	ExpiredTime int64
	// AllowMultiChoices lets people choose more than one answer.
	AllowMultiChoices bool
	// AllowAddNewOption lets members add answers.
	AllowAddNewOption bool
	// HideVotePreview hides the result from those who have not voted.
	HideVotePreview bool
	// IsAnonymous hides who voted.
	IsAnonymous bool
}

// CreatePoll starts a poll in a group.
func (c *Client) CreatePoll(ctx context.Context, options CreatePollOptions, groupID model.ID) (model.PollDetail, error) {
	return invoke[model.PollDetail](ctx, c, call{service: "group", path: "/api/poll/create", post: true, params: map[string]any{
		"group_id":             groupID,
		"question":             options.Question,
		"options":              options.Options,
		"expired_time":         options.ExpiredTime,
		"pinAct":               false,
		"allow_multi_choices":  options.AllowMultiChoices,
		"allow_add_new_option": options.AllowAddNewOption,
		"is_hide_vote_preview": options.HideVotePreview,
		"is_anonymous":         options.IsAnonymous,
		"poll_type":            0,
		"src":                  1,
		"imei":                 c.s.IMEI,
	}})
}

// NewPollOption is an answer to add to a poll. Voted also votes for it.
type NewPollOption struct {
	Voted   bool   `json:"voted"`
	Content string `json:"content"`
}

type pollOptions struct {
	Options []model.PollOption `json:"options"`
}

// AddPollOptions adds answers to a poll and votes for votedOptionIDs. It returns all answers.
func (c *Client) AddPollOptions(ctx context.Context, pollID int, options []NewPollOption, votedOptionIDs []int) ([]model.PollOption, error) {
	answer, err := invoke[pollOptions](ctx, c, call{service: "group", path: "/api/poll/option/add", params: map[string]any{
		"poll_id": pollID, "new_options": jsonText(options), "voted_option_ids": append([]int{}, votedOptionIDs...),
	}})
	return answer.Options, err
}

// GetPollDetail returns a poll.
func (c *Client) GetPollDetail(ctx context.Context, pollID int) (model.PollDetail, error) {
	if pollID == 0 {
		return model.PollDetail{}, errors.New("zalo: no poll id given")
	}
	return invoke[model.PollDetail](ctx, c, call{service: "group", path: "/api/poll/detail", post: true, params: map[string]any{
		"poll_id": pollID, "imei": c.s.IMEI,
	}})
}

// LockPoll ends a poll: nobody can vote any more.
func (c *Client) LockPoll(ctx context.Context, pollID int) error {
	return c.do(ctx, call{service: "group", path: "/api/poll/end", post: true, params: map[string]any{
		"poll_id": pollID, "imei": c.s.IMEI,
	}})
}

// SharePoll sends a poll to its group again.
func (c *Client) SharePoll(ctx context.Context, pollID int) error {
	return c.do(ctx, call{service: "group", path: "/api/poll/share", post: true, params: map[string]any{
		"poll_id": pollID, "imei": c.s.IMEI,
	}})
}

// VotePoll votes in a poll and returns all answers. No option takes our votes back.
func (c *Client) VotePoll(ctx context.Context, pollID int, optionIDs ...int) ([]model.PollOption, error) {
	answer, err := invoke[pollOptions](ctx, c, call{service: "group", path: "/api/poll/vote", params: map[string]any{
		"poll_id": pollID, "option_ids": append([]int{}, optionIDs...), "imei": c.s.IMEI,
	}})
	return answer.Options, err
}
