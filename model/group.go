package model

import "encoding/json"

// GroupType tells a group from a community.
type GroupType int

const (
	GroupTypeGroup     GroupType = 1
	GroupTypeCommunity GroupType = 2
)

// GroupSetting has the group's switches: 1 is on, 0 is off.
type GroupSetting struct {
	BlockName        Int `json:"blockName"`
	SignAdminMsg     Int `json:"signAdminMsg"`
	AddMemberOnly    Int `json:"addMemberOnly"`
	SetTopicOnly     Int `json:"setTopicOnly"`
	EnableMsgHistory Int `json:"enableMsgHistory"`
	JoinAppr         Int `json:"joinAppr"`
	LockCreatePost   Int `json:"lockCreatePost"`
	LockCreatePoll   Int `json:"lockCreatePoll"`
	LockSendMsg      Int `json:"lockSendMsg"`
	LockViewMember   Int `json:"lockViewMember"`
	BannFeature      Int `json:"bannFeature"`
	DirtyMedia       Int `json:"dirtyMedia"`
	BanDuration      Int `json:"banDuration"`
}

// GroupTopicType is what was pinned.
type GroupTopicType int

const (
	GroupTopicNote    GroupTopicType = 0
	GroupTopicMessage GroupTopicType = 2
	GroupTopicPoll    GroupTopicType = 3
)

// GroupTopic is something pinned: a note, a message, a poll.
type GroupTopic struct {
	Type       Int       `json:"type"`
	Color      Int       `json:"color"`
	Emoji      string    `json:"emoji"`
	StartTime  Timestamp `json:"startTime"`
	Duration   Int       `json:"duration"`
	Params     JSONText  `json:"params"`
	ID         ID        `json:"id"`
	CreatorID  ID        `json:"creatorId"`
	CreateTime Timestamp `json:"createTime"`
	EditorID   ID        `json:"editorId"`
	EditTime   Timestamp `json:"editTime"`
	Repeat     Int       `json:"repeat"`
	Action     Int       `json:"action"`
}

// GroupCurrentMem is a member in a group's information.
type GroupCurrentMem struct {
	ID            ID     `json:"id"`
	DName         string `json:"dName"`
	ZaloName      string `json:"zaloName"`
	Avatar        string `json:"avatar"`
	Avatar25      string `json:"avatar_25"`
	AccountStatus Int    `json:"accountStatus"`
	Type          Int    `json:"type"`
}

// GroupExtraInfo has further switches of a group.
type GroupExtraInfo struct {
	EnableMediaStore Int `json:"enable_media_store"`
}

// GroupInfo is what Zalo knows about a group.
type GroupInfo struct {
	GroupID       ID                `json:"groupId"`
	Name          string            `json:"name"`
	Desc          string            `json:"desc"`
	Type          Int               `json:"type"`
	CreatorID     ID                `json:"creatorId"`
	Version       ID                `json:"version"`
	Avt           string            `json:"avt"`
	FullAvt       string            `json:"fullAvt"`
	MemberIDs     []ID              `json:"memberIds"`
	AdminIDs      []ID              `json:"adminIds"`
	CurrentMems   []GroupCurrentMem `json:"currentMems"`
	UpdateMems    []json.RawMessage `json:"updateMems"`
	Admins        []json.RawMessage `json:"admins"`
	HasMoreMember Int               `json:"hasMoreMember"`
	SubType       Int               `json:"subType"`
	TotalMember   Int               `json:"totalMember"`
	MaxMember     Int               `json:"maxMember"`
	Setting       GroupSetting      `json:"setting"`
	CreatedTime   Timestamp         `json:"createdTime"`
	Visibility    Int               `json:"visibility"`
	GlobalID      ID                `json:"globalId"`
	// E2EE is 1 for an end-to-end encrypted group.
	E2EE      Int            `json:"e2ee"`
	ExtraInfo GroupExtraInfo `json:"extraInfo"`
}
