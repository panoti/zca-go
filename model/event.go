package model

// Event is something that Listen reports: one of the pointer types below, *Message, *Undo, *Reaction, *Typing,
// *GroupEvent or *FriendEvent.
type Event interface{ isEvent() }

// Connected means the live connection is up and events can be read. It comes again after every reconnect: then ask for
// what was missed.
type Connected struct{}

// Disconnected means the live connection is down. Listen connects again by itself if Zalo's rules allow it.
type Disconnected struct {
	Code   int
	Reason string
}

// SeenMessages are messages that someone read.
type SeenMessages struct{ Messages []Seen }

// DeliveredMessages are messages that reached someone.
type DeliveredMessages struct{ Messages []Delivered }

// OldMessages is the answer to RequestOldMessages.
type OldMessages struct {
	Type     ThreadType
	Messages []*Message
}

// OldReactions is the answer to RequestOldReactions.
type OldReactions struct {
	IsGroup   bool
	Reactions []*Reaction
}

// UploadAttachment means an uploaded file or video is ready to be sent.
type UploadAttachment struct {
	FileURL string `json:"fileUrl"`
	FileID  ID     `json:"fileId"`
}

// SyncEvent is a signal of the message history sync with the phone.
type SyncEvent struct {
	Act  string   `json:"act"`
	Data JSONText `json:"data"`
}

// StickersChanged means that the account's sets of stickers changed, here or on another device.
type StickersChanged struct {
	Version Int `json:"version"`
	// CategoryIDs are the sets in their order. If it is empty, ask with GetInstalledStickers.
	CategoryIDs []Int `json:"stickerCates"`
}

func (*Connected) isEvent()         {}
func (*Disconnected) isEvent()      {}
func (*Message) isEvent()           {}
func (*Undo) isEvent()              {}
func (*Reaction) isEvent()          {}
func (*Typing) isEvent()            {}
func (*SeenMessages) isEvent()      {}
func (*DeliveredMessages) isEvent() {}
func (*OldMessages) isEvent()       {}
func (*OldReactions) isEvent()      {}
func (*UploadAttachment) isEvent()  {}
func (*SyncEvent) isEvent()         {}
func (*StickersChanged) isEvent()   {}
func (*GroupEvent) isEvent()        {}
func (*FriendEvent) isEvent()       {}
