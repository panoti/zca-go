package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestUpdateLabels(t *testing.T) {
	compareCall(t, "updateLabels", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct {
			LabelData []model.LabelData
			Version   int
		}](a, 0)
		labels, err := c.UpdateLabels(ctx, p.LabelData, p.Version)
		if len(labels.LabelData) != 1 || labels.LabelData[0].Text != "Work" {
			t.Error("the labels are not unpacked:", labels)
		}
		return err
	})
}
