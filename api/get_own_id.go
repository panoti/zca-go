package api

import "github.com/panoti/zca-go/model"

// GetOwnID returns the id of the logged-in account.
func (c *Client) GetOwnID() model.ID { return c.s.UID }
