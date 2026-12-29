package model

import "encoding/json"

// GroupEventType is what happened in a group.
type GroupEventType string

const (
	GroupJoinRequest     GroupEventType = "join_request"
	GroupJoin            GroupEventType = "join"
	GroupLeave           GroupEventType = "leave"
	GroupRemoveMember    GroupEventType = "remove_member"
	GroupBlockMember     GroupEventType = "block_member"
	GroupUpdateSetting   GroupEventType = "update_setting"
	GroupUpdate          GroupEventType = "update"
	GroupNewLink         GroupEventType = "new_link"
	GroupAddAdmin        GroupEventType = "add_admin"
	GroupRemoveAdmin     GroupEventType = "remove_admin"
	GroupNewPinTopic     GroupEventType = "new_pin_topic"
	GroupUpdatePinTopic  GroupEventType = "update_pin_topic"
	GroupReorderPinTopic GroupEventType = "reorder_pin_topic"
	GroupUpdateBoard     GroupEventType = "update_board"
	GroupRemoveBoard     GroupEventType = "remove_board"
	GroupUpdateTopic     GroupEventType = "update_topic"
	GroupUnpinTopic      GroupEventType = "unpin_topic"
	GroupRemoveTopic     GroupEventType = "remove_topic"
	GroupAcceptRemind    GroupEventType = "accept_remind"
	GroupRejectRemind    GroupEventType = "reject_remind"
	GroupRemindTopic     GroupEventType = "remind_topic"
	GroupUpdateAvatar    GroupEventType = "update_avatar"
	GroupUnknown         GroupEventType = "unknown"
)

// GroupMember is a member in a group event. In some events only the id is known.
type GroupMember struct {
	ID       ID     `json:"id"`
	DName    string `json:"dName"`
	Avatar   string `json:"avatar"`
	Type     Int    `json:"type"`
	Avatar25 string `json:"avatar_25"`
}

// UnmarshalJSON accepts a member or just an id.
func (m *GroupMember) UnmarshalJSON(data []byte) error {
	type plain GroupMember
	*m = GroupMember{}
	if len(data) > 0 && data[0] == '{' {
		_ = json.Unmarshal(data, (*plain)(m))
		return nil
	}
	return m.ID.UnmarshalJSON(data)
}

// PinnedTopicRef names something pinned.
type PinnedTopicRef struct {
	TopicID   ID  `json:"topicId"`
	TopicType Int `json:"topicType"`
}

// GroupEventData has the fields of all group events. Which ones are set depends on the type.
type GroupEventData struct {
	GroupID ID        `json:"groupId"`
	Time    Timestamp `json:"time"`

	// Members, settings, name, picture, link, board.
	SubType       Int             `json:"subType"`
	CreatorID     ID              `json:"creatorId"`
	GroupName     string          `json:"groupName"`
	SourceID      ID              `json:"sourceId"`
	UpdateMembers []GroupMember   `json:"updateMembers"`
	GroupSetting  *GroupSetting   `json:"groupSetting"`
	GroupTopic    *GroupTopic     `json:"groupTopic"`
	Info          json.RawMessage `json:"info"`
	ExtraData     json.RawMessage `json:"extraData"`
	Avt           string          `json:"avt"`
	FullAvt       string          `json:"fullAvt"`
	IsAdd         Int             `json:"isAdd"`
	HideGroupInfo Int             `json:"hideGroupInfo"`
	Version       ID              `json:"version"`
	GroupType     Int             `json:"groupType"`
	E2EE          Int             `json:"e2ee"`

	// GroupJoinRequest.
	UIDs         []ID `json:"uids"`
	TotalPending Int  `json:"totalPending"`

	// Pinned topics.
	ActorID         ID               `json:"actorId"`
	OldBoardVersion Int              `json:"oldBoardVersion"`
	BoardVersion    Int              `json:"boardVersion"`
	Topic           *GroupTopic      `json:"topic"`
	Topics          []PinnedTopicRef `json:"topics"`

	// Reminders.
	TopicID ID     `json:"topicId"`
	Msg     string `json:"msg"`
	Emoji   string `json:"emoji"`
}

// GroupEvent is a change in a group.
type GroupEvent struct {
	Type GroupEventType `json:"type"`
	// Act is Zalo's own word, also for types this library doesn't know.
	Act      string `json:"act"`
	ThreadID ID     `json:"threadId"`
	// IsSelf is true when the own account did it or is one of the members it is about.
	IsSelf bool           `json:"isSelf"`
	Data   GroupEventData `json:"-"`
	// Raw is everything Zalo sent.
	Raw json.RawMessage `json:"data"`
}

// NewGroupEvent reads a group event.
func NewGroupEvent(uid ID, act string, raw []byte) *GroupEvent {
	e := &GroupEvent{Type: groupEventType(act), Act: act, Raw: raw}
	_ = json.Unmarshal(raw, &e.Data)
	e.ThreadID = e.Data.GroupID
	switch e.Type {
	case GroupJoinRequest:
	case GroupNewPinTopic, GroupUnpinTopic, GroupUpdatePinTopic, GroupReorderPinTopic:
		e.IsSelf = e.Data.ActorID == uid
	case GroupUpdateBoard, GroupRemoveBoard:
		e.IsSelf = e.Data.SourceID == uid
	case GroupRemindTopic:
		var other struct {
			GroupID ID `json:"group_id"`
		}
		_ = json.Unmarshal(raw, &other)
		if other.GroupID != "" {
			e.ThreadID = other.GroupID
		}
		e.IsSelf = e.Data.CreatorID == uid
	default:
		e.IsSelf = e.Data.SourceID == uid && e.Type != GroupAcceptRemind && e.Type != GroupRejectRemind
		for _, member := range e.Data.UpdateMembers {
			e.IsSelf = e.IsSelf || member.ID == uid
		}
	}
	return e
}

func groupEventType(act string) GroupEventType {
	switch t := GroupEventType(act); t {
	case GroupJoinRequest, GroupJoin, GroupLeave, GroupRemoveMember, GroupBlockMember, GroupUpdateSetting, GroupUpdate,
		GroupNewLink, GroupAddAdmin, GroupRemoveAdmin, GroupNewPinTopic, GroupUpdatePinTopic, GroupReorderPinTopic,
		GroupUpdateBoard, GroupRemoveBoard, GroupUpdateTopic, GroupUnpinTopic, GroupRemoveTopic, GroupAcceptRemind,
		GroupRejectRemind, GroupRemindTopic, GroupUpdateAvatar:
		return t
	}
	return GroupUnknown
}
