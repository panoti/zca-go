package model

// DestType says what kind of account a chat with one person is.
type DestType int

const (
	DestGroup DestType = 1
	DestUser  DestType = 3
	DestPage  DestType = 5
)

// MessageRef names a message, for the calls that do something with it. Message.Ref makes one.
type MessageRef struct {
	MsgID    ID     `json:"msgId"`
	CliMsgID ID     `json:"cliMsgId"`
	UIDFrom  ID     `json:"uidFrom"`
	IDTo     ID     `json:"idTo"`
	MsgType  string `json:"msgType"`
}

// Ref names the message.
func (m *Message) Ref() MessageRef {
	return MessageRef{MsgID: m.Data.MsgID, CliMsgID: m.Data.CliMsgID, UIDFrom: m.Data.UIDFrom, IDTo: m.Data.IDTo, MsgType: m.Data.MsgType}
}
