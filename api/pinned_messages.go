package api

import (
	"context"
	"errors"

	"github.com/panoti/zca-go/errs"
	"github.com/panoti/zca-go/model"
)

const (
	// CodePinsChanged is the error code when the version doesn't fit any more: read the list and try again.
	CodePinsChanged = 183
	// CodeNotFriends is the error code when something needs the other person to be a friend.
	CodeNotFriends = -20017

	// codeUpToDate is the answer when the version named is the newest one.
	codeUpToDate = 265

	pinnedMessageColor model.Color = -16777216
)

// PinnedMessages is what is pinned to the top of a chat.
type PinnedMessages struct {
	// Items are messages, notes, polls and reminders, the top one first.
	Items []model.GroupTopic
	// Version belongs into the next change.
	Version model.Int
	// Limit is how many there can be. It is 0 for a chat with one person, since Zalo doesn't say it there.
	Limit model.Int
}

// GetPinnedMessages returns what is pinned to the top of a chat, for everybody in it.
func (c *Client) GetPinnedMessages(ctx context.Context, threadID model.ID, threadType model.ThreadType) (PinnedMessages, error) {
	list, err := c.getPinnedMessages(ctx, threadID, threadType)
	if refused, ok := errors.AsType[*errs.APIError](err); ok && refused.Code == codeUpToDate {
		return PinnedMessages{}, nil // version 0 is up to date where nothing was ever pinned
	}
	return list, err
}

func (c *Client) getPinnedMessages(ctx context.Context, threadID model.ID, threadType model.ThreadType) (PinnedMessages, error) {
	if threadType == model.ThreadGroup {
		answer, err := invoke[struct {
			Items        []model.GroupTopic `json:"items"`
			BoardVersion model.Int          `json:"boardVersion"`
			PinLimit     model.Int          `json:"pinLimit"`
		}](ctx, c, call{service: "group_board", path: "/api/board/pin/list", params: map[string]any{
			"groupId": threadID, "boardVersion": 0, "imei": c.s.IMEI,
		}})
		return PinnedMessages{Items: answer.Items, Version: answer.BoardVersion, Limit: answer.PinLimit}, err
	}
	answer, err := invoke[struct {
		Data    []model.GroupTopic `json:"data"`
		Version model.Int          `json:"version"`
	}](ctx, c, call{service: "friend_board", path: "/api/friendboard/list", params: map[string]any{
		"conversationId": threadID, "version": 0,
	}})
	return PinnedMessages{Items: answer.Data, Version: answer.Version}, err
}

// PinMessage pins a message to the top of a chat, for everybody in it. version is that of GetPinnedMessages.
func (c *Client) PinMessage(ctx context.Context, message model.PinnedContent, version model.Int, threadID model.ID, threadType model.ThreadType) error {
	topic := map[string]any{
		"type": model.GroupTopicMessage, "color": pinnedMessageColor, "emoji": "📌", "startTime": -1, "duration": -1,
		"params": jsonText(message), "pinAct": 1,
	}
	if threadType == model.ThreadGroup {
		topic["grid"], topic["repeat"], topic["src"], topic["imei"] = threadID, 0, -1, c.s.IMEI
		return c.do(ctx, call{service: "group_board", path: "/api/board/topic/createv2", post: true, params: topic})
	}
	topic["src"] = -1
	return c.do(ctx, call{service: "friend_board", path: "/api/friendboard/create", params: map[string]any{
		"conversationId": threadID, "topic": topic, "version": version, "lang": c.s.Language,
	}})
}

// UnpinMessage takes something away from the top of a chat, for everybody in it. version is that of GetPinnedMessages.
func (c *Client) UnpinMessage(ctx context.Context, item model.PinnedTopicRef, version model.Int, threadID model.ID, threadType model.ThreadType) error {
	if threadType == model.ThreadGroup {
		return c.do(ctx, call{service: "group_board", path: "/api/board/unpinv2", params: map[string]any{
			"grid": threadID, "imei": c.s.IMEI, "topic": item, "boardVersion": version,
		}})
	}
	return c.do(ctx, call{service: "friend_board", path: "/api/friendboard/multi_unpin", params: map[string]any{
		"conversationId": threadID, "topics": []model.PinnedTopicRef{item}, "version": version, "lang": c.s.Language,
	}})
}
