package model

// LabelData is a label for chats, such as "Work".
type LabelData struct {
	ID      Int    `json:"id"`
	Text    string `json:"text"`
	TextKey string `json:"textKey"`
	// Conversations are the chats with this label. A group has a "g" in front of its id.
	Conversations []ID   `json:"conversations"`
	Color         string `json:"color"`
	Offset        Int    `json:"offset"`
	Emoji         string `json:"emoji"`
	CreateTime    Int    `json:"createTime"`
}
