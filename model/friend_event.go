package model

import "encoding/json"

// FriendEventType is what happened with another person. The numbers are those of zca-js.
type FriendEventType int

const (
	FriendAdd FriendEventType = iota
	FriendRemove
	FriendRequest
	FriendUndoRequest
	FriendRejectRequest
	FriendSeenRequest
	FriendBlock
	FriendUnblock
	FriendBlockCall
	FriendUnblockCall
	FriendPinUnpin
	FriendPinCreate
	FriendUnknown
	// FriendPinReorder and FriendPinForceSync are not in zca-js. For the second one, Data has no chat but maybe a list.
	FriendPinReorder
	FriendPinForceSync
)

var friendEventTypes = map[string]FriendEventType{
	"add": FriendAdd, "remove": FriendRemove, "block": FriendBlock, "unblock": FriendUnblock,
	"block_call": FriendBlockCall, "unblock_call": FriendUnblockCall, "req_v2": FriendRequest,
	"reject": FriendRejectRequest, "undo_req": FriendUndoRequest, "seen_fr_req": FriendSeenRequest,
	"pin_unpin": FriendPinUnpin, "pin_create": FriendPinCreate,
	"pin_reorder": FriendPinReorder, "pin_force_sync": FriendPinForceSync,
}

// FriendEventData has the fields of the friend events that carry more than an id.
type FriendEventData struct {
	// Friend requests.
	ToUID   ID     `json:"toUid"`
	FromUID ID     `json:"fromUid"`
	Src     Int    `json:"src"`
	Message string `json:"message"`

	// Pinned messages in a chat with one person. FriendPinUnpin sets only the topic's id and type, in Topic.TopicID.
	ActorID        ID  `json:"actorId"`
	OldVersion     Int `json:"oldVersion"`
	Version        Int `json:"version"`
	ConversationID ID  `json:"conversationId"`
	// ConversationIDs is set for FriendPinForceSync. Empty means all chats.
	ConversationIDs []ID         `json:"conversationIds"`
	Topic           *FriendTopic `json:"topic"`
}

// FriendTopic is something pinned in a chat with one person.
type FriendTopic struct {
	GroupTopic
	PinnedTopicRef
}

// FriendEvent is a change with another person.
type FriendEvent struct {
	Type FriendEventType `json:"type"`
	// Act is Zalo's own word, also for types this library doesn't know.
	Act string `json:"-"`
	// ThreadID is the other person. For a received friend request it is the own account; see Data.FromUID.
	ThreadID ID              `json:"threadId"`
	IsSelf   bool            `json:"isSelf"`
	Data     FriendEventData `json:"-"`
	// Raw is everything Zalo sent.
	Raw json.RawMessage `json:"data"`
}

// NewFriendEvent reads a friend event.
func NewFriendEvent(uid ID, act string, raw []byte) *FriendEvent {
	kind, known := friendEventTypes[act]
	if !known {
		kind = FriendUnknown
	}
	e := &FriendEvent{Type: kind, Act: act, Raw: raw}
	_ = json.Unmarshal(raw, &e.Data)
	switch kind {
	case FriendAdd, FriendRemove, FriendBlock, FriendUnblock, FriendBlockCall, FriendUnblockCall:
		_ = e.ThreadID.UnmarshalJSON(raw)
		e.IsSelf = kind != FriendAdd && kind != FriendRemove
	case FriendRequest, FriendRejectRequest, FriendUndoRequest:
		e.ThreadID, e.IsSelf = e.Data.ToUID, e.Data.FromUID == uid
	case FriendSeenRequest:
		e.ThreadID, e.IsSelf = uid, true
	case FriendPinCreate, FriendPinUnpin, FriendPinReorder:
		e.ThreadID, e.IsSelf = e.Data.ConversationID, e.Data.ActorID == uid
	}
	return e
}
