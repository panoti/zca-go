package api

import (
	"context"

	"github.com/panoti/zca-go/model"
)

// UpdateProfilePayload is what UpdateProfile writes.
type UpdateProfilePayload struct {
	Name string
	// Dob is the birthday, such as "2000-12-31".
	Dob    string
	Gender model.Gender
	// Biz is for business accounts. Without the category there, Zalo removes the one that is set.
	Biz UpdateProfileBiz
}

// UpdateProfileBiz is the business part. A nil field stays as it is.
type UpdateProfileBiz struct {
	Category    *model.BusinessCategory `json:"cate,omitempty"`
	Description *string                 `json:"desc,omitempty"`
	Address     *string                 `json:"addr,omitempty"`
	Website     *string                 `json:"website,omitempty"`
	Email       *string                 `json:"email,omitempty"`
}

// UpdateProfile changes the name, birthday and gender of our account.
func (c *Client) UpdateProfile(ctx context.Context, payload UpdateProfilePayload) error {
	return c.do(ctx, call{service: "profile", path: "/api/social/profile/update", post: true, params: map[string]any{
		"profile":  jsonText(map[string]any{"name": payload.Name, "dob": payload.Dob, "gender": payload.Gender}),
		"biz":      jsonText(payload.Biz),
		"language": c.s.Language,
	}})
}
