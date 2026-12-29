package api

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/panoti/zca-go/model"
)

// CreateGroupOptions describe a new group.
type CreateGroupOptions struct {
	// Name is the time in milliseconds if empty.
	Name    string
	Members []model.ID
	// Avatar is the picture of the group, or nil.
	Avatar *model.AttachmentSource
}

// CreateGroupResponse is the new group.
type CreateGroupResponse struct {
	GroupType     model.Int       `json:"groupType"`
	SuccessMember []model.ID      `json:"sucessMembers"` // Zalo's own spelling
	GroupID       model.ID        `json:"groupId"`
	ErrorMembers  []model.ID      `json:"errorMembers"`
	ErrorData     json.RawMessage `json:"error_data"`
}

// CreateGroup makes a group. If only its picture could not be set, both the group and an error are returned.
func (c *Client) CreateGroup(ctx context.Context, options CreateGroupOptions) (CreateGroupResponse, error) {
	if len(options.Members) == 0 {
		return CreateGroupResponse{}, errors.New("zalo: a group needs at least one member")
	}
	types := make([]int, len(options.Members))
	for i := range types {
		types[i] = -1
	}
	id := c.s.NewClientID()
	group, err := invoke[CreateGroupResponse](ctx, c, call{
		service: "group", path: "/api/group/create/v2", post: true, inAddress: true, params: map[string]any{
			"clientId":     id,
			"gname":        cmp.Or(options.Name, strconv.FormatInt(id, 10)),
			"gdesc":        nil,
			"members":      options.Members,
			"membersTypes": types,
			"nameChanged":  oneIf(options.Name != ""),
			"createLink":   1,
			"clientLang":   c.s.Language,
			"imei":         c.s.IMEI,
			"zsource":      601,
		},
	})
	if err == nil && options.Avatar != nil {
		if err = c.ChangeGroupAvatar(ctx, *options.Avatar, group.GroupID); err != nil {
			err = fmt.Errorf("zalo: the group was made, but not its picture: %w", err)
		}
	}
	return group, err
}
