package api

import (
	"context"
	"testing"
)

func TestGetLabels(t *testing.T) {
	compareCall(t, "getLabels", func(ctx context.Context, c *Client, a arguments) error {
		labels, err := c.GetLabels(ctx)
		if len(labels.LabelData) != 1 || labels.LabelData[0].Text != "Work" || labels.Version != 3 {
			t.Error("the labels are not unpacked:", labels)
		}
		return err
	})
}
