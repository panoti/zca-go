package api

import (
	"cmp"
	"context"

	"github.com/panoti/zca-go/model"
)

// GiphyList is one page of something from Giphy.
type GiphyList[T any] struct {
	DataList []T       `json:"data_list"`
	HasMore  model.Int `json:"has_more"`
}

func giphy[T any](ctx context.Context, c *Client, path string, offset, limit int, params map[string]any) (GiphyList[T], error) {
	params["offset"], params["limit"] = offset, cmp.Or(limit, 10)
	return invoke[GiphyList[T]](ctx, c, call{service: "sticker", path: "/api/message/giphy/" + path, params: params})
}

// GetGiphyCategories returns the groups of GIFs. limit 0 means 10, here and in the calls below.
func (c *Client) GetGiphyCategories(ctx context.Context, offset, limit int) (GiphyList[model.GiphyCategory], error) {
	return giphy[model.GiphyCategory](ctx, c, "cates", offset, limit, map[string]any{})
}

// GetGiphyGifDictionaries returns the words that Zalo uses to find GIFs.
func (c *Client) GetGiphyGifDictionaries(ctx context.Context, offset, limit int) (GiphyList[model.GiphyDictionary], error) {
	return giphy[model.GiphyDictionary](ctx, c, "dicts", offset, limit, map[string]any{"imei": c.s.IMEI})
}

// GetGiphyGifTrending returns the GIFs that many people use now.
func (c *Client) GetGiphyGifTrending(ctx context.Context, offset, limit int) (GiphyList[model.GiphyGif], error) {
	return giphy[model.GiphyGif](ctx, c, "trending", offset, limit, map[string]any{"imei": c.s.IMEI})
}

// SearchGiphyGif finds GIFs by a word.
func (c *Client) SearchGiphyGif(ctx context.Context, keyword string, offset, limit int) (GiphyList[model.GiphyGif], error) {
	return giphy[model.GiphyGif](ctx, c, "search", offset, limit, map[string]any{"keyword": keyword})
}
