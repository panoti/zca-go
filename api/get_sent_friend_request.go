package api

import (
	"context"

	"github.com/panoti/zca-go/model"
)

// SentFriendRequest is a friend request we sent.
type SentFriendRequest struct {
	UserID      model.ID               `json:"userId"`
	ZaloName    string                 `json:"zaloName"`
	DisplayName string                 `json:"displayName"`
	Avatar      string                 `json:"avatar"`
	GlobalID    model.ID               `json:"globalId"`
	BizPkg      model.ZBusinessPackage `json:"bizPkg"`
	FReqInfo    struct {
		Message string          `json:"message"`
		Src     model.Int       `json:"src"`
		Time    model.Timestamp `json:"time"`
	} `json:"fReqInfo"`
}

// GetSentFriendRequest returns the friend requests we sent that are still open, by user id. Zalo may answer with error 112
// if there are none.
func (c *Client) GetSentFriendRequest(ctx context.Context) (map[model.ID]SentFriendRequest, error) {
	return invoke[map[model.ID]SentFriendRequest](ctx, c, call{
		service: "friend", path: "/api/friend/requested/list", params: map[string]any{"imei": c.s.IMEI},
	})
}
