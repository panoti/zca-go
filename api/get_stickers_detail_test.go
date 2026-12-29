package api

import (
	"context"
	"testing"
)

func TestGetStickersDetail(t *testing.T) {
	compareCall(t, "getStickersDetail", func(ctx context.Context, c *Client, a arguments) error {
		var ids []int
		if string(a.list[0]) == "7" {
			ids = []int{7}
		} else {
			a.read(0, &ids)
		}
		_, err := c.GetStickersDetail(ctx, ids...)
		return err
	})
}
