package model

// GiphyGifMedia is a GIF in one size.
type GiphyGifMedia struct {
	Width  Int    `json:"width"`
	Height Int    `json:"height"`
	URL    string `json:"url"`
}

// GiphyGif is a GIF from Giphy.
type GiphyGif struct {
	ID       ID            `json:"id"`
	Original GiphyGifMedia `json:"original"`
	Normal   GiphyGifMedia `json:"normal"`
	HD       GiphyGifMedia `json:"hd"`
	Preview  GiphyGifMedia `json:"preview"`
}

// GiphyDictionary has the English and Vietnamese words for one thing.
type GiphyDictionary struct {
	ID         ID       `json:"id"`
	EnKeywords []string `json:"enKeywords"`
	ViKeywords []string `json:"viKeywords"`
}

// GiphyCategory is a group of GIFs.
type GiphyCategory struct {
	ID       Int      `json:"id"`
	Name     string   `json:"name"`
	EnName   string   `json:"enName"`
	Icon     string   `json:"icon"`
	Type     Int      `json:"type"`
	Keywords []string `json:"keywords"`
}
