package model

import (
	"encoding/json"
)

// StickerDetail is a sticker with its pictures.
type StickerDetail struct {
	ID               Int             `json:"id"`
	CateID           Int             `json:"cateId"`
	Type             Int             `json:"type"`
	Text             string          `json:"text"`
	URI              string          `json:"uri"`
	FKey             Int             `json:"fkey"`
	Status           Int             `json:"status"`
	StickerURL       string          `json:"stickerUrl"`
	StickerSpriteURL string          `json:"stickerSpriteUrl"`
	StickerWebpURL   string          `json:"stickerWebpUrl"`
	TotalFrames      Int             `json:"totalFrames"`
	Duration         Int             `json:"duration"`
	EffectID         Int             `json:"effectId"`
	Checksum         string          `json:"checksum"`
	Ext              Int             `json:"ext"`
	Source           Int             `json:"source"`
	FSS              json.RawMessage `json:"fss"`
	FSSInfo          json.RawMessage `json:"fssInfo"`
	Version          Int             `json:"version"`
	ExtInfo          json.RawMessage `json:"extInfo"`
}

// StickerBasic is a sticker without its pictures.
type StickerBasic struct {
	Type      Int `json:"type"`
	CateID    Int `json:"cate_id"`
	StickerID Int `json:"sticker_id"`
}

// StickerCategoryInfo is a set of stickers.
type StickerCategoryInfo struct {
	ID          Int       `json:"id"`
	Name        string    `json:"name"`
	Desc        string    `json:"desc"`
	TotalImage  Int       `json:"totalImage"`
	ThumbURL    string    `json:"thumbUrl"`
	IconURL     string    `json:"iconUrl"`
	IconPreview string    `json:"iconPreview"`
	Price       Int       `json:"price"`
	Group       Int       `json:"group"`
	Status      Int       `json:"status"`
	Version     Int       `json:"version"`
	ThumbImg    string    `json:"thumbImg"`
	Source      string    `json:"source"`
	Type        Int       `json:"type"`
	SourceURL   string    `json:"sourceUrl"`
	Permission  Int       `json:"permission"`
	ExpireTime  Timestamp `json:"expireTime"`
	IsHidden    Int       `json:"is_hidden"`
	Order       Int       `json:"order"`
}
