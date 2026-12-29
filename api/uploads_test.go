package api

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/panoti/zca-go/model"
)

func TestUploadsWait(t *testing.T) {
	var u uploads
	for i := range maxEarly + 5 {
		u.arrived(model.ID("9990"+strconv.Itoa(i)), "early")
	}
	if len(u.early) != maxEarly || len(u.order) != maxEarly {
		t.Errorf("%d early files are kept", len(u.early))
	}
	if url, err := u.wait(t.Context(), "999050"); url != "early" || err != nil {
		t.Error(url, err)
	}
	go func() {
		for {
			u.mu.Lock()
			waits := u.waiting["9991"] != nil
			u.mu.Unlock()
			if waits {
				u.arrived("9991", "late")
				return
			}
			time.Sleep(time.Millisecond)
		}
	}()
	if url, err := u.wait(t.Context(), "9991"); url != "late" || err != nil {
		t.Error(url, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := u.wait(ctx, "9992"); !errors.Is(err, context.Canceled) || len(u.waiting) != 0 {
		t.Error(err, len(u.waiting))
	}
}
