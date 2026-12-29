package api

import (
	"context"

	"github.com/panoti/zca-go/model"
)

// FriendRecommendationsType tells a suggestion from a friend request.
type FriendRecommendationsType int

const (
	RecommendedFriend     FriendRecommendationsType = 1
	ReceivedFriendRequest FriendRecommendationsType = 2
)

// FriendRecommendation is a person Zalo suggests, or one who wants to be our friend.
type FriendRecommendation struct {
	UserID      model.ID        `json:"userId"`
	ZaloName    string          `json:"zaloName"`
	DisplayName string          `json:"displayName"`
	Avatar      string          `json:"avatar"`
	PhoneNumber model.ID        `json:"phoneNumber"`
	Status      string          `json:"status"`
	Gender      model.Int       `json:"gender"`
	Dob         model.Int       `json:"dob"`
	Type        model.Int       `json:"type"`
	RecommType  model.Int       `json:"recommType"` // a FriendRecommendationsType
	RecommSrc   model.Int       `json:"recommSrc"`
	RecommTime  model.Timestamp `json:"recommTime"`
	RecommInfo  struct {
		SuggestWay model.Int `json:"suggestWay"`
		Source     model.Int `json:"source"`
		Message    string    `json:"message"`
		CustomText string    `json:"customText"`
	} `json:"recommInfo"`
	BizPkg          model.ZBusinessPackage `json:"bizPkg"`
	IsSeenFriendReq model.Int              `json:"isSeenFriendReq"`
}

// FriendRecommendationsResponse is the answer of GetFriendRecommendations.
type FriendRecommendationsResponse struct {
	ExpiredDuration       model.Int `json:"expiredDuration"`
	CollapseMsgListConfig struct {
		CollapseID    model.Int `json:"collapseId"`
		CollapseXItem model.Int `json:"collapseXItem"`
		CollapseYItem model.Int `json:"collapseYItem"`
	} `json:"collapseMsgListConfig"`
	RecommItems []struct {
		RecommItemType model.Int            `json:"recommItemType"`
		DataInfo       FriendRecommendation `json:"dataInfo"`
	} `json:"recommItems"`
}

// GetFriendRecommendations returns the friend requests we got and the people Zalo suggests.
func (c *Client) GetFriendRecommendations(ctx context.Context) (FriendRecommendationsResponse, error) {
	return invoke[FriendRecommendationsResponse](ctx, c, call{
		service: "friend", path: "/api/friend/recommendsv2/list", params: map[string]any{"imei": c.s.IMEI},
	})
}
