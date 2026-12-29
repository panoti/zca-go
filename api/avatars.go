package api

import (
	"cmp"
	"context"
	"time"

	"github.com/panoti/zca-go/internal/session"
	"github.com/panoti/zca-go/model"
)

const avatarTime = "15:04 02/01/2006"

// picture is a profile picture as Zalo wants it.
func picture(source model.AttachmentSource) (file *session.File, width, height int) {
	width, height, err := imageSize(source)
	if err != nil {
		width, height = 1080, 1080 // as in zca-js
	}
	return &session.File{Field: "fileContent", Name: "blob", ContentType: "image/jpeg", Data: source.Data}, width, height
}

// ChangeAccountAvatar changes our profile picture.
func (c *Client) ChangeAccountAvatar(ctx context.Context, source model.AttachmentSource) error {
	file, width, height := picture(source)
	return c.do(ctx, call{service: "file", path: "/api/profile/upavatar", file: file, params: map[string]any{
		"avatarSize": 120,
		"clientId":   string(c.s.UID) + c.s.Now().In(time.Local).Format(avatarTime),
		"language":   c.s.Language,
		"metaData": jsonText(map[string]any{
			"origin":    map[string]any{"width": width, "height": height},
			"processed": map[string]any{"width": width, "height": height, "size": len(source.Data)},
		}),
	}})
}

// ChangeGroupAvatar changes the picture of a group.
func (c *Client) ChangeGroupAvatar(ctx context.Context, source model.AttachmentSource, groupID model.ID) error {
	file, width, height := picture(source)
	return c.do(ctx, call{service: "file", path: "/api/group/upavatar", file: file, params: map[string]any{
		"grid":         groupID,
		"avatarSize":   120,
		"clientId":     "g" + string(groupID) + c.s.Now().In(time.Local).Format(avatarTime),
		"imei":         c.s.IMEI,
		"originWidth":  width,
		"originHeight": height,
	}})
}

// ReuseAvatar makes one of our old profile pictures the current one again.
func (c *Client) ReuseAvatar(ctx context.Context, photoID model.ID) error {
	return c.do(ctx, call{service: "profile", path: "/api/social/reuse-avatar", params: map[string]any{
		"photoId": photoID, "isPostSocial": 0, "imei": c.s.IMEI,
	}})
}

// DeletedAvatars is the answer of DeleteAvatar.
type DeletedAvatars struct {
	DelPhotoIDs []model.ID `json:"delPhotoIds"`
	ErrMap      map[model.ID]struct {
		Err model.Int `json:"err"`
	} `json:"errMap"`
}

// DeleteAvatar deletes old profile pictures.
func (c *Client) DeleteAvatar(ctx context.Context, photoIDs ...model.ID) (DeletedAvatars, error) {
	photos := make([]map[string]model.ID, len(photoIDs))
	for i, id := range photoIDs {
		photos[i] = map[string]model.ID{"photoId": id}
	}
	return invoke[DeletedAvatars](ctx, c, call{service: "profile", path: "/api/social/del-avatars", params: map[string]any{
		"delPhotos": jsonText(photos), "imei": c.s.IMEI,
	}})
}

// AvatarList is one page of our old profile pictures.
type AvatarList struct {
	AlbumID     model.ID  `json:"albumId"`
	NextPhotoID model.ID  `json:"nextPhotoId"`
	HasMore     model.Int `json:"hasMore"`
	Photos      []struct {
		PhotoID   model.ID `json:"photoId"`
		Thumbnail string   `json:"thumbnail"`
		URL       string   `json:"url"`
		BkURL     string   `json:"bkUrl"`
	} `json:"photos"`
}

// GetAvatarList returns our old profile pictures. count 0 means 50, the first page is 1 (or 0).
func (c *Client) GetAvatarList(ctx context.Context, count, page int) (AvatarList, error) {
	return invoke[AvatarList](ctx, c, call{service: "profile", path: "/api/social/avatar-list", params: map[string]any{
		"page": cmp.Or(page, 1), "albumId": "0", "count": cmp.Or(count, 50), "imei": c.s.IMEI,
	}})
}
