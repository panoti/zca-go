package api

import (
	"cmp"
	"context"
	"strconv"
	"time"

	"github.com/panoti/zca-go/model"
)

// MuteEntry is a chat without notifications. Duration is in seconds, -1 means forever.
type MuteEntry struct {
	ID          model.ID        `json:"id"`
	Duration    model.Int       `json:"duration"`
	StartTime   model.Timestamp `json:"startTime"`
	SystemTime  model.Timestamp `json:"systemTime"`
	CurrentTime model.Timestamp `json:"currentTime"`
	MuteMode    model.Int       `json:"muteMode"`
}

// Until is when the notifications come back. The zero time means never.
func (e MuteEntry) Until() time.Time { return muteEnd(e.SystemTime, e.Duration) }

// muteEnd adds the length of a mute to its start, both in seconds.
func muteEnd(start model.Timestamp, duration model.Int) time.Time {
	seconds, err := strconv.ParseInt(string(start), 10, 64)
	if duration < 0 || err != nil {
		return time.Time{}
	}
	return time.Unix(seconds+int64(duration), 0)
}

// Mutes are the chats without notifications.
type Mutes struct {
	ChatEntries      []MuteEntry `json:"chatEntries"`
	GroupChatEntries []MuteEntry `json:"groupChatEntries"`
}

// GetMute returns the chats without notifications.
func (c *Client) GetMute(ctx context.Context) (Mutes, error) {
	return invoke[Mutes](ctx, c, call{service: "profile", path: "/api/social/profile/getmute", params: map[string]any{"imei": c.s.IMEI}})
}

// MuteDuration is how long a chat stays silent, in seconds.
type MuteDuration int

const (
	// MuteForever is also what 0 means.
	MuteForever   MuteDuration = -1
	MuteOneHour   MuteDuration = 3600
	MuteFourHours MuteDuration = 14400
	// MuteUntil8AM is until the next 8 in the morning, in the time zone of this computer.
	MuteUntil8AM MuteDuration = -8
)

// MuteAction turns the silence on or off.
type MuteAction int

const (
	// MuteOn is also what 0 means.
	MuteOn  MuteAction = 1
	MuteOff MuteAction = 3
)

// SetMuteOptions say what SetMute does. Empty means: silent forever.
type SetMuteOptions struct {
	Duration MuteDuration
	Action   MuteAction
}

// SetMute turns the notifications of a chat off or on.
func (c *Client) SetMute(ctx context.Context, options SetMuteOptions, threadID model.ID, threadType model.ThreadType) error {
	now := c.s.Now().In(time.Local)
	duration, action := cmp.Or(options.Duration, MuteForever), cmp.Or(options.Action, MuteOn)
	if action == MuteOff {
		duration = MuteForever
	} else if duration == MuteUntil8AM {
		day := now.Day()
		if now.Hour() >= 8 {
			day++
		}
		duration = MuteDuration(time.Date(now.Year(), now.Month(), day, 8, 0, 0, 0, time.Local).Sub(now) / time.Second)
	}
	return c.do(ctx, call{service: "profile", path: "/api/social/profile/setmute", post: true, params: map[string]any{
		"toid":      threadID,
		"duration":  duration,
		"action":    action,
		"startTime": now.Unix(),
		"muteType":  1 + oneIf(threadType != model.ThreadUser),
		"imei":      c.s.IMEI,
	}})
}
