package api

import (
	"cmp"
	"context"
	"fmt"
	"net/http"

	"github.com/panoti/zca-go/internal/session"
	"github.com/panoti/zca-go/model"
)

// SendVideoOptions describe a video. It must be on a server that Zalo can reach.
type SendVideoOptions struct {
	Msg          string
	VideoURL     string
	ThumbnailURL string
	// Duration is in milliseconds.
	Duration int
	// Width and Height are 1280 x 720 if not set.
	Width, Height int
	// TTL is the time in milliseconds after which the message disappears. 0 means never.
	TTL int
}

// SendVideo sends a video to a chat by its address. To send a file, use the Attachments of SendMessage.
func (c *Client) SendVideo(ctx context.Context, options SendVideoOptions, threadID model.ID, threadType model.ThreadType) (SendMessageResult, error) {
	size, err := c.remoteSize(ctx, options.VideoURL)
	if err != nil {
		return SendMessageResult{}, err
	}
	return c.forward(ctx, threadID, threadType, map[string]any{
		"ttl": options.TTL, "zsource": 704, "msgType": 5,
		"msgInfo": jsonText(map[string]any{
			"videoUrl": options.VideoURL,
			"thumbUrl": options.ThumbnailURL,
			"duration": options.Duration,
			"width":    cmp.Or(options.Width, 1280),
			"height":   cmp.Or(options.Height, 720),
			"fileSize": size,
			"properties": map[string]any{
				"color": -1, "size": -1, "type": 1003, "subType": 0,
				"ext": map[string]any{"sSrcType": -1, "sSrcStr": "", "msg_warning_type": 0},
			},
			"title": options.Msg,
		}),
	}, true)
}

// SendVoiceOptions describe a voice message. It must be on a server that Zalo can reach.
type SendVoiceOptions struct {
	VoiceURL string
	// TTL is the time in milliseconds after which the message disappears. 0 means never.
	TTL int
}

// SendVoice sends a voice message to a chat by its address.
func (c *Client) SendVoice(ctx context.Context, options SendVoiceOptions, threadID model.ID, threadType model.ThreadType) (SendMessageResult, error) {
	size, err := c.remoteSize(ctx, options.VoiceURL)
	if err != nil {
		return SendMessageResult{}, err
	}
	return c.forward(ctx, threadID, threadType, map[string]any{
		"ttl": options.TTL, "zsource": -1, "msgType": 3,
		"msgInfo": jsonText(map[string]any{"voiceUrl": options.VoiceURL, "m4aUrl": options.VoiceURL, "fileSize": size}),
	}, true)
}

// remoteSize returns how large a file on another server is, or 0 if the server does not say.
func (c *Client) remoteSize(ctx context.Context, address string) (int64, error) {
	answer, err := c.s.Do(ctx, session.Request{Method: http.MethodHead, URL: address, Bare: true})
	if err != nil {
		return 0, fmt.Errorf("zalo: cannot reach the file to send: %w", err)
	}
	if answer.Check() != nil {
		return 0, nil
	}
	return max(answer.Length, 0), nil
}
