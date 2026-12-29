package model

import "encoding/json"

// ReactionTarget is a message that was reacted to.
type ReactionTarget struct {
	GMsgID  ID  `json:"gMsgID"`
	CMsgID  ID  `json:"cMsgID"`
	MsgType Int `json:"msgType"`
}

// ReactionContent says which reaction, on which messages. An empty RIcon takes the reaction back.
type ReactionContent struct {
	RMsg   []ReactionTarget `json:"rMsg"`
	RIcon  string           `json:"rIcon"`
	RType  Int              `json:"rType"`
	Source Int              `json:"source"`
}

// UnmarshalJSON accepts an object or text with the object in it.
func (c *ReactionContent) UnmarshalJSON(data []byte) error {
	type plain ReactionContent
	*c = ReactionContent{}
	var text JSONText
	_ = text.UnmarshalJSON(data)
	_ = json.Unmarshal(text, (*plain)(c))
	return nil
}

// ReactionData is a reaction as Zalo sends it.
type ReactionData struct {
	ActionID ID              `json:"actionId"`
	MsgID    ID              `json:"msgId"`
	CliMsgID ID              `json:"cliMsgId"`
	MsgType  string          `json:"msgType"`
	UIDFrom  ID              `json:"uidFrom"`
	IDTo     ID              `json:"idTo"`
	DName    string          `json:"dName,omitempty"`
	Content  ReactionContent `json:"content"`
	TS       Timestamp       `json:"ts"`
	TTL      Int             `json:"ttl"`
}

// Reaction is a reaction to a message in a chat.
type Reaction struct {
	ThreadID ID           `json:"threadId"`
	IsSelf   bool         `json:"isSelf"`
	IsGroup  bool         `json:"isGroup"`
	Data     ReactionData `json:"data"`
}

// NewReaction works out the chat and the person from the raw reaction.
func NewReaction(uid ID, data ReactionData, isGroup bool) *Reaction {
	r := &Reaction{IsGroup: isGroup, IsSelf: data.UIDFrom == "0"}
	r.ThreadID, data.UIDFrom, data.IDTo = resolveThread(uid, data.UIDFrom, data.IDTo, isGroup)
	r.Data = data
	return r
}

// TypingData says who is typing. GID is empty in a chat with one person.
type TypingData struct {
	UID  ID        `json:"uid"`
	TS   Timestamp `json:"ts"`
	IsPC Int       `json:"isPC"`
	GID  ID        `json:"gid,omitempty"`
}

// Typing is someone typing. Zalo doesn't send it for groups of two people.
type Typing struct {
	Type     ThreadType `json:"type"`
	ThreadID ID         `json:"threadId"`
	Data     TypingData `json:"data"`
}

// DeliveredData says who received a message.
type DeliveredData struct {
	MsgID         ID        `json:"msgId"`
	Seen          Int       `json:"seen"`
	DeliveredUIDs []ID      `json:"deliveredUids"`
	SeenUIDs      []ID      `json:"seenUids"`
	RealMsgID     ID        `json:"realMsgId"`
	MSTs          Timestamp `json:"mSTs"`
	GroupID       ID        `json:"groupId,omitempty"`
}

// Delivered is a message that reached someone.
type Delivered struct {
	Type     ThreadType    `json:"type"`
	ThreadID ID            `json:"threadId"`
	IsSelf   bool          `json:"isSelf"`
	Data     DeliveredData `json:"data"`
}

// NewDelivered works out the chat.
func NewDelivered(uid ID, data DeliveredData, threadType ThreadType) Delivered {
	d := Delivered{Type: threadType, Data: data}
	if threadType == ThreadGroup {
		d.ThreadID, d.IsSelf = data.GroupID, containsID(data.DeliveredUIDs, uid)
	} else if len(data.DeliveredUIDs) > 0 {
		d.ThreadID = data.DeliveredUIDs[0]
	}
	return d
}

// SeenData says who read a message. In a chat with one person only IDTo is set, in a group GroupID and SeenUIDs.
type SeenData struct {
	MsgID     ID   `json:"msgId"`
	IDTo      ID   `json:"idTo,omitempty"`
	RealMsgID ID   `json:"realMsgId,omitempty"`
	GroupID   ID   `json:"groupId,omitempty"`
	SeenUIDs  []ID `json:"seenUids,omitempty"`
}

// Seen is a message that someone read.
type Seen struct {
	Type     ThreadType `json:"type"`
	ThreadID ID         `json:"threadId"`
	IsSelf   bool       `json:"isSelf"`
	Data     SeenData   `json:"data"`
}

// NewSeen works out the chat.
func NewSeen(uid ID, data SeenData, threadType ThreadType) Seen {
	if threadType == ThreadGroup {
		return Seen{Type: threadType, ThreadID: data.GroupID, IsSelf: containsID(data.SeenUIDs, uid), Data: data}
	}
	return Seen{Type: threadType, ThreadID: data.IDTo, Data: data}
}

func containsID(ids []ID, id ID) bool {
	for _, each := range ids {
		if each == id {
			return true
		}
	}
	return false
}
