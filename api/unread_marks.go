package api

import (
	"context"
	"strconv"

	"github.com/panoti/zca-go/model"
)

type unreadMarkAnswer struct {
	Data unpacked[struct {
		UpdateID model.ID `json:"updateId"`
	}] `json:"data"`
}

// AddUnreadMark marks a chat as unread. It returns the id of the change.
func (c *Client) AddUnreadMark(ctx context.Context, threadID model.ID, threadType model.ThreadType) (updateID model.ID, err error) {
	now := c.s.Now().UnixMilli()
	mark := []map[string]any{{"id": threadID, "cliMsgId": strconv.FormatInt(now, 10), "fromUid": "0", "ts": now}}
	param := map[string]any{"convsUser": mark, "convsGroup": []any{}, "imei": c.s.IMEI}
	if threadType == model.ThreadGroup {
		param["convsUser"], param["convsGroup"] = []any{}, mark
	}
	answer, err := invoke[unreadMarkAnswer](ctx, c, call{
		service: "conversation", path: "/api/conv/addUnreadMark", post: true, params: map[string]any{"param": jsonText(param)},
	})
	return answer.Data.value.UpdateID, err
}

// RemoveUnreadMark takes the unread mark of a chat away. It returns the id of the change.
func (c *Client) RemoveUnreadMark(ctx context.Context, threadID model.ID, threadType model.ThreadType) (updateID model.ID, err error) {
	ids, data := []model.ID{threadID}, []map[string]any{{"id": threadID, "ts": c.s.Now().UnixMilli()}}
	param := map[string]any{"convsUser": ids, "convsGroup": []any{}, "convsUserData": data, "convsGroupData": []any{}}
	if threadType == model.ThreadGroup {
		param = map[string]any{"convsUser": []any{}, "convsGroup": ids, "convsUserData": []any{}, "convsGroupData": data}
	}
	answer, err := invoke[unreadMarkAnswer](ctx, c, call{
		service: "conversation", path: "/api/conv/removeUnreadMark", post: true, params: map[string]any{"param": jsonText(param)},
	})
	return answer.Data.value.UpdateID, err
}

// UnreadMark is a chat that was marked as unread.
type UnreadMark struct {
	ID       model.ID        `json:"id"`
	CliMsgID model.ID        `json:"cliMsgId"`
	FromUID  model.ID        `json:"fromUid"`
	TS       model.Timestamp `json:"ts"`
}

// UnreadMarks are the chats that were marked as unread.
type UnreadMarks struct {
	ConvsGroup []UnreadMark `json:"convsGroup"`
	ConvsUser  []UnreadMark `json:"convsUser"`
}

// GetUnreadMark returns the chats that were marked as unread.
func (c *Client) GetUnreadMark(ctx context.Context) (UnreadMarks, error) {
	answer, err := invoke[struct {
		Data unpacked[UnreadMarks] `json:"data"`
	}](ctx, c, call{service: "conversation", path: "/api/conv/getUnreadMark", params: map[string]any{}})
	return answer.Data.value, err
}
