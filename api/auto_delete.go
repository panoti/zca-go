package api

import (
	"context"

	"github.com/panoti/zca-go/model"
)

// ChatTTL is how long messages stay in a chat before they disappear, in milliseconds.
type ChatTTL int

const (
	TTLNoDelete     ChatTTL = 0
	TTLOneDay       ChatTTL = 86400000
	TTLSevenDays    ChatTTL = 604800000
	TTLFourteenDays ChatTTL = 1209600000
)

// AutoDeleteChat is a chat whose messages disappear.
type AutoDeleteChat struct {
	DestID    model.ID        `json:"destId"`
	IsGroup   model.Int       `json:"isGroup"`
	TTL       model.Int       `json:"ttl"` // a ChatTTL
	CreatedAt model.Timestamp `json:"createdAt"`
}

// GetAutoDeleteChat returns the chats whose messages disappear.
func (c *Client) GetAutoDeleteChat(ctx context.Context) ([]AutoDeleteChat, error) {
	answer, err := invoke[struct {
		Convers []AutoDeleteChat `json:"convers"`
	}](ctx, c, call{service: "conversation", path: "/api/conv/autodelete/getConvers", params: map[string]any{}})
	return answer.Convers, err
}

// UpdateAutoDeleteChat makes the messages of a chat disappear after some time.
func (c *Client) UpdateAutoDeleteChat(ctx context.Context, ttl ChatTTL, threadID model.ID, threadType model.ThreadType) error {
	return c.do(ctx, call{service: "conversation", path: "/api/conv/autodelete/updateConvers", post: true, params: map[string]any{
		"threadId": threadID, "isGroup": oneIf(threadType == model.ThreadGroup), "ttl": ttl, "clientLang": c.s.Language,
	}})
}
