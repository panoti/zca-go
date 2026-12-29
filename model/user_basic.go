package model

// UserBasic is what a search for a person returns.
type UserBasic struct {
	Avatar      string           `json:"avatar"`
	Cover       string           `json:"cover"`
	Status      string           `json:"status"`
	Gender      Int              `json:"gender"`
	Dob         Int              `json:"dob"`
	SDob        string           `json:"sdob"`
	GlobalID    ID               `json:"globalId"`
	BizPkg      ZBusinessPackage `json:"bizPkg"`
	UID         ID               `json:"uid"`
	ZaloName    string           `json:"zalo_name"`
	DisplayName string           `json:"display_name"`
}

// UserSetting are the settings of our account. UpdateSettingsType says what the numbers mean.
type UserSetting struct {
	AddFriendViaContact      Int `json:"add_friend_via_contact"`
	DisplayOnRecommendFriend Int `json:"display_on_recommend_friend"`
	AddFriendViaGroup        Int `json:"add_friend_via_group"`
	AddFriendViaQR           Int `json:"add_friend_via_qr"`
	QuickMessageStatus       Int `json:"quick_message_status"`
	ShowOnlineStatus         Int `json:"show_online_status"`
	AcceptStrangerCall       Int `json:"accept_stranger_call"`
	ArchivedChatStatus       Int `json:"archived_chat_status"`
	ReceiveMessage           Int `json:"receive_message"`
	AddFriendViaPhone        Int `json:"add_friend_via_phone"`
	DisplaySeenStatus        Int `json:"display_seen_status"`
	ViewBirthday             Int `json:"view_birthday"`
	Setting2FAStatus         Int `json:"setting_2FA_status"`
}
