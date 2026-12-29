package api

import (
	"context"

	"github.com/panoti/zca-go/model"
)

// AcceptFriendRequest accepts a person's friend request.
func (c *Client) AcceptFriendRequest(ctx context.Context, friendID model.ID) error {
	return c.do(ctx, call{service: "friend", path: "/api/friend/accept", post: true, params: map[string]any{
		"fid": friendID, "language": c.s.Language,
	}})
}

// RejectFriendRequest declines a person's friend request.
func (c *Client) RejectFriendRequest(ctx context.Context, friendID model.ID) error {
	return c.do(ctx, call{service: "friend", path: "/api/friend/reject", post: true, params: map[string]any{"fid": friendID}})
}

// UndoFriendRequest takes back a friend request we sent.
func (c *Client) UndoFriendRequest(ctx context.Context, friendID model.ID) error {
	return c.do(ctx, call{service: "friend", path: "/api/friend/undo", post: true, params: map[string]any{"fid": friendID}})
}

// SendFriendRequest asks a person to be our friend. Zalo may answer with error 225 (already friends), 215 (they may have
// blocked us) or 222 (they asked us first; this accepts it).
func (c *Client) SendFriendRequest(ctx context.Context, msg string, userID model.ID) error {
	return c.do(ctx, call{service: "friend", path: "/api/friend/sendreq", post: true, params: map[string]any{
		"toid":      userID,
		"msg":       msg,
		"reqsrc":    30,
		"imei":      c.s.IMEI,
		"language":  c.s.Language,
		"srcParams": jsonText(map[string]any{"uidTo": userID}),
	}})
}

// FriendRequestStatus says how we stand with a person. 1 is yes.
type FriendRequestStatus struct {
	AddFriendPrivacy model.Int `json:"addFriendPrivacy"`
	IsSeenFriendReq  model.Int `json:"isSeenFriendReq"`
	IsFriend         model.Int `json:"is_friend"`
	IsRequested      model.Int `json:"is_requested"`
	IsRequesting     model.Int `json:"is_requesting"`
}

// GetFriendRequestStatus says whether a person is a friend, or whether a request is open.
func (c *Client) GetFriendRequestStatus(ctx context.Context, friendID model.ID) (FriendRequestStatus, error) {
	return invoke[FriendRequestStatus](ctx, c, call{
		service: "friend", path: "/api/friend/reqstatus", params: map[string]any{"fid": friendID, "imei": c.s.IMEI},
	})
}
