package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestUpdateProfile(t *testing.T) {
	compareCall(t, "updateProfile", func(ctx context.Context, c *Client, a arguments) error {
		var p struct {
			Profile UpdateProfilePayload
			Biz     struct {
				Category                             *model.BusinessCategory `json:"cate"`
				Description, Address, Website, Email *string
			}
		}
		a.read(0, &p)
		p.Profile.Biz = UpdateProfileBiz(p.Biz)
		return c.UpdateProfile(ctx, p.Profile)
	})
}
