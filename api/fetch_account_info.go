package api

import (
	"context"

	"github.com/panoti/zca-go/model"
)

// FetchAccountInfoResponse is the answer of FetchAccountInfo.
type FetchAccountInfoResponse struct {
	Profile model.User `json:"profile"`
}

// FetchAccountInfo returns the own profile.
func (c *Client) FetchAccountInfo(ctx context.Context) (FetchAccountInfoResponse, error) {
	return invoke[FetchAccountInfoResponse](ctx, c, call{service: "profile", path: "/api/social/profile/me-v2"})
}
