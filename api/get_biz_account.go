package api

import (
	"context"

	"github.com/panoti/zca-go/model"
)

// BizAccount is the business part of an account.
type BizAccount struct {
	Biz *struct {
		Desc    string    `json:"desc"`
		Cate    model.Int `json:"cate"` // a model.BusinessCategory
		Addr    string    `json:"addr"`
		Website string    `json:"website"`
		Email   string    `json:"email"`
	} `json:"biz"`
	SettingStartPage *struct {
		EnableBizLabel model.Int `json:"enable_biz_label"`
		EnableCate     model.Int `json:"enable_cate"`
		EnableAdd      model.Int `json:"enable_add"`
		CtaProfile     model.Int `json:"cta_profile"`
		// CtaCatalog comes after "https://catalog.zalo.me/".
		CtaCatalog string `json:"cta_catalog"`
	} `json:"setting_start_page"`
	PkgID model.Int `json:"pkgId"`
}

// GetBizAccount returns the business part of a person's account.
func (c *Client) GetBizAccount(ctx context.Context, friendID model.ID) (BizAccount, error) {
	return invoke[BizAccount](ctx, c, call{
		service: "profile", path: "/api/social/friend/get-bizacc", post: true, params: map[string]any{"fid": friendID},
	})
}
