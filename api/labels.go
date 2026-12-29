package api

import (
	"context"

	"github.com/panoti/zca-go/model"
)

// Labels are all labels for chats.
type Labels struct {
	LabelData      []model.LabelData
	Version        int
	LastUpdateTime model.Timestamp
}

type labelsAnswer struct {
	LabelData      unpacked[[]model.LabelData] `json:"labelData"`
	Version        model.Int                   `json:"version"`
	LastUpdateTime model.Timestamp             `json:"lastUpdateTime"`
}

func (a labelsAnswer) labels() Labels {
	return Labels{LabelData: a.LabelData.value, Version: int(a.Version), LastUpdateTime: a.LastUpdateTime}
}

// GetLabels returns our labels for chats.
func (c *Client) GetLabels(ctx context.Context) (Labels, error) {
	answer, err := invoke[labelsAnswer](ctx, c, call{service: "label", path: "/api/convlabel/get", params: map[string]any{"imei": c.s.IMEI}})
	return answer.labels(), err
}

// UpdateLabels writes all labels. version is the one that GetLabels returned.
func (c *Client) UpdateLabels(ctx context.Context, labels []model.LabelData, version int) (Labels, error) {
	answer, err := invoke[labelsAnswer](ctx, c, call{service: "label", path: "/api/convlabel/update", post: true, params: map[string]any{
		"labelData": jsonText(labels), "version": version, "imei": c.s.IMEI,
	}})
	return answer.labels(), err
}
