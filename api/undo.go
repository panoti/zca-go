package api

import (
	"context"
	"errors"
	"strconv"

	"github.com/panoti/zca-go/model"
)

// Undo recalls one of our messages for everyone.
func (c *Client) Undo(ctx context.Context, message model.MessageRef, threadID model.ID, threadType model.ThreadType) error {
	params := map[string]any{"msgId": message.MsgID, "clientId": c.s.NewClientID(), "cliMsgIdUndo": message.CliMsgID}
	request := call{service: "chat", path: "/api/message/undo", post: true, params: params}
	if threadType == model.ThreadGroup {
		request.service, request.path = "group", "/api/group/undomsg"
		params["grid"], params["visibility"], params["imei"] = threadID, 0, c.s.IMEI
	} else {
		params["toid"] = threadID
	}
	return c.do(ctx, request)
}

// DeleteMessage deletes a message for us only, or for everyone. The second works only in groups, for messages of others,
// if we are the owner or a deputy. For our own messages use Undo.
func (c *Client) DeleteMessage(ctx context.Context, message model.MessageRef, onlyMe bool, threadID model.ID, threadType model.ThreadType) error {
	if !onlyMe && message.UIDFrom == c.s.UID {
		return errors.New("zalo: use Undo to delete an own message for everyone")
	}
	isGroup := threadType == model.ThreadGroup
	if !onlyMe && !isGroup {
		return errors.New("zalo: a message of another person can't be deleted for everyone")
	}
	params := map[string]any{
		"cliMsgId": c.s.NewClientID(),
		"msgs": []any{map[string]any{
			"cliMsgId": message.CliMsgID, "globalMsgId": message.MsgID, "ownerId": message.UIDFrom, "destId": threadID,
		}},
		"onlyMe": oneIf(onlyMe),
	}
	request := call{service: "chat", path: "/api/message/delete", post: true, params: params}
	if isGroup {
		request.service, request.path, params["grid"] = "group", "/api/group/deletemsg", threadID
	} else {
		params["toid"], params["imei"] = threadID, c.s.IMEI
	}
	return c.do(ctx, request)
}

// DeleteChat deletes the messages of a chat for us, up to lastMessage.
func (c *Client) DeleteChat(ctx context.Context, lastMessage model.MessageRef, threadID model.ID, threadType model.ThreadType) error {
	params := map[string]any{
		"cliMsgId": strconv.FormatInt(c.s.NewClientID(), 10),
		"conver": map[string]any{
			"ownerId": lastMessage.UIDFrom, "cliMsgId": lastMessage.CliMsgID, "globalMsgId": lastMessage.MsgID,
		},
		"onlyMe": 1,
		"imei":   c.s.IMEI,
	}
	request := call{service: "chat", path: "/api/message/deleteconver", post: true, query: map[string]string{"nretry": "0"}, params: params}
	if threadType == model.ThreadGroup {
		request.service, request.path, params["grid"] = "group", "/api/group/deleteconver", threadID
	} else {
		params["toid"] = threadID
	}
	return c.do(ctx, request)
}
