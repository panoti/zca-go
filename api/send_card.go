package api

import (
	"context"
	"strconv"

	"github.com/panoti/zca-go/model"
)

// SendCardOptions describe a contact card.
type SendCardOptions struct {
	UserID model.ID
	// PhoneNumber is shown on the card, if set.
	PhoneNumber string
	// TTL is the time in milliseconds after which the message disappears. 0 means never.
	TTL int
}

// SendCard sends the contact card of a person to a chat.
func (c *Client) SendCard(ctx context.Context, options SendCardOptions, threadID model.ID, threadType model.ThreadType) (SendMessageResult, error) {
	codes, err := c.GetQR(ctx, []model.ID{options.UserID})
	if err != nil {
		return SendMessageResult{}, err
	}
	info := map[string]any{"contactUid": options.UserID}
	if code, ok := codes[options.UserID]; ok {
		info["qrCodeUrl"] = code
	}
	if options.PhoneNumber != "" {
		info["phone"] = options.PhoneNumber
	}
	return c.forward(ctx, threadID, threadType, map[string]any{"ttl": options.TTL, "msgType": 6, "msgInfo": jsonText(info)}, false)
}

// forward sends something that is already on Zalo's servers. imeiInGroup says whether groups get our device id too.
func (c *Client) forward(ctx context.Context, threadID model.ID, threadType model.ThreadType, params map[string]any, imeiInGroup bool) (SendMessageResult, error) {
	params["clientId"] = strconv.FormatInt(c.s.NewClientID(), 10)
	request := call{service: "file", path: "/api/message/forward", post: true, params: params}
	if threadType == model.ThreadGroup {
		request.path = "/api/group/forward"
		params["grid"], params["visibility"] = threadID, 0
	} else {
		params["toId"] = threadID
	}
	if threadType != model.ThreadGroup || imeiInGroup {
		params["imei"] = c.s.IMEI
	}
	return invoke[SendMessageResult](ctx, c, request)
}
