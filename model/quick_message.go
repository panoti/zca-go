package model

// QuickMessage is a saved text, with or without a picture, that is sent with a keyword.
type QuickMessage struct {
	ID           Int       `json:"id"`
	Keyword      string    `json:"keyword"`
	Type         Int       `json:"type"`
	CreatedTime  Timestamp `json:"createdTime"`
	LastModified Timestamp `json:"lastModified"`
	Message      struct {
		Title  string `json:"title"`
		Params string `json:"params"`
	} `json:"message"`
	Media *struct {
		Items []struct {
			Type         Int    `json:"type"`
			PhotoID      ID     `json:"photoId"`
			Title        string `json:"title"`
			Width        Int    `json:"width"`
			Height       Int    `json:"height"`
			PreviewThumb string `json:"previewThumb"`
			RawURL       string `json:"rawUrl"`
			ThumbURL     string `json:"thumbUrl"`
			NormalURL    string `json:"normalUrl"`
			HDURL        string `json:"hdUrl"`
		} `json:"items"`
	} `json:"media"`
}
