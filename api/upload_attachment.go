package api

import (
	"cmp"
	"context"
	"crypto/md5"
	"errors"
	"fmt"
	"slices"

	"github.com/panoti/zca-go/model"
)

// FileType is how Zalo treats a file.
type FileType string

const (
	FileImage  FileType = "image"
	FileVideo  FileType = "video"
	FileOthers FileType = "others"
	FileVoice  FileType = "voice" // only from UploadVoice
)

// UploadedAttachment is a file on Zalo's servers that can be sent.
type UploadedAttachment struct {
	FileType     FileType
	FileName     string
	TotalSize    int
	ClientFileID model.Int

	// For pictures.
	PhotoID                    model.ID
	NormalURL, HDURL, ThumbURL string
	Width, Height              int

	// For all other files. Checksum is an MD5.
	FileID            model.ID
	FileURL, Checksum string
}

type uploadAnswer struct {
	ClientFileID model.Int `json:"clientFileId"`
	FileID       model.ID  `json:"fileId"`
	PhotoID      model.ID  `json:"photoId"`
	NormalURL    string    `json:"normalUrl"`
	HDURL        string    `json:"hdUrl"`
	ThumbURL     string    `json:"thumbUrl"`
}

func isPicture(extension string) bool {
	return extension == "jpg" || extension == "jpeg" || extension == "png" || extension == "webp"
}

func (c *Client) checkFile(source model.AttachmentSource) error {
	rules := c.s.Settings.Features.ShareFile
	switch {
	case source.Name == "" || len(source.Data) == 0:
		return fmt.Errorf("zalo: the file %q has no name or is empty", source.Name)
	case rules.Restricts(extension(source.Name)):
		return fmt.Errorf("zalo: Zalo does not accept files like %q", source.Name)
	case rules.MaxSizeV3 > 0 && len(source.Data) > int(rules.MaxSizeV3)<<20:
		return fmt.Errorf("zalo: %q is larger than %d MB", source.Name, rules.MaxSizeV3)
	}
	return nil
}

func (c *Client) checkFileCount(count int) error {
	if limit := int(c.s.Settings.Features.ShareFile.MaxFile); limit > 0 && count > limit {
		return fmt.Errorf("zalo: more than %d files", limit)
	}
	return nil
}

// UploadAttachment uploads files for a chat without sending them. For all files but pictures it needs Listen, because
// Zalo says there when a file has arrived. SendMessage uploads its Attachments by itself.
func (c *Client) UploadAttachment(ctx context.Context, sources []model.AttachmentSource, threadID model.ID, threadType model.ThreadType) ([]UploadedAttachment, error) {
	if len(sources) == 0 || threadID == "" {
		return nil, errors.New("zalo: no file or no chat id given")
	}
	if err := c.checkFileCount(len(sources)); err != nil {
		return nil, err
	}
	results := make([]UploadedAttachment, len(sources))
	for i, source := range sources {
		if err := c.checkFile(source); err != nil {
			return nil, err
		}
		file := UploadedAttachment{FileType: FileOthers, FileName: source.Name, TotalSize: len(source.Data)}
		if ending := extension(source.Name); isPicture(ending) {
			var err error
			file.FileType = FileImage
			if file.Width, file.Height, err = imageSize(source); err != nil {
				return nil, err
			}
		} else {
			if ending == "mp4" {
				file.FileType = FileVideo
			}
			if err := c.needListening(); err != nil {
				return nil, err
			}
		}
		results[i] = file
	}
	for i, source := range sources {
		if err := c.upload(ctx, source, &results[i], threadID, threadType); err != nil {
			return nil, fmt.Errorf("zalo: uploading %q: %w", source.Name, err)
		}
	}
	return results, nil
}

// uploadedBefore is the error code for a picture that Zalo has already. The answer has its id all the same.
const uploadedBefore = 1

// upload sends a file in parts and fills in what Zalo says about it.
func (c *Client) upload(ctx context.Context, source model.AttachmentSource, file *UploadedAttachment, threadID model.ID, threadType model.ThreadType) error {
	size := cmp.Or(int(c.s.Settings.Features.ShareFile.ChunkSize), len(source.Data))
	total := (len(source.Data) + size - 1) / size
	params := map[string]any{
		"totalChunk": total,
		"fileName":   source.Name,
		"clientId":   c.s.NewClientID(),
		"totalSize":  len(source.Data),
		"imei":       c.s.IMEI,
		"isE2EE":     0,
		"jxl":        0,
	}
	request := call{service: "file", path: "/api/message/", query: map[string]string{"type": "2"}, params: params}
	if threadType == model.ThreadGroup {
		request.path, request.query["type"], params["grid"] = "/api/group/", "11", threadID
	} else {
		params["toid"] = threadID
	}
	switch file.FileType {
	case FileImage:
		request.path += "photo_original/upload"
		request.allow = uploadedBefore
	case FileVoice:
		request.path += "voice/upload"
		params["fileType"] = "aac"
		delete(params, "isE2EE")
		delete(params, "jxl")
	default:
		request.path += "asyncfile/upload"
	}
	done := false
	number := 0
	for part := range slices.Chunk(source.Data, size) {
		number++
		params["chunkId"] = number
		request.file = chunk(source.Name, part)
		answer, err := invoke[uploadAnswer](ctx, c, request)
		if err != nil {
			return fmt.Errorf("part %d of %d: %w", number, total, err)
		}
		// Only the last part has an id, the others have "-1".
		if answer.FileID == "-1" || answer.PhotoID == "-1" {
			continue
		}
		if file.FileType == FileImage && answer.PhotoID == "" {
			continue
		}
		file.ClientFileID, done = answer.ClientFileID, true
		if file.FileType == FileImage {
			file.PhotoID, file.NormalURL, file.HDURL, file.ThumbURL = answer.PhotoID, answer.NormalURL, answer.HDURL, answer.ThumbURL
			continue
		}
		file.FileID = answer.FileID
	}
	if !done || file.PhotoID == "" && file.FileID == "" {
		return errors.New("no id for the file in the answer")
	}
	if file.FileType == FileImage {
		return nil
	}
	file.Checksum = fmt.Sprintf("%x", md5.Sum(source.Data))
	var err error
	file.FileURL, err = c.uploads.wait(ctx, file.FileID)
	return err
}
