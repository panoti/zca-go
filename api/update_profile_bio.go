package api

import (
	"context"
)

// UpdateProfileBio changes the line under our name.
func (c *Client) UpdateProfileBio(ctx context.Context, status string) error {
	// zca-js sends the parameters twice, in the address and in the body.
	return c.do(ctx, call{
		service: "profile", path: "/api/social/profile/status", post: true, both: true, params: map[string]any{"status": status},
	})
}
