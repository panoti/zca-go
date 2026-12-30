package api

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/panoti/zca-go/internal/session"
	"github.com/panoti/zca-go/model"
)

// GetStickers returns the ids of the stickers that fit a word.
func (c *Client) GetStickers(ctx context.Context, keyword string) ([]int, error) {
	if keyword == "" {
		return nil, errors.New("zalo: no word given")
	}
	answer, err := invoke[struct {
		SuggSticker []model.StickerBasic `json:"sugg_sticker"`
	}](ctx, c, call{service: "sticker", path: "/api/message/sticker/suggest/stickers", params: map[string]any{
		"keyword": keyword, "gif": 1, "guggy": 0, "imei": c.s.IMEI,
	}})
	ids := make([]int, len(answer.SuggSticker))
	for i, sticker := range answer.SuggSticker {
		ids[i] = int(sticker.StickerID)
	}
	return ids, err
}

// GetStickersDetail returns stickers with their pictures, with one request for each. Stickers that Zalo refuses are left
// out; if it refuses all of them, the error says why.
func (c *Client) GetStickersDetail(ctx context.Context, stickerIDs ...int) ([]model.StickerDetail, error) {
	if len(stickerIDs) == 0 {
		return nil, errors.New("zalo: no sticker id given")
	}
	var stickers []model.StickerDetail
	var problem error
	for _, id := range stickerIDs {
		sticker, err := invoke[model.StickerDetail](ctx, c, call{
			service: "sticker", path: "/api/message/sticker/sticker_detail", params: map[string]any{"sid": id},
		})
		if err != nil {
			problem = err
			continue
		}
		stickers = append(stickers, sticker)
	}
	if len(stickers) > 0 && ctx.Err() == nil {
		problem = nil
	}
	return stickers, problem
}

// StickerCategories says where the list of all sets of stickers is.
type StickerCategories struct {
	DataURL   string            `json:"dataUrl"`
	CS        string            `json:"cs"`
	ExCateIDs []model.Int       `json:"exCateIds"`
	Data      []json.RawMessage `json:"data"`
}

// GetStickerCategories returns the address of the list of all sets of stickers.
func (c *Client) GetStickerCategories(ctx context.Context) (StickerCategories, error) {
	return invoke[StickerCategories](ctx, c, call{
		service: "sticker", path: "/api/message/sticker/category/list/v2", params: map[string]any{},
	})
}

// InstalledStickers are the sets of stickers that the account has in its picker.
type InstalledStickers struct {
	// CategoryIDs are the sets in the order of the picker.
	CategoryIDs []model.Int `json:"sticker_cates"`
	Version     model.Int   `json:"version"`
	// ExpiredTime is how many seconds Zalo Web keeps the list.
	ExpiredTime model.Int `json:"expired_time"`
}

// GetInstalledStickers returns the sets of stickers that the account has in its picker. zca-js doesn't have this call.
// Listen reports a *model.StickersChanged when the list changes.
func (c *Client) GetInstalledStickers(ctx context.Context) (InstalledStickers, error) {
	return invoke[InstalledStickers](ctx, c, call{
		service: "sticker", path: "/api/message/sticker/personalized/list", params: map[string]any{"imei": c.s.IMEI},
	})
}

// GetStickerStore returns all sets of stickers that Zalo offers, without those it leaves out itself. It downloads the
// list that GetStickerCategories names, so keep the result for a while. zca-js doesn't have this call.
func (c *Client) GetStickerStore(ctx context.Context) ([]model.StickerCategoryInfo, error) {
	where, err := c.GetStickerCategories(ctx)
	if err != nil {
		return nil, err
	}
	// Zalo names it without https, but has it with https too.
	address, found := strings.CutPrefix(where.DataURL, "http://")
	if !found {
		address, found = strings.CutPrefix(where.DataURL, "https://")
	}
	if !found {
		return nil, errors.New("zalo: Zalo gave no address for the list of stickers")
	}
	answer, err := c.s.Do(ctx, session.Request{Method: http.MethodGet, URL: "https://" + address, Bare: true})
	if err != nil {
		return nil, err
	}
	if err := answer.Check(); err != nil {
		return nil, err
	}
	var sets []model.StickerCategoryInfo
	if err := answer.Decode(&sets); err != nil {
		return nil, err
	}
	return slices.DeleteFunc(sets, func(set model.StickerCategoryInfo) bool { return slices.Contains(where.ExCateIDs, set.ID) }), nil
}

// GetStickerCategoryDetail returns the stickers of a set.
func (c *Client) GetStickerCategoryDetail(ctx context.Context, categoryID int) ([]model.StickerDetail, error) {
	return invoke[[]model.StickerDetail](ctx, c, call{
		service: "sticker", path: "/api/message/sticker/category/sticker_detail", params: map[string]any{"cid": categoryID},
	})
}

// GetStickerCategoryInfo returns a set of stickers without the stickers.
func (c *Client) GetStickerCategoryInfo(ctx context.Context, categoryID int) (model.StickerCategoryInfo, error) {
	return invoke[model.StickerCategoryInfo](ctx, c, call{
		service: "sticker", path: "/api/message/sticker/category/detail", params: map[string]any{"cid": categoryID},
	})
}

// StickerKeywords are words that Zalo has stickers for.
type StickerKeywords struct {
	Keywords    []string        `json:"keywords"`
	ExpiredTime model.Timestamp `json:"expired_time"`
	WordSearch  model.Int       `json:"word_search"`
}

// GetStickerSuggestedKeywords returns words that Zalo has stickers for.
func (c *Client) GetStickerSuggestedKeywords(ctx context.Context) (StickerKeywords, error) {
	return invoke[StickerKeywords](ctx, c, call{
		service: "sticker", path: "/api/message/sticker/suggest/keywords", params: map[string]any{"imei": c.s.IMEI},
	})
}

// SearchSticker finds stickers by a word. limit 0 means 50.
func (c *Client) SearchSticker(ctx context.Context, keyword string, limit int) ([]model.StickerBasic, error) {
	return invoke[[]model.StickerBasic](ctx, c, call{service: "sticker", path: "/api/message/sticker/search", params: map[string]any{
		"keyword": keyword, "limit": cmp.Or(limit, 50), "srcType": 0, "imei": c.s.IMEI,
	}})
}

// SendSticker sends a sticker to a chat. The three numbers are those of GetStickersDetail or SearchSticker.
func (c *Client) SendSticker(ctx context.Context, stickerID, categoryID, stickerType int, threadID model.ID, threadType model.ThreadType) (SendMessageResult, error) {
	if threadID == "" || stickerID == 0 || stickerType == 0 {
		return SendMessageResult{}, errors.New("zalo: no chat id, sticker id or sticker type given")
	}
	params := map[string]any{
		"stickerId": stickerID,
		"cateId":    categoryID,
		"type":      stickerType,
		"clientId":  c.s.NewClientID(),
		"imei":      c.s.IMEI,
		"zsource":   101,
	}
	request := call{service: "chat", path: "/api/message/sticker", post: true, query: map[string]string{"nretry": "0"}, params: params}
	if threadType == model.ThreadGroup {
		request.service, request.path, params["grid"] = "group", "/api/group/sticker", threadID
	} else {
		params["toid"] = threadID
	}
	return invoke[SendMessageResult](ctx, c, request)
}
