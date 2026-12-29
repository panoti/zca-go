package api

import (
	"cmp"
	"context"

	"github.com/panoti/zca-go/model"
)

// ReminderOptions describe a reminder.
type ReminderOptions struct {
	Title string
	// Emoji is shown next to the title. Empty means a clock for a new reminder, and none for a changed one.
	Emoji string
	// StartTime is when it rings, in milliseconds. 0 means now.
	StartTime int64
	Repeat    model.ReminderRepeatMode
}

// CreateReminder makes a reminder in a chat.
func (c *Client) CreateReminder(ctx context.Context, options ReminderOptions, threadID model.ID, threadType model.ThreadType) (model.Reminder, error) {
	data := map[string]any{
		"type":      0,
		"color":     reminderColor,
		"emoji":     cmp.Or(options.Emoji, "⏰"),
		"startTime": cmp.Or(options.StartTime, c.s.Now().UnixMilli()),
		"duration":  -1,
		"repeat":    options.Repeat,
		"src":       1,
	}
	title := map[string]string{"title": options.Title}
	if threadType == model.ThreadGroup {
		data["grid"], data["params"], data["imei"], data["pinAct"] = threadID, jsonText(title), c.s.IMEI, 0
		return c.sendReminder(ctx, "/api/board/topic/createv2", data)
	}
	data["toUid"], data["params"], data["needPin"], data["creatorUid"] = threadID, title, false, c.s.UID
	return c.sendReminder(ctx, "/api/board/oneone/create", map[string]any{"objectData": jsonText(data), "imei": c.s.IMEI})
}

// EditReminder changes a reminder. All of options is written.
func (c *Client) EditReminder(ctx context.Context, reminderID model.ID, options ReminderOptions, threadID model.ID, threadType model.ThreadType) (model.Reminder, error) {
	data := map[string]any{
		"type":      0,
		"color":     noteColor,
		"emoji":     options.Emoji,
		"startTime": cmp.Or(options.StartTime, c.s.Now().UnixMilli()),
		"duration":  -1,
		"repeat":    options.Repeat,
	}
	title := map[string]string{"title": options.Title}
	if threadType == model.ThreadGroup {
		data["grid"], data["params"], data["topicId"] = threadID, jsonText(title), reminderID
		data["imei"], data["pinAct"] = c.s.IMEI, 2
		return c.sendReminder(ctx, "/api/board/topic/updatev2", data)
	}
	data["toUid"], data["params"], data["needPin"], data["reminderId"] = threadID, title, false, reminderID
	return c.sendReminder(ctx, "/api/board/oneone/update", map[string]any{"objectData": jsonText(data)})
}

func (c *Client) sendReminder(ctx context.Context, path string, params any) (model.Reminder, error) {
	return invoke[model.Reminder](ctx, c, call{service: "group_board", path: path, post: true, params: params})
}

// RemoveReminder deletes a reminder.
func (c *Client) RemoveReminder(ctx context.Context, reminderID, threadID model.ID, threadType model.ThreadType) error {
	request := call{service: "group_board", path: "/api/board/oneone/remove", post: true, params: map[string]any{
		"uid": threadID, "reminderId": reminderID,
	}}
	if threadType == model.ThreadGroup {
		request.path = "/api/board/topic/remove"
		request.params = map[string]any{"grid": threadID, "topicId": reminderID, "imei": c.s.IMEI}
	}
	return c.do(ctx, request)
}

// GetReminder returns a reminder of a group.
func (c *Client) GetReminder(ctx context.Context, reminderID model.ID) (model.Reminder, error) {
	return invoke[model.Reminder](ctx, c, call{service: "group_board", path: "/api/board/topic/getReminder", params: map[string]any{
		"eventId": reminderID, "imei": c.s.IMEI,
	}})
}

// ReminderResponses are the members who will come and those who won't.
type ReminderResponses struct {
	RejectMember []model.ID `json:"rejectMember"`
	AcceptMember []model.ID `json:"acceptMember"`
}

// GetReminderResponses returns who answered a reminder of a group.
func (c *Client) GetReminderResponses(ctx context.Context, reminderID model.ID) (ReminderResponses, error) {
	return invoke[ReminderResponses](ctx, c, call{
		service: "group_board", path: "/api/board/topic/listResponseEvent", params: map[string]any{"eventId": reminderID},
	})
}

// GetListReminder returns the reminders of a chat. count 0 means 20, the first page is 1 (or 0).
func (c *Client) GetListReminder(ctx context.Context, threadID model.ID, threadType model.ThreadType, page, count int) ([]model.Reminder, error) {
	data := map[string]any{"board_type": 1, "page": cmp.Or(page, 1), "count": cmp.Or(count, 20), "last_id": 0, "last_type": 0}
	request := call{service: "group_board", path: "/api/board/oneone/list"}
	if threadType == model.ThreadGroup {
		request.path = "/api/board/listReminder"
		data["group_id"] = threadID
		request.params = map[string]any{"objectData": jsonText(data), "imei": c.s.IMEI}
	} else {
		data["uid"] = threadID
		request.params = map[string]any{"objectData": jsonText(data)}
	}
	return invoke[[]model.Reminder](ctx, c, request)
}
