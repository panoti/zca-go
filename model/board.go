package model

import (
	"encoding/json"
)

// PollOption is one answer of a poll.
type PollOption struct {
	Content  string `json:"content"`
	Votes    Int    `json:"votes"`
	Voted    Int    `json:"voted"`
	Voters   []ID   `json:"voters"`
	OptionID Int    `json:"option_id"`
}

// PollDetail is a poll in a group. For its switches 1 is yes.
type PollDetail struct {
	Creator           ID           `json:"creator"`
	Question          string       `json:"question"`
	Options           []PollOption `json:"options"`
	Joined            Int          `json:"joined"`
	Closed            Int          `json:"closed"`
	PollID            Int          `json:"poll_id"`
	AllowMultiChoices Int          `json:"allow_multi_choices"`
	AllowAddNewOption Int          `json:"allow_add_new_option"`
	IsAnonymous       Int          `json:"is_anonymous"`
	PollType          Int          `json:"poll_type"`
	CreatedTime       Timestamp    `json:"created_time"`
	UpdatedTime       Timestamp    `json:"updated_time"`
	ExpiredTime       Timestamp    `json:"expired_time"`
	IsHideVotePreview Int          `json:"is_hide_vote_preview"`
	NumVote           Int          `json:"num_vote"`
}

// BoardType is what an item on a group's board is.
type BoardType int

const (
	BoardNote          BoardType = 1
	BoardPinnedMessage BoardType = 2
	BoardPoll          BoardType = 3
)

// BoardItem is something on a group's board. Poll is set for a poll, Topic for a note or a pinned message.
type BoardItem struct {
	BoardType BoardType
	Poll      *PollDetail
	Topic     *GroupTopic
}

// UnmarshalJSON reads the data that belongs to the type.
func (b *BoardItem) UnmarshalJSON(data []byte) error {
	var raw struct {
		BoardType Int             `json:"boardType"`
		Data      json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*b = BoardItem{BoardType: BoardType(raw.BoardType)}
	if len(raw.Data) == 0 {
		return nil
	}
	if b.BoardType == BoardPoll {
		return json.Unmarshal(raw.Data, &b.Poll)
	}
	return json.Unmarshal(raw.Data, &b.Topic)
}
