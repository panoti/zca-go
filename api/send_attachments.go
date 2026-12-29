package api

import (
	"context"
	"crypto/md5"
	"fmt"
	"path"
	"strconv"
	"strings"

	"github.com/panoti/zca-go/internal/session"
	"github.com/panoti/zca-go/model"
)

// buildAttachments uploads the files and returns the requests that send them.
func (c *Client) buildAttachments(ctx context.Context, content model.MessageContent, threadID model.ID, threadType model.ThreadType) ([]call, error) {
	isGroup := threadType == model.ThreadGroup
	var files, gifs []model.AttachmentSource
	for _, source := range content.Attachments {
		if err := c.checkFile(source); err != nil {
			return nil, err
		}
		if extension(source.Name) == "gif" {
			gifs = append(gifs, source)
		} else {
			files = append(files, source)
		}
	}
	mentions, err := buildMentions(content, isGroup)
	if err != nil {
		return nil, err
	}
	var uploaded []UploadedAttachment
	if len(files) > 0 {
		if uploaded, err = c.UploadAttachment(ctx, files, threadID, threadType); err != nil {
			return nil, err
		}
	}
	base := "/api/message/"
	if isGroup {
		base = "/api/group/"
	}
	var requests []call
	layoutID, inLayout := strconv.FormatInt(c.s.Now().UnixMilli(), 10), 0
	for _, file := range uploaded {
		request := call{service: "file", path: base + "asyncfile/msg", post: true, query: map[string]string{"nretry": "0"}}
		var params map[string]any
		if file.FileType == FileImage {
			request.path = base + "photo_original/send"
			params = c.imageParams(file, content, isGroup)
			if mentions != "" {
				params["mentionInfo"] = mentions
			}
			if len(uploaded) > 1 {
				params["groupLayoutId"], params["isGroupLayout"] = layoutID, 1
				params["idInGroup"], params["totalItemInGroup"] = inLayout, len(uploaded)
				params["extMsgProp"] = jsonText(map[string]any{"groupMediaMsg": map[string]any{"groupLayoutId": layoutID}})
				inLayout++
			}
		} else {
			params = fileParams(file, content)
		}
		addThread(params, threadID, isGroup)
		addUrgency(params, content.Urgency)
		request.params = params
		requests = append(requests, request)
	}
	for _, source := range gifs {
		request, err := c.buildGIF(ctx, source, content, threadID, isGroup)
		if err != nil {
			return nil, err
		}
		request.path = base + "gif"
		requests = append(requests, request)
	}
	return requests, nil
}

func addThread(params map[string]any, threadID model.ID, isGroup bool) {
	if isGroup {
		params["grid"] = threadID
	} else {
		params["toid"] = threadID
	}
}

func (c *Client) imageParams(file UploadedAttachment, content model.MessageContent, isGroup bool) map[string]any {
	params := map[string]any{
		"photoId":  file.PhotoID,
		"clientId": strconv.FormatInt(c.s.NewClientID(), 10),
		"desc":     content.Msg,
		"width":    file.Width,
		"height":   file.Height,
		"rawUrl":   file.NormalURL,
		"hdUrl":    file.HDURL,
		"thumbUrl": file.ThumbURL,
		"hdSize":   strconv.Itoa(file.TotalSize),
		"zsource":  -1,
		"ttl":      content.TTL,
		"jcp":      `{"convertible":"jxl"}`,
	}
	if isGroup {
		params["oriUrl"] = file.NormalURL
	} else {
		params["normalUrl"] = file.NormalURL
	}
	return params
}

func fileParams(file UploadedAttachment, content model.MessageContent) map[string]any {
	return map[string]any{
		"fileId":      file.FileID,
		"checksum":    file.Checksum,
		"checksumSha": "",
		"extention":   strings.TrimPrefix(path.Ext(file.FileName), "."), // Zalo's own spelling
		"totalSize":   file.TotalSize,
		"fileName":    file.FileName,
		"clientId":    file.ClientFileID,
		"fType":       1,
		"fileCount":   0,
		"fdata":       "{}",
		"fileUrl":     file.FileURL,
		"zsource":     -1,
		"ttl":         content.TTL,
	}
}

// buildGIF uploads the still picture of a GIF. The GIF itself is part of the message.
func (c *Client) buildGIF(ctx context.Context, source model.AttachmentSource, content model.MessageContent, threadID model.ID, isGroup bool) (call, error) {
	width, height, err := imageSize(source)
	if err != nil {
		return call{}, err
	}
	thumb, err := invoke[struct {
		URL string `json:"url"`
	}](ctx, c, call{
		service: "file", path: "/api/message/upthumb", // also for groups
		file:   &session.File{Field: "fileContent", Name: "blob", ContentType: "image/png", Data: source.Data},
		params: map[string]any{"clientId": c.s.NewClientID(), "imei": c.s.IMEI},
	})
	if err != nil {
		return call{}, err
	}
	params := map[string]any{
		"clientId":   strconv.FormatInt(c.s.NewClientID(), 10),
		"fileName":   source.Name,
		"totalSize":  len(source.Data),
		"width":      width,
		"height":     height,
		"msg":        content.Msg,
		"type":       1,
		"ttl":        content.TTL,
		"thumb":      thumb.URL,
		"checksum":   fmt.Sprintf("%x", md5.Sum(source.Data)),
		"totalChunk": 1,
		"chunkId":    1,
	}
	if isGroup {
		params["visibility"] = 0
	}
	addThread(params, threadID, isGroup)
	addUrgency(params, content.Urgency)
	return call{
		service: "file", query: map[string]string{"nretry": "0", "type": "1"}, file: chunk(source.Name, source.Data), params: params,
	}, nil
}
