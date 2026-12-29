package model

import (
	"encoding/json"
)

// ReminderRepeatMode says how often a reminder comes back.
type ReminderRepeatMode int

const (
	RepeatNone    ReminderRepeatMode = 0
	RepeatDaily   ReminderRepeatMode = 1
	RepeatWeekly  ReminderRepeatMode = 2
	RepeatMonthly ReminderRepeatMode = 3
)

// Reminder is a reminder in a chat. Zalo fills other fields for a chat with one person than for a group.
type Reminder struct {
	Emoji      string    `json:"emoji"`
	Color      Int       `json:"color"`
	CreateTime Timestamp `json:"createTime"`
	EditTime   Timestamp `json:"editTime"`
	StartTime  Timestamp `json:"startTime"`
	Repeat     Int       `json:"repeat"` // a ReminderRepeatMode
	Type       Int       `json:"type"`
	Params     struct {
		Title    string `json:"title"`
		SetTitle Int    `json:"setTitle"`
	} `json:"params"`

	// Only in a chat with one person.
	ReminderID ID        `json:"reminderId"`
	CreatorUID ID        `json:"creatorUid"`
	ToUID      ID        `json:"toUid"`
	EndTime    Timestamp `json:"endTime"`

	// Only in a group.
	ID          ID  `json:"id"`
	GroupID     ID  `json:"groupId"`
	CreatorID   ID  `json:"creatorId"`
	EditorID    ID  `json:"editorId"`
	EventType   Int `json:"eventType"`
	Duration    Int `json:"duration"`
	ResponseMem struct {
		RejectMember Int `json:"rejectMember"`
		MyResp       Int `json:"myResp"`
		AcceptMember Int `json:"acceptMember"`
	} `json:"responseMem"`
	RepeatInfo *struct {
		ListTS []json.RawMessage `json:"list_ts"`
	} `json:"repeatInfo"`
	RepeatData []json.RawMessage `json:"repeatData"`
}

// UnmarshalJSON also accepts params that are text with JSON in it.
func (r *Reminder) UnmarshalJSON(data []byte) error {
	type plain Reminder
	raw := struct {
		*plain
		Params JSONText `json:"params"`
	}{plain: (*plain)(r)}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if len(raw.Params) > 0 && raw.Params[0] == '{' {
		return json.Unmarshal(raw.Params, &r.Params)
	}
	return nil
}
