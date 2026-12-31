package model

import (
	"cmp"
	"encoding/json"
)

// GroupTopicLink and GroupTopicReminder can be pinned too. zca-js doesn't know them.
const (
	GroupTopicLink     GroupTopicType = 1
	GroupTopicReminder GroupTopicType = 4
)

// PinnedContent is what is in the Params of a pinned GroupTopic. A message sets all but PollID and Question.
type PinnedContent struct {
	ClientMsgID ID     `json:"client_msg_id"`
	GlobalMsgID ID     `json:"global_msg_id"`
	SenderUID   ID     `json:"senderUid"`
	SenderName  string `json:"senderName"`
	// MsgType is the number of the kind of message, see MessageRef.PinType.
	MsgType Int `json:"msg_type"`
	// Title is the text of a message or note, or the name of a file.
	Title string `json:"title,omitempty"`
	Thumb string `json:"thumb,omitempty"`
	Href  string `json:"href,omitempty"`
	// Extra is JSON, sent as text.
	Extra JSONText `json:"-"`

	PollID   ID     `json:"-"`
	Question string `json:"-"`
}

// MarshalJSON writes it as Zalo Web does.
func (p PinnedContent) MarshalJSON() ([]byte, error) {
	type plain PinnedContent
	return json.Marshal(struct {
		plain
		Extra string `json:"extra,omitempty"`
	}{plain(p), string(p.Extra)})
}

// UnmarshalJSON reads what Zalo sent.
func (p *PinnedContent) UnmarshalJSON(data []byte) error {
	type plain PinnedContent
	var all struct {
		plain
		Extra    JSONText `json:"extra"`
		PollID   ID       `json:"pollId"`
		Question string   `json:"question"`
	}
	if err := json.Unmarshal(data, &all); err != nil {
		return err
	}
	*p = PinnedContent(all.plain)
	p.Extra, p.PollID, p.Question = all.Extra, all.PollID, all.Question
	return nil
}

// Pinned reads the Params of something pinned. It returns false if they can't be read.
func (t GroupTopic) Pinned() (PinnedContent, bool) {
	var content PinnedContent
	err := json.Unmarshal(t.Params, &content)
	return content, len(t.Params) > 0 && err == nil
}

// Ref names it, to unpin it.
func (t GroupTopic) Ref() PinnedTopicRef { return PinnedTopicRef{TopicID: t.ID, TopicType: t.Type} }

var pinTypes = map[string]Int{
	"webchat": 1, "chat.voice": 31, "chat.photo": 32, "chat.sticker": 36, "chat.doodle": 37, "chat.recommended": 38,
	"chat.link": 38, "chat.location.new": 43, "chat.video.msg": 44, "share.file": 46, "chat.gif": 49,
}

// PinType is the MsgType of a PinnedContent for this message. A kind that is not known counts as text.
func (m MessageRef) PinType() Int { return cmp.Or(pinTypes[m.MsgType], 1) }
