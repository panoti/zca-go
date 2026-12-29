package api

import (
	"cmp"
	"context"
	"errors"
	"strings"

	"github.com/panoti/zca-go/model"
)

// GetCloudMessageOptions are optional.
type GetCloudMessageOptions struct {
	// LastMsgID asks for messages older than this one: LastMsgID of the previous page. Empty means the newest.
	LastMsgID model.ID
	// IsOld is IsOld of the previous page. It picks the storage for old messages.
	IsOld bool
	// LocalMsgIDs are messages of this range that are already known.
	LocalMsgIDs []model.ID
	// IsOA is for the chat with oneself, "Cloud của tôi".
	IsOA bool
}

// GetCloudMessageResponse is one page, up to 50 messages.
type GetCloudMessageResponse struct {
	Messages  []*model.Message
	LastMsgID model.ID
	MinMsgID  model.ID
	MaxMsgID  model.ID
	MsgJumpID model.ID
	// HasMore says whether there are older messages. Ask for the next page only if it is true.
	HasMore bool
	// IsOld belongs into the options for the next page. It doesn't say whether there is one.
	IsOld bool
	// IsFiltered together with no messages means: stop.
	IsFiltered           bool
	IsFilteredByPhase    bool
	IsFilteredByTimeJoin bool
	RootMsgID            model.ID
	IsRootDel            bool
	TSJoinGroup          model.Timestamp
}

// GetCloudMessage returns messages of a group from Zalo's servers, the newest page first. Error code -69 means there is
// nothing more to load.
func (c *Client) GetCloudMessage(ctx context.Context, groupID model.ID, options GetCloudMessageOptions) (GetCloudMessageResponse, error) {
	groupID = model.ID(strings.TrimPrefix(string(groupID), "g"))
	if groupID == "" {
		return GetCloudMessageResponse{}, errors.New("zalo: no group id given")
	}
	params := map[string]any{
		"groupId":     groupID,
		"globalMsgId": cmp.Or(options.LastMsgID, "0"),
		"count":       50,
		"msgIds":      append([]model.ID{}, options.LocalMsgIDs...),
		"imei":        c.s.IMEI,
		"src":         1, // the newest messages
	}
	if options.LastMsgID != "" {
		params["src"] = 3 // older messages
	}
	if options.IsOA {
		params["isOA"] = 1
	}
	path := "/api/cm/getrecentv2"
	if options.IsOld {
		path = "/api/cm/getoldv2"
	}
	raw, err := invoke[struct {
		GroupMsgs            []model.MessageData `json:"groupMsgs"`
		LastMsgID            model.ID            `json:"lastMsgId"`
		MinMsgID             model.ID            `json:"minMsgId"`
		MaxMsgID             model.ID            `json:"maxMsgId"`
		MsgJumpID            model.ID            `json:"msgJumpId"`
		HasMore              model.Int           `json:"hasMore"`
		IsOld                model.Int           `json:"isOld"`
		IsFiltered           model.Int           `json:"isFiltered"`
		IsFilteredByPhase    model.Int           `json:"isFilteredByPhase"`
		IsFilteredByTimeJoin model.Int           `json:"isFilteredByTimeJoin"`
		RootMsgID            model.ID            `json:"rootMsgId"`
		IsRootDel            model.Int           `json:"isRootDel"`
		TSJoinGroup          model.Timestamp     `json:"tsJoinGroup"`
	}](ctx, c, call{service: "group_cloud_message", path: path, query: map[string]string{"nretry": "0"}, params: params})
	if err != nil {
		return GetCloudMessageResponse{}, err
	}
	page := GetCloudMessageResponse{
		LastMsgID: raw.LastMsgID, MinMsgID: raw.MinMsgID, MaxMsgID: raw.MaxMsgID, MsgJumpID: raw.MsgJumpID,
		HasMore: raw.HasMore == 1, IsOld: raw.IsOld == 1, IsFiltered: raw.IsFiltered == 1,
		IsFilteredByPhase: raw.IsFilteredByPhase == 1, IsFilteredByTimeJoin: raw.IsFilteredByTimeJoin == 1,
		RootMsgID: raw.RootMsgID, IsRootDel: raw.IsRootDel == 1, TSJoinGroup: raw.TSJoinGroup,
	}
	for _, data := range raw.GroupMsgs {
		page.Messages = append(page.Messages, model.NewMessage(c.s.UID, data, model.ThreadGroup))
	}
	return page, nil
}
