package api

import (
	"cmp"
	"context"

	"github.com/panoti/zca-go/model"
)

const (
	noteColor     model.Color = -16777216
	reminderColor model.Color = -16245706
)

// CreateNote puts a note on the board of a group. pin also pins it to the top of the chat.
func (c *Client) CreateNote(ctx context.Context, title string, pin bool, groupID model.ID) (model.GroupTopic, error) {
	return invoke[model.GroupTopic](ctx, c, call{service: "group_board", path: "/api/board/topic/createv2", post: true, params: map[string]any{
		"grid":      groupID,
		"type":      0,
		"color":     noteColor,
		"emoji":     "",
		"startTime": -1,
		"duration":  -1,
		"params":    jsonText(map[string]string{"title": title}),
		"repeat":    0,
		"src":       1,
		"imei":      c.s.IMEI,
		"pinAct":    oneIf(pin),
	}})
}

// EditNote changes a note. pin also pins it to the top of the chat.
func (c *Client) EditNote(ctx context.Context, topicID model.ID, title string, pin bool, groupID model.ID) (model.GroupTopic, error) {
	return invoke[model.GroupTopic](ctx, c, call{service: "group_board", path: "/api/board/topic/updatev2", post: true, params: map[string]any{
		"grid":      groupID,
		"type":      0,
		"color":     noteColor,
		"emoji":     "",
		"startTime": -1,
		"duration":  -1,
		"params":    jsonText(map[string]string{"title": title}),
		"topicId":   topicID,
		"repeat":    0,
		"imei":      c.s.IMEI,
		"pinAct":    2 - oneIf(pin),
	}})
}

// Board is one page of a group's board.
type Board struct {
	Items []model.BoardItem `json:"items"`
	Count model.Int         `json:"count"`
}

// GetListBoard returns the notes, polls and pinned messages of a group. count 0 means 20, the first page is 1 (or 0).
func (c *Client) GetListBoard(ctx context.Context, groupID model.ID, page, count int) (Board, error) {
	return invoke[Board](ctx, c, call{service: "group_board", path: "/api/board/list", params: map[string]any{
		"group_id":   groupID,
		"board_type": 0,
		"page":       cmp.Or(page, 1),
		"count":      cmp.Or(count, 20),
		"last_id":    0,
		"last_type":  0,
		"imei":       c.s.IMEI,
	}})
}
