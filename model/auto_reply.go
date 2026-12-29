package model

// AutoReplyScope says who gets an automatic answer.
type AutoReplyScope int

const (
	AutoReplyEveryone        AutoReplyScope = 0
	AutoReplyStranger        AutoReplyScope = 1
	AutoReplySpecificFriends AutoReplyScope = 2
	AutoReplyFriendsExcept   AutoReplyScope = 3
)

// AutoReplyItem is an automatic answer.
type AutoReplyItem struct {
	ID           Int       `json:"id"`
	Weight       Int       `json:"weight"`
	Enable       Int       `json:"enable"`
	ModifiedTime Timestamp `json:"modifiedTime"`
	StartTime    Timestamp `json:"startTime"`
	EndTime      Timestamp `json:"endTime"`
	Content      string    `json:"content"`
	Scope        Int       `json:"scope"` // an AutoReplyScope
	UIDs         []ID      `json:"uids"`
	OwnerID      ID        `json:"ownerId"`
	Recurrence   []string  `json:"recurrence"`
	CreatedTime  Timestamp `json:"createdTime"`
}
