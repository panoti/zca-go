package api

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestSetMute(t *testing.T) {
	compareCall(t, "setMute", func(ctx context.Context, c *Client, a arguments) error {
		var options struct {
			Duration json.RawMessage
			Action   MuteAction
		}
		a.read(0, &options)
		p := SetMuteOptions{Action: options.Action}
		if string(options.Duration) == `"until8AM"` {
			p.Duration = MuteUntil8AM
		} else if options.Duration != nil {
			_ = json.Unmarshal(options.Duration, &p.Duration)
		}
		return c.SetMute(ctx, p, arg[model.ID](a, 1), arg[model.ThreadType](a, 2))
	})
}
