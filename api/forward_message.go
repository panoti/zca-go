package api

import (
	"context"
	"errors"
	"strconv"

	"github.com/panoti/zca-go/model"
)

// ForwardReference says where a forwarded text comes from.
type ForwardReference struct {
	ID         model.ID `json:"id"`
	TS         int64    `json:"ts"`
	LogSrcType int      `json:"logSrcType"`
	FwLvl      int      `json:"fwLvl"`
}

// ForwardMessageOptions describe a text for several chats.
type ForwardMessageOptions struct {
	Message string
	// TTL is the time in milliseconds after which the message disappears. 0 means never.
	TTL int
	// Reference shows the text as forwarded, if set.
	Reference *ForwardReference
}

// ForwardMessageResponse says for each chat whether it worked.
type ForwardMessageResponse struct {
	Success []struct {
		ClientID model.ID `json:"clientId"`
		MsgID    model.ID `json:"msgId"`
	} `json:"success"`
	Fail []struct {
		ClientID  model.ID `json:"clientId"`
		ErrorCode model.ID `json:"error_code"`
	} `json:"fail"`
}

// ForwardMessage sends a text to several chats at once. They must all be of the same type.
func (c *Client) ForwardMessage(ctx context.Context, options ForwardMessageOptions, threadIDs []model.ID, threadType model.ThreadType) (ForwardMessageResponse, error) {
	if options.Message == "" || len(threadIDs) == 0 {
		return ForwardMessageResponse{}, errors.New("zalo: no text or no chat given")
	}
	info, decoration := map[string]any{"message": options.Message}, any(nil)
	if reference := options.Reference; reference != nil {
		info["reference"] = jsonText(map[string]any{"type": 3, "data": jsonText(reference)})
		source := map[string]any{"st": 1, "ts": reference.TS, "id": reference.ID}
		decoration = map[string]any{"fw": map[string]any{"pmsg": source, "rmsg": source, "fwLvl": reference.FwLvl}}
	}
	params := map[string]any{
		"ttl": options.TTL, "msgType": "1", "totalIds": len(threadIDs), "msgInfo": jsonText(info), "decorLog": jsonText(decoration),
	}
	request := call{service: "file", path: "/api/message/mforward", post: true, params: params}
	list, field := "toIds", "toUid"
	if threadType == model.ThreadGroup {
		request.path, list, field = "/api/group/mforward", "grids", "grid"
	} else {
		params["imei"] = c.s.IMEI
	}
	clientID := strconv.FormatInt(c.s.NewClientID(), 10)
	targets := make([]map[string]any, len(threadIDs))
	for i, id := range threadIDs {
		targets[i] = map[string]any{"clientId": clientID, field: id, "ttl": options.TTL}
	}
	params[list] = targets
	return invoke[ForwardMessageResponse](ctx, c, request)
}
