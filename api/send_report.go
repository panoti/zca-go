package api

import (
	"context"
	"strconv"

	"github.com/panoti/zca-go/model"
)

// ReportReason is why we report a chat to Zalo.
type ReportReason int

const (
	// ReportOther needs a text.
	ReportOther     ReportReason = 0
	ReportSensitive ReportReason = 1
	ReportAnnoy     ReportReason = 2
	ReportFraud     ReportReason = 3
)

// SendReport reports a person or a group to Zalo. content is only for ReportOther. It returns the id of the report.
func (c *Client) SendReport(ctx context.Context, reason ReportReason, content string, threadID model.ID, threadType model.ThreadType) (reportID model.ID, err error) {
	request := call{service: "profile", path: "/api/report/abuse-v2", post: true}
	if threadType == model.ThreadGroup {
		request.path = "/api/social/profile/reportabuse"
		if reason != ReportOther {
			content = ""
		}
		request.params = map[string]any{"uidTo": threadID, "type": 14, "reason": reason, "content": content, "imei": c.s.IMEI}
	} else {
		params := map[string]any{"idTo": threadID, "objId": "person.profile", "reason": strconv.Itoa(int(reason))}
		if reason == ReportOther {
			params["content"] = content
		}
		request.params = params
	}
	answer, err := invoke[struct {
		ReportID model.ID `json:"reportId"`
	}](ctx, c, request)
	return answer.ReportID, err
}
