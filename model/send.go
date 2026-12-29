package model

// TextStyle is how a part of a text looks.
type TextStyle string

const (
	StyleBold          TextStyle = "b"
	StyleItalic        TextStyle = "i"
	StyleUnderline     TextStyle = "u"
	StyleStrikeThrough TextStyle = "s"
	StyleRed           TextStyle = "c_db342e"
	StyleOrange        TextStyle = "c_f27806"
	StyleYellow        TextStyle = "c_f7b503"
	StyleGreen         TextStyle = "c_15a85f"
	StyleSmall         TextStyle = "f_13"
	StyleBig           TextStyle = "f_18"
	StyleUnorderedList TextStyle = "lst_1"
	StyleOrderedList   TextStyle = "lst_2"
	StyleIndent        TextStyle = "ind_$"
)

// Style applies a style to a part of the text. Start and Len are counted with CountUTF16.
type Style struct {
	Start int       `json:"start"`
	Len   int       `json:"len"`
	St    TextStyle `json:"st"`
	// IndentSize is the number of spaces for StyleIndent. 0 means 1.
	IndentSize int `json:"indentSize,omitempty"`
}

// Urgency marks a message as important.
type Urgency int

const (
	UrgencyDefault   Urgency = 0
	UrgencyImportant Urgency = 1
	UrgencyUrgent    Urgency = 2
)

// MentionAll as the UID of a mention names everyone in the group.
const MentionAll ID = "-1"

// Mention names a person in a group message. The name itself is part of the text; Pos and Len say where, counted with
// CountUTF16.
type Mention struct {
	Pos int `json:"pos"`
	UID ID  `json:"uid"`
	Len int `json:"len"`
}

// Quote is the message to reply to. NewQuote makes one from a received message.
type Quote struct {
	Content     Content      `json:"content"`
	MsgType     string       `json:"msgType"`
	PropertyExt *PropertyExt `json:"propertyExt,omitempty"`
	UIDFrom     ID           `json:"uidFrom"`
	MsgID       ID           `json:"msgId"`
	CliMsgID    ID           `json:"cliMsgId"`
	TS          Timestamp    `json:"ts"`
	TTL         int          `json:"ttl"`
}

// NewQuote makes a quote for a reply to a message.
func NewQuote(m *Message) *Quote {
	return &Quote{
		Content: m.Data.Content, MsgType: m.Data.MsgType, PropertyExt: m.Data.PropertyExt, UIDFrom: m.Data.UIDFrom,
		MsgID: m.Data.MsgID, CliMsgID: m.Data.CliMsgID, TS: m.Data.TS, TTL: int(m.Data.TTL),
	}
}

// MessageContent is a message to send.
type MessageContent struct {
	Msg      string    `json:"msg"`
	Styles   []Style   `json:"styles,omitempty"`
	Urgency  Urgency   `json:"urgency,omitempty"`
	Quote    *Quote    `json:"quote,omitempty"`
	Mentions []Mention `json:"mentions,omitempty"`
	// TTL is the time in milliseconds after which the message disappears. 0 means never.
	TTL int `json:"ttl,omitempty"`
	// Attachments are files to send with the text. The text becomes the caption of a single picture, otherwise it is a
	// message of its own. A Quote needs a text.
	Attachments []AttachmentSource `json:"-"`
}
