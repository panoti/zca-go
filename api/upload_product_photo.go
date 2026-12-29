package api

import (
	"context"
	"strconv"

	"github.com/panoti/zca-go/model"
)

// ProductPhoto is a picture that was uploaded for a quick message or a product.
type ProductPhoto struct {
	NormalURL    string    `json:"normalUrl"`
	PhotoID      model.ID  `json:"photoId"`
	Finished     model.Int `json:"finished"`
	HDURL        string    `json:"hdUrl"`
	ThumbURL     string    `json:"thumbUrl"`
	ClientFileID model.ID  `json:"clientFileId"`
	ChunkID      model.Int `json:"chunkId"`
}

// UploadProductPhoto uploads a picture for a quick message or a product.
func (c *Client) UploadProductPhoto(ctx context.Context, file model.AttachmentSource) (ProductPhoto, error) {
	now := c.s.Now().UnixMilli()
	return invoke[ProductPhoto](ctx, c, call{
		service: "file", path: "/api/product/upload/photo",
		file: chunk("undefined", file.Data), // zca-js sends this name
		params: map[string]any{
			"totalChunk": 1,
			"fileName":   "Base64_Img_Picker_" + strconv.FormatInt(now, 10) + ".jpg",
			"clientId":   c.s.NewClientID(),
			"totalSize":  len(file.Data),
			"imei":       c.s.IMEI,
			"chunkId":    1,
			"toid":       c.s.SendToMeID,
			"featureId":  1,
		},
	})
}
