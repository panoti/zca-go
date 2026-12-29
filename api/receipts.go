package api

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"github.com/panoti/zca-go/model"
)

// maxReceipts is how many messages fit into one receipt.
const maxReceipts = 50

// SendDeliveredEvent tells Zalo that messages have arrived here, at most 50 of one chat. seen says that they were read
// too.
func (c *Client) SendDeliveredEvent(ctx context.Context, seen bool, messages []model.MessageRef, threadType model.ThreadType) error {
	info := map[string]any{"seen": oneIf(seen)}
	request := call{service: "chat", path: "/api/message/deliveredv2", post: true}
	if threadType == model.ThreadGroup {
		request.service, request.path = "group", "/api/group/deliveredv2"
		if len(messages) > 0 {
			info["grid"] = messages[0].IDTo
		}
	}
	return c.sendReceipt(ctx, request, info, messages, threadType, false)
}

// SendSeenEvent tells the others that we read messages, at most 50 of one chat.
func (c *Client) SendSeenEvent(ctx context.Context, messages []model.MessageRef, threadType model.ThreadType) error {
	info := map[string]any{}
	request := call{service: "chat", path: "/api/message/seenv2", post: true, query: map[string]string{"nretry": "0"}}
	if threadType == model.ThreadGroup {
		request.service, request.path = "group", "/api/group/seenv2"
	}
	if len(messages) > 0 {
		if threadType == model.ThreadGroup {
			info["grid"] = messages[0].IDTo
		} else {
			info["senderId"] = messages[0].UIDFrom
		}
	}
	return c.sendReceipt(ctx, request, info, messages, threadType, true)
}

func (c *Client) sendReceipt(ctx context.Context, request call, info map[string]any, messages []model.MessageRef, threadType model.ThreadType, oneSender bool) error {
	if len(messages) == 0 || len(messages) > maxReceipts {
		return fmt.Errorf("zalo: a receipt is for 1 to %d messages", maxReceipts)
	}
	data := make([]map[string]any, len(messages))
	for i, m := range messages {
		if threadType == model.ThreadGroup && m.IDTo != messages[0].IDTo ||
			threadType == model.ThreadUser && oneSender && m.UIDFrom != messages[0].UIDFrom {
			return errors.New("zalo: the messages of a receipt must be of the same chat")
		}
		data[i] = map[string]any{
			"cmi": m.CliMsgID, "gmi": m.MsgID, "si": m.UIDFrom, "di": m.IDTo, "mt": m.MsgType, "st": 0, "at": 0, "cmd": 0, "ts": 0,
		}
		if m.IDTo == c.s.UID {
			data[i]["di"] = "0"
		}
	}
	info["data"] = data
	params := map[string]any{"msgInfos": jsonText(info)}
	if threadType == model.ThreadGroup {
		params["imei"] = c.s.IMEI
	}
	request.params = params
	return c.do(ctx, request)
}

// SendTypingEvent shows in a chat that we are typing. destType is only for chats with one person; 0 means a normal one.
func (c *Client) SendTypingEvent(ctx context.Context, threadID model.ID, threadType model.ThreadType, destType model.DestType) error {
	if threadID == "" {
		return errors.New("zalo: no chat id given")
	}
	if threadType == model.ThreadGroup {
		return c.do(ctx, call{service: "group", path: "/api/group/typing", post: true, params: map[string]any{
			"grid": threadID, "imei": c.s.IMEI,
		}})
	}
	return c.do(ctx, call{service: "chat", path: "/api/message/typing", post: true, params: map[string]any{
		"toid": threadID, "destType": cmp.Or(destType, model.DestUser), "imei": c.s.IMEI,
	}})
}
