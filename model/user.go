package model

import "encoding/json"

// ZBusinessPackage is the business plan of an account, if it has one.
type ZBusinessPackage struct {
	Label map[string]string `json:"label,omitempty"`
	PkgID Int               `json:"pkgId"`
}

// User is a person's profile.
type User struct {
	UserID         ID               `json:"userId"`
	Username       string           `json:"username"`
	DisplayName    string           `json:"displayName"`
	ZaloName       string           `json:"zaloName"`
	Avatar         string           `json:"avatar"`
	BgAvatar       string           `json:"bgavatar"`
	Cover          string           `json:"cover"`
	Gender         Int              `json:"gender"`
	Dob            Int              `json:"dob"`
	SDob           string           `json:"sdob"`
	Status         string           `json:"status"`
	PhoneNumber    ID               `json:"phoneNumber"`
	IsFr           Int              `json:"isFr"`
	IsBlocked      Int              `json:"isBlocked"`
	LastActionTime Timestamp        `json:"lastActionTime"`
	LastUpdateTime Timestamp        `json:"lastUpdateTime"`
	IsActive       Int              `json:"isActive"`
	Key            Int              `json:"key"`
	Type           Int              `json:"type"`
	IsActivePC     Int              `json:"isActivePC"`
	IsActiveWeb    Int              `json:"isActiveWeb"`
	IsValid        Int              `json:"isValid"`
	UserKey        ID               `json:"userKey"`
	AccountStatus  Int              `json:"accountStatus"`
	OAInfo         json.RawMessage  `json:"oaInfo,omitempty"`
	UserMode       Int              `json:"user_mode"`
	GlobalID       ID               `json:"globalId"`
	BizPkg         ZBusinessPackage `json:"bizPkg"`
	CreatedTS      Timestamp        `json:"createdTs"`
	OAStatus       json.RawMessage  `json:"oa_status,omitempty"`
}

// UnchangedProfile is all Zalo sends for a profile that is the same as the version we named.
type UnchangedProfile struct {
	OAStatus       json.RawMessage `json:"oa_status,omitempty"`
	IsFr           Int             `json:"isFr"`
	IsBlocked      Int             `json:"isBlocked"`
	LastActionTime Timestamp       `json:"lastActionTime"`
}
