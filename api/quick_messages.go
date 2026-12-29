package api

import (
	"cmp"
	"context"

	"github.com/panoti/zca-go/model"
)

// QuickMessageOptions describe a quick message.
type QuickMessageOptions struct {
	// Keyword is what one types to find it.
	Keyword string
	// Title is the text.
	Title string
	// Media is a picture that goes with it, or nil.
	Media *model.AttachmentSource
}

// QuickMessageResponse is the answer after a quick message was saved.
type QuickMessageResponse struct {
	Item    model.QuickMessage `json:"item"`
	Version model.Int          `json:"version"`
}

// AddQuickMessage saves a quick message. Zalo answers with error 821 if there are too many.
func (c *Client) AddQuickMessage(ctx context.Context, options QuickMessageOptions) (QuickMessageResponse, error) {
	params, err := c.quickMessage(ctx, options)
	if err != nil {
		return QuickMessageResponse{}, err
	}
	params["imei"] = c.s.IMEI
	return invoke[QuickMessageResponse](ctx, c, call{service: "quick_message", path: "/api/quickmessage/create", params: params})
}

// UpdateQuickMessage changes a quick message. All of options is written. Zalo answers with error 212 if it is gone.
func (c *Client) UpdateQuickMessage(ctx context.Context, options QuickMessageOptions, itemID int) (QuickMessageResponse, error) {
	params, err := c.quickMessage(ctx, options)
	if err != nil {
		return QuickMessageResponse{}, err
	}
	params["itemId"] = itemID
	return invoke[QuickMessageResponse](ctx, c, call{service: "quick_message", path: "/api/quickmessage/update", params: params})
}

func (c *Client) quickMessage(ctx context.Context, options QuickMessageOptions) (map[string]any, error) {
	params := map[string]any{
		"keyword": options.Keyword, "message": map[string]string{"title": options.Title, "params": ""}, "type": oneIf(options.Media != nil),
	}
	if options.Media == nil {
		return params, nil
	}
	photo, err := c.UploadProductPhoto(ctx, *options.Media)
	if err != nil {
		return nil, err
	}
	normal := cmp.Or(photo.NormalURL, photo.HDURL)
	params["media"] = map[string]any{"items": []map[string]any{{
		"type":         0,
		"photoId":      photo.PhotoID,
		"title":        "",
		"width":        "",
		"height":       "",
		"previewThumb": photo.ThumbURL,
		"rawUrl":       normal,
		"thumbUrl":     photo.ThumbURL,
		"normalUrl":    normal,
		"hdUrl":        cmp.Or(photo.HDURL, photo.NormalURL),
	}}}
	return params, nil
}

// RemovedQuickMessages is the answer of RemoveQuickMessage.
type RemovedQuickMessages struct {
	ItemIDs []model.Int `json:"itemIds"`
	Version model.Int   `json:"version"`
}

// RemoveQuickMessage deletes quick messages. Zalo answers with error 212 if one is gone already.
func (c *Client) RemoveQuickMessage(ctx context.Context, itemIDs ...int) (RemovedQuickMessages, error) {
	return invoke[RemovedQuickMessages](ctx, c, call{
		service: "quick_message", path: "/api/quickmessage/delete", params: map[string]any{"itemIds": itemIDs},
	})
}

// QuickMessageList are all quick messages.
type QuickMessageList struct {
	Cursor  model.Int            `json:"cursor"`
	Version model.Int            `json:"version"`
	Items   []model.QuickMessage `json:"items"`
}

// GetQuickMessageList returns all quick messages.
func (c *Client) GetQuickMessageList(ctx context.Context) (QuickMessageList, error) {
	return invoke[QuickMessageList](ctx, c, call{service: "quick_message", path: "/api/quickmessage/list", params: map[string]any{
		"version": 0, "lang": 0, "imei": c.s.IMEI,
	}})
}
