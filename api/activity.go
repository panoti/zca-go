package api

import (
	"cmp"
	"context"

	"github.com/panoti/zca-go/model"
)

// LastOnline is when a person was last online.
type LastOnline struct {
	Settings struct {
		ShowOnlineStatus model.Int `json:"show_online_status"`
	} `json:"settings"`
	LastOnline model.Timestamp `json:"lastOnline"`
}

// LastOnline says when a person was last online, if they show it.
func (c *Client) LastOnline(ctx context.Context, userID model.ID) (LastOnline, error) {
	return invoke[LastOnline](ctx, c, call{service: "profile", path: "/api/social/profile/lastOnline", params: map[string]any{
		"uid": userID, "conv_type": 1, "imei": c.s.IMEI,
	}})
}

// LostFocus tells Zalo that its window went to the background.
func (c *Client) LostFocus(ctx context.Context) error {
	return c.do(ctx, call{service: "profile", path: "/api/social/profile/changefgtobg", post: true, params: map[string]any{}})
}

// KeepAlive tells Zalo that we are still here. It returns the version of Zalo's settings.
func (c *Client) KeepAlive(ctx context.Context) (configVersion int, err error) {
	answer, err := invoke[struct {
		ConfigVersion model.Int `json:"config_vesion"` // Zalo's own spelling
	}](ctx, c, call{service: "chat", path: "/keepalive", plain: true, params: map[string]any{"imei": c.s.IMEI}})
	return int(answer.ConfigVersion), err
}

// UpdateActiveStatus shows us as online or offline.
func (c *Client) UpdateActiveStatus(ctx context.Context, active bool) error {
	path := "/api/social/profile/deactive"
	if active {
		path = "/api/social/profile/ping"
	}
	return c.do(ctx, call{service: "profile", path: path, params: map[string]any{"status": oneIf(active), "imei": c.s.IMEI}})
}

// UpdateLang tells Zalo our language, "VI" or "EN". Empty means "VI". This alone does not change the language of the account.
func (c *Client) UpdateLang(ctx context.Context, language string) error {
	return c.do(ctx, call{service: "profile", path: "/api/social/profile/updatelang", params: map[string]any{
		"language": cmp.Or(language, "VI"),
	}})
}
