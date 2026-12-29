package api

import (
	"context"
	"encoding/json"

	"github.com/panoti/zca-go/model"
)

// LinkedDevices are the devices of our account.
type LinkedDevices struct {
	MasterID     model.ID          `json:"masterId"`
	EncIdentity  string            `json:"encIdentity"`
	LastUpdateTS model.Timestamp   `json:"lastUpdateTs"`
	EncSignature string            `json:"encSignature"`
	Companions   []json.RawMessage `json:"companions"`
}

// GetListDevice returns the devices of our account.
func (c *Client) GetListDevice(ctx context.Context) (LinkedDevices, error) {
	answer, err := invoke[struct {
		Devices LinkedDevices `json:"devices"`
	}](ctx, c, call{service: "aext", path: "/api/devices/linked", params: map[string]any{"imei": c.s.IMEI}})
	return answer.Devices, err
}

const settingsAddress = "https://wpa.chat.zalo.me"

// GetSettings returns the settings of our account.
func (c *Client) GetSettings(ctx context.Context) (model.UserSetting, error) {
	return invoke[model.UserSetting](ctx, c, call{service: settingsAddress, path: "/api/setting/me", params: map[string]any{}})
}

// UpdateSettingsType is one setting of our account.
type UpdateSettingsType string

// For all settings without a comment, 0 is off and 1 is on.
const (
	// SettingViewBirthday: 0 hides it, 1 shows all of it, 2 shows day and month.
	SettingViewBirthday      UpdateSettingsType = "view_birthday"
	SettingShowOnlineStatus  UpdateSettingsType = "show_online_status"
	SettingDisplaySeenStatus UpdateSettingsType = "display_seen_status"
	// SettingReceiveMessage: 1 is everyone, 2 only friends.
	SettingReceiveMessage UpdateSettingsType = "receive_message"
	// SettingAcceptCall: 2 is only friends, 3 everyone, 4 friends and people who wrote to us.
	SettingAcceptCall               UpdateSettingsType = "accept_stranger_call"
	SettingAddFriendViaPhone        UpdateSettingsType = "add_friend_via_phone"
	SettingAddFriendViaQR           UpdateSettingsType = "add_friend_via_qr"
	SettingAddFriendViaGroup        UpdateSettingsType = "add_friend_via_group"
	SettingAddFriendViaContact      UpdateSettingsType = "add_friend_via_contact"
	SettingDisplayOnRecommendFriend UpdateSettingsType = "display_on_recommend_friend"
	SettingArchivedChat             UpdateSettingsType = "archivedChatStatus"
	SettingQuickMessage             UpdateSettingsType = "quickMessageStatus"
)

// UpdateSettings changes one setting of our account.
func (c *Client) UpdateSettings(ctx context.Context, setting UpdateSettingsType, value int) error {
	return c.do(ctx, call{service: settingsAddress, path: "/api/setting/update", params: map[string]any{string(setting): value}})
}
