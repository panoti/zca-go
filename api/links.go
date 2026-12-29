package api

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/panoti/zca-go/model"
)

// Link is what Zalo found behind an address.
type Link struct {
	Thumb string `json:"thumb"`
	Title string `json:"title"`
	Desc  string `json:"desc"`
	Src   string `json:"src"`
	Href  string `json:"href"`
	// Media describes a song or a video, as Zalo wrote it.
	Media      json.RawMessage `json:"media"`
	StreamIcon string          `json:"stream_icon"`
}

// ParseLinkResponse is the answer of ParseLink.
type ParseLinkResponse struct {
	Data      Link                 `json:"data"`
	ErrorMaps map[string]model.Int `json:"error_maps"`
}

// ParseLink returns the preview of a link.
func (c *Client) ParseLink(ctx context.Context, link string) (ParseLinkResponse, error) {
	return invoke[ParseLinkResponse](ctx, c, call{service: "file", path: "/api/message/parselink", params: map[string]any{
		"link": link, "version": 1, "imei": c.s.IMEI,
	}})
}

// SendLinkOptions describe a link to send. If Msg does not contain the link, it is added at its end.
type SendLinkOptions struct {
	Msg  string
	Link string
	// TTL is the time in milliseconds after which the message disappears. 0 means never.
	TTL int
}

// SendLink sends a link with its preview to a chat.
func (c *Client) SendLink(ctx context.Context, options SendLinkOptions, threadID model.ID, threadType model.ThreadType) (SendMessageResult, error) {
	preview, err := c.ParseLink(ctx, options.Link)
	if err != nil {
		return SendMessageResult{}, err
	}
	text := options.Msg
	if strings.TrimSpace(text) == "" {
		text = options.Link
	} else if !strings.Contains(text, options.Link) {
		text += " " + options.Link
	}
	params := map[string]any{
		"msg":      text,
		"href":     preview.Data.Href,
		"src":      preview.Data.Src,
		"title":    preview.Data.Title,
		"desc":     preview.Data.Desc,
		"thumb":    preview.Data.Thumb,
		"type":     2,
		"ttl":      options.TTL,
		"clientId": c.s.NewClientID(),
	}
	if len(preview.Data.Media) > 0 {
		params["media"] = string(preview.Data.Media)
	}
	request := call{service: "chat", path: "/api/message/link", post: true, query: map[string]string{"nretry": "0"}, params: params}
	if threadType == model.ThreadGroup {
		request.service, request.path = "group", "/api/group/sendlink"
		params["grid"], params["imei"] = threadID, c.s.IMEI
	} else {
		params["toId"], params["mentionInfo"] = threadID, ""
	}
	return invoke[SendMessageResult](ctx, c, request)
}

// ScanURL says whether Zalo takes an address for safe.
func (c *Client) ScanURL(ctx context.Context, url string) (isSafe bool, err error) {
	answer, err := invoke[struct {
		IsSafe model.Int `json:"isSafe"`
	}](ctx, c, call{service: "file", path: "/api/message/scanurl", post: true, params: map[string]any{"url": url}})
	return answer.IsSafe != 0, err
}
