package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/panoti/zca-go/internal/wire"
	"github.com/panoti/zca-go/model"
)

// SendMessageResult is a message that was sent.
type SendMessageResult struct {
	MsgID model.ID `json:"msgId"`
}

// SendMessageResponse is the answer of SendMessage. Message is nil if there was no text of its own.
type SendMessageResponse struct {
	Message *SendMessageResult
	// Attachments are the messages with the files: first all others, then the GIFs.
	Attachments []SendMessageResult
}

// SendMessage sends a text, files or both to a person or a group. The message also comes back through Listen, sometimes
// before SendMessage returns. If an error comes after a part was sent, the response has that part.
func (c *Client) SendMessage(ctx context.Context, content model.MessageContent, threadID model.ID, threadType model.ThreadType) (SendMessageResponse, error) {
	var response SendMessageResponse
	files := content.Attachments
	if content.Msg == "" && len(files) == 0 {
		return response, errors.New("zalo: the message has no text and no file")
	}
	if threadID == "" {
		return response, errors.New("zalo: no chat id given")
	}
	if err := c.checkFileCount(len(files)); err != nil {
		return response, err
	}
	isCaption := len(files) == 1 && isPicture(extension(files[0].Name)) && content.Quote == nil
	if content.Msg != "" && !isCaption {
		request, err := c.buildText(content, threadID, threadType)
		if err != nil {
			return response, err
		}
		result, err := invoke[SendMessageResult](ctx, c, request)
		if err != nil {
			return response, err
		}
		response.Message = &result
		content.Msg, content.Mentions = "", nil
	}
	if len(files) == 0 {
		return response, nil
	}
	requests, err := c.buildAttachments(ctx, content, threadID, threadType)
	if err != nil {
		return response, err
	}
	for _, request := range requests {
		result, err := invoke[SendMessageResult](ctx, c, request)
		if err != nil {
			return response, err
		}
		response.Attachments = append(response.Attachments, result)
	}
	return response, nil
}

func (c *Client) buildText(content model.MessageContent, threadID model.ID, threadType model.ThreadType) (call, error) {
	isGroup := threadType == model.ThreadGroup
	mentions, err := buildMentions(content, isGroup)
	if err != nil {
		return call{}, err
	}
	params := map[string]any{"message": content.Msg, "clientId": c.s.NewClientID(), "ttl": content.TTL}
	request := call{service: "chat", path: "/api/message/sms", post: true, query: map[string]string{"nretry": "0"}, params: params}
	if isGroup {
		request.service, request.path = "group", "/api/group/sendmsg"
		params["grid"], params["visibility"] = threadID, 0
	} else {
		params["toid"], params["imei"] = threadID, c.s.IMEI
	}
	if mentions != "" {
		request.path = "/api/group/mention"
		params["mentionInfo"] = mentions
	}
	if content.Quote != nil {
		request.path = request.path[:strings.LastIndex(request.path, "/")] + "/quote"
		if err := addQuote(params, content.Quote, isGroup); err != nil {
			return call{}, err
		}
	}
	if len(content.Styles) > 0 {
		styles, err := buildStyles(content.Styles)
		if err != nil {
			return call{}, err
		}
		params["textProperties"] = styles
	}
	addUrgency(params, content.Urgency)
	return request, nil
}

func addUrgency(params map[string]any, urgency model.Urgency) {
	if urgency == model.UrgencyImportant || urgency == model.UrgencyUrgent {
		params["metaData"] = map[string]any{"urgency": urgency}
	}
}

// buildMentions returns the mentions as JSON, or nothing if there are none that count.
func buildMentions(content model.MessageContent, isGroup bool) (string, error) {
	if !isGroup {
		return "", nil
	}
	type mention struct {
		Pos  int      `json:"pos"`
		UID  model.ID `json:"uid"`
		Len  int      `json:"len"`
		Type int      `json:"type"`
	}
	var used []mention
	total := 0
	for _, m := range content.Mentions {
		if m.Pos < 0 || m.UID == "" || m.Len <= 0 {
			continue
		}
		each := mention{Pos: m.Pos, UID: m.UID, Len: m.Len}
		if m.UID == model.MentionAll {
			each.Type = 1
		}
		used = append(used, each)
		total += m.Len
	}
	if total > model.CountUTF16(content.Msg) {
		return "", errors.New("zalo: the mentions are longer than the message")
	}
	if len(used) == 0 {
		return "", nil
	}
	text, err := wire.EncodeJSON(used)
	return string(text), err
}

func buildStyles(styles []model.Style) (string, error) {
	type style struct {
		Start int    `json:"start"`
		Len   int    `json:"len"`
		St    string `json:"st"`
	}
	list := make([]style, len(styles))
	for i, s := range styles {
		list[i] = style{Start: s.Start, Len: s.Len, St: string(s.St)}
		if s.St == model.StyleIndent {
			list[i].St = fmt.Sprintf("ind_%d0", max(s.IndentSize, 1))
		}
	}
	text, err := wire.EncodeJSON(map[string]any{"styles": list, "ver": 0})
	return string(text), err
}

func addQuote(params map[string]any, quote *model.Quote, isGroup bool) error {
	if quote.MsgType == "group.poll" || quote.MsgType == "webchat" && !quote.Content.IsText() {
		return fmt.Errorf("zalo: a message of type %s can't be replied to", quote.MsgType)
	}
	text := quote.Content.Text
	attach := any(quote.PropertyExt)
	hasAttach := quote.PropertyExt != nil
	if !quote.Content.IsText() {
		text, attach, hasAttach = describeQuoted(quote)
	}
	params["qmsgOwner"] = quote.UIDFrom
	params["qmsgId"] = quote.MsgID
	params["qmsgCliId"] = quote.CliMsgID
	params["qmsgType"] = wire.ClientMessageType(quote.MsgType)
	params["qmsgTs"] = quote.TS
	params["qmsg"] = text
	params["qmsgTTL"] = quote.TTL
	if isGroup && hasAttach {
		encoded, err := wire.EncodeJSON(attach)
		if err != nil {
			return err
		}
		params["qmsgAttach"] = string(encoded)
	}
	return nil
}

// describeQuoted returns the text and the attachment of a quoted message that is not a plain text.
func describeQuoted(quote *model.Quote) (text string, attach any, hasAttach bool) {
	if quote.MsgType == "chat.todo" {
		content, _ := quote.Content.Attachment()
		var task struct {
			Item struct {
				Content string `json:"content"`
			} `json:"item"`
		}
		_ = json.Unmarshal([]byte(content.Params), &task)
		return task.Item.Content, map[string]any{"properties": map[string]any{
			"color": 0, "size": 0, "type": 0, "subType": 0, "ext": `{"shouldParseLinkOrContact":0}`,
		}}, true
	}
	fields := map[string]json.RawMessage{}
	_ = json.Unmarshal(quote.Content.Object, &fields)
	for name, from := range map[string]string{"thumbUrl": "thumb", "oriUrl": "href", "normalUrl": "href"} {
		if value, ok := fields[from]; ok {
			fields[name] = value
		}
	}
	return "", fields, true
}
