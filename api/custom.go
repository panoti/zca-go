package api

import (
	"context"
	"encoding/json"
)

// CustomCall is a call that this library does not have.
type CustomCall struct {
	// Service is the name in Zalo's list of addresses, such as "chat" or "group".
	Service string
	Path    string
	// Post sends Params in the body, otherwise they are part of the address.
	Post  bool
	Query map[string]string
	// Params are encrypted. nil sends none.
	Params any
}

// Custom makes a call that this library does not have, and returns the decrypted answer.
func (c *Client) Custom(ctx context.Context, custom CustomCall) (json.RawMessage, error) {
	return invoke[json.RawMessage](ctx, c, call{
		service: custom.Service, path: custom.Path, post: custom.Post, query: custom.Query, params: custom.Params,
	})
}
