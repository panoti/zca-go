package api

import (
	"context"
	"fmt"
	"strconv"

	"github.com/panoti/zca-go/model"
)

// CustomReaction is a reaction that model.ReactionIcon does not have.
type CustomReaction struct {
	RType  int
	Source int
	Icon   string
}

// AddReaction reacts to a message. model.ReactionNone takes our reactions back.
func (c *Client) AddReaction(ctx context.Context, icon model.ReactionIcon, message model.MessageRef, threadID model.ID, threadType model.ThreadType) (msgIDs []model.ID, err error) {
	return c.AddCustomReaction(ctx, CustomReaction{RType: icon.Type(), Source: 6, Icon: string(icon)}, message, threadID, threadType)
}

// AddCustomReaction reacts to a message with any reaction.
func (c *Client) AddCustomReaction(ctx context.Context, reaction CustomReaction, message model.MessageRef, threadID model.ID, threadType model.ThreadType) (msgIDs []model.ID, err error) {
	target := map[string]any{"msgType": 1}
	for name, id := range map[string]model.ID{"gMsgID": message.MsgID, "cMsgID": message.CliMsgID} {
		number, err := strconv.ParseInt(string(id), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("zalo: %q is not a message id", id)
		}
		target[name] = number
	}
	params := map[string]any{"react_list": []any{map[string]any{
		"message": jsonText(map[string]any{
			"rMsg": []any{target}, "rIcon": reaction.Icon, "rType": reaction.RType, "source": reaction.Source,
		}),
		"clientId": c.s.NewClientID(),
	}}}
	request := call{service: "reaction", path: "/api/message/reaction", post: true, params: params}
	if threadType == model.ThreadGroup {
		request.path = "/api/group/reaction"
		params["grid"], params["imei"] = threadID, c.s.IMEI
	} else {
		params["toid"] = threadID
	}
	answer, err := invoke[struct {
		MsgIDs unpacked[[]model.ID] `json:"msgIds"`
	}](ctx, c, request)
	return answer.MsgIDs.value, err
}
