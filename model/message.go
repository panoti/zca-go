package model

import (
	"bytes"
	"encoding/json"
)

// Content is what a message says: text, or an object whose shape depends on MessageData.MsgType.
type Content struct {
	// Text is set for a plain text message.
	Text string
	// Object is the JSON of anything else.
	Object json.RawMessage
}

// UnmarshalJSON accepts text or an object.
func (c *Content) UnmarshalJSON(data []byte) error {
	*c = Content{}
	data = bytes.TrimSpace(data)
	if len(data) > 0 && data[0] == '{' {
		c.Object = append(json.RawMessage(nil), data...)
		return nil
	}
	c.Text = scalarText(data)
	return nil
}

// MarshalJSON writes it back the way it came.
func (c Content) MarshalJSON() ([]byte, error) {
	if c.Object != nil {
		return c.Object, nil
	}
	return json.Marshal(c.Text)
}

// IsText reports whether it is a plain text.
func (c Content) IsText() bool { return c.Object == nil }

// AttachmentContent is the content of a photo, file, link, voice message and so on.
type AttachmentContent struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Href        string `json:"href"`
	Thumb       string `json:"thumb"`
	ChildNumber Int    `json:"childnumber"`
	Action      string `json:"action"`
	// Params is text with JSON in it: size, duration, file name...
	Params string `json:"params"`
	Type   string `json:"type"`
}

// Attachment reads the content as an attachment. ok is false for a plain text.
func (c Content) Attachment() (content AttachmentContent, ok bool) {
	if c.IsText() {
		return content, false
	}
	_ = json.Unmarshal(c.Object, &content)
	return content, true
}

// PropertyExt is how a text is shown.
type PropertyExt struct {
	Color   Int    `json:"color"`
	Size    Int    `json:"size"`
	Type    Int    `json:"type"`
	SubType Int    `json:"subType"`
	Ext     string `json:"ext"`
}

// ParamsExt has details of the chat at the time of the message.
type ParamsExt struct {
	CountUnread  Int `json:"countUnread"`
	ContainType  Int `json:"containType"`
	PlatformType Int `json:"platformType"`
}

// QuotedMessage is the message another one replies to.
type QuotedMessage struct {
	OwnerID     ID        `json:"ownerId"`
	CliMsgID    ID        `json:"cliMsgId"`
	GlobalMsgID ID        `json:"globalMsgId"`
	CliMsgType  Int       `json:"cliMsgType"`
	TS          Timestamp `json:"ts"`
	Msg         string    `json:"msg"`
	Attach      string    `json:"attach"`
	FromD       string    `json:"fromD"`
	TTL         Int       `json:"ttl"`
}

// ReceivedMention is a person named in a group message. UID is "-1" for everyone.
type ReceivedMention struct {
	UID  ID  `json:"uid"`
	Pos  Int `json:"pos"`
	Len  Int `json:"len"`
	Type Int `json:"type"`
}

// MessageData is a message as Zalo sends it.
type MessageData struct {
	ActionID         ID                `json:"actionId"`
	MsgID            ID                `json:"msgId"`
	CliMsgID         ID                `json:"cliMsgId"`
	MsgType          string            `json:"msgType"`
	UIDFrom          ID                `json:"uidFrom"`
	IDTo             ID                `json:"idTo"`
	DName            string            `json:"dName"`
	TS               Timestamp         `json:"ts"`
	Status           Int               `json:"status"`
	Content          Content           `json:"content"`
	Notify           ID                `json:"notify"`
	TTL              Int               `json:"ttl"`
	UserID           ID                `json:"userId"`
	Uin              ID                `json:"uin"`
	TopOut           ID                `json:"topOut,omitempty"`
	TopOutTimeOut    ID                `json:"topOutTimeOut,omitempty"`
	TopOutImprTmeOut ID                `json:"topOutImprTimeOut,omitempty"`
	PropertyExt      *PropertyExt      `json:"propertyExt,omitempty"`
	ParamsExt        ParamsExt         `json:"paramsExt"`
	Cmd              Int               `json:"cmd"`
	St               Int               `json:"st"`
	At               Int               `json:"at"`
	RealMsgID        ID                `json:"realMsgId"`
	Quote            *QuotedMessage    `json:"quote,omitempty"`
	Mentions         []ReceivedMention `json:"mentions,omitempty"`
}

// Message is a message in a chat, with "0" for the own account replaced by its id.
type Message struct {
	Type     ThreadType `json:"type"`
	ThreadID ID         `json:"threadId"`
	// IsSelf is true for messages of the logged-in account, also those sent from the phone.
	IsSelf bool        `json:"isSelf"`
	Data   MessageData `json:"data"`
}

// NewMessage works out the chat and the sender from the raw message. uid is the logged-in account.
func NewMessage(uid ID, data MessageData, threadType ThreadType) *Message {
	m := &Message{Type: threadType, IsSelf: data.UIDFrom == "0"}
	m.ThreadID, data.UIDFrom, data.IDTo = resolveThread(uid, data.UIDFrom, data.IDTo, threadType == ThreadGroup)
	m.Data = data
	return m
}

// resolveThread returns the chat, the sender and the receiver. "0" is Zalo's word for the own account.
func resolveThread(uid, from, to ID, isGroup bool) (thread, sender, receiver ID) {
	thread = from
	if isGroup || from == "0" {
		thread = to
	}
	if from == "0" {
		from = uid
	}
	if to == "0" && !isGroup {
		to = uid
	}
	return thread, from, to
}

// UndoContent names the message that was recalled.
type UndoContent struct {
	GlobalMsgID ID  `json:"globalMsgId"`
	CliMsgID    ID  `json:"cliMsgId"`
	DeleteMsg   Int `json:"deleteMsg"`
	SrcID       ID  `json:"srcId"`
	DestID      ID  `json:"destId"`
}

// Undo is a recalled message.
type Undo struct {
	ThreadID ID          `json:"threadId"`
	IsSelf   bool        `json:"isSelf"`
	IsGroup  bool        `json:"isGroup"`
	Data     MessageData `json:"data"`
	// Target is Data.Content, read.
	Target UndoContent `json:"-"`
}

// NewUndo reads a recall. ok is false when the message is not one.
func NewUndo(uid ID, data MessageData, isGroup bool) (undo *Undo, ok bool) {
	if data.Content.IsText() {
		return nil, false
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(data.Content.Object, &fields) != nil || fields["deleteMsg"] == nil {
		return nil, false
	}
	undo = &Undo{IsGroup: isGroup, IsSelf: data.UIDFrom == "0"}
	_ = json.Unmarshal(data.Content.Object, &undo.Target)
	undo.ThreadID, data.UIDFrom, data.IDTo = resolveThread(uid, data.UIDFrom, data.IDTo, isGroup)
	undo.Data = data
	return undo, true
}
