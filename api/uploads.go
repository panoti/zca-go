package api

import (
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/panoti/zca-go/errs"
	"github.com/panoti/zca-go/internal/media"
	"github.com/panoti/zca-go/internal/session"
	"github.com/panoti/zca-go/model"
)

const (
	// uploadTimeout is how long sending one part of a file may take.
	uploadTimeout = 5 * time.Minute
	// arrivalTimeout is how long Zalo may take to say that a file has arrived.
	arrivalTimeout = 2 * time.Minute
	// maxEarly is how many files nobody asked about are remembered. Files sent from another device also end up here.
	maxEarly = 100
)

// uploads knows which files have arrived at Zalo. Zalo says so over the live connection, sometimes before the answer to
// the upload itself.
type uploads struct {
	mu      sync.Mutex
	waiting map[model.ID]chan string
	early   map[model.ID]string
	order   []model.ID
}

func (u *uploads) arrived(id model.ID, url string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if answer := u.waiting[id]; answer != nil {
		delete(u.waiting, id)
		answer <- url
		return
	}
	if u.early == nil {
		u.early = map[model.ID]string{}
	}
	if _, known := u.early[id]; !known {
		u.order = append(u.order, id)
	}
	u.early[id] = url
	if len(u.order) > maxEarly {
		delete(u.early, u.order[0])
		u.order = u.order[1:]
	}
}

// wait returns the address of a file once it has arrived.
func (u *uploads) wait(ctx context.Context, id model.ID) (string, error) {
	u.mu.Lock()
	if url, ok := u.early[id]; ok {
		delete(u.early, id)
		u.order = slices.DeleteFunc(u.order, func(each model.ID) bool { return each == id })
		u.mu.Unlock()
		return url, nil
	}
	if u.waiting == nil {
		u.waiting = map[model.ID]chan string{}
	}
	answer := make(chan string, 1)
	u.waiting[id] = answer
	u.mu.Unlock()

	late := time.NewTimer(arrivalTimeout)
	defer late.Stop()
	var err error
	select {
	case url := <-answer:
		return url, nil
	case <-ctx.Done():
		err = ctx.Err()
	case <-late.C:
		err = errors.New("zalo: Zalo did not say that the file has arrived")
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	delete(u.waiting, id)
	return "", err
}

// needListening is the check before an upload that ends with a word from Zalo over the live connection.
func (c *Client) needListening() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.live == nil {
		return errs.ErrNotListening
	}
	return nil
}

// imageSize returns the size of a picture, read from its data if it was not given.
func imageSize(source model.AttachmentSource) (width, height int, err error) {
	if source.Width > 0 && source.Height > 0 {
		return source.Width, source.Height, nil
	}
	width, height, ok := media.ImageSize(source.Data)
	if !ok {
		return 0, 0, fmt.Errorf("zalo: cannot read the size of the picture %q; set Width and Height", source.Name)
	}
	return width, height, nil
}

// extension returns the ending of a file name in small letters, without the dot.
func extension(name string) string {
	return strings.ToLower(strings.TrimPrefix(path.Ext(name), "."))
}

// chunk is a part of a file as Zalo wants it.
func chunk(name string, data []byte) *session.File {
	return &session.File{Field: "chunkContent", Name: name, ContentType: "application/octet-stream", Data: data}
}
