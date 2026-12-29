package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestSendReport(t *testing.T) {
	compareCall(t, "sendReport", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct {
			Reason  ReportReason
			Content string
		}](a, 0)
		_, err := c.SendReport(ctx, p.Reason, p.Content, arg[model.ID](a, 1), arg[model.ThreadType](a, 2))
		return err
	})
}
