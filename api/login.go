package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/panoti/zca-go/errs"
	"github.com/panoti/zca-go/internal/session"
	"github.com/panoti/zca-go/internal/wire"
	"github.com/panoti/zca-go/model"
)

const (
	loginInfoURL  = "https://wpa.chat.zalo.me/api/login/getLoginInfo"
	serverInfoURL = "https://wpa.chat.zalo.me/api/login/getServerInfo"
)

// loginInfo is what Zalo tells about the account at login.
type loginInfo struct {
	UID        model.ID            `json:"uid"`
	SecretKey  string              `json:"zpw_enk"`
	Services   map[string][]string `json:"zpw_service_map_v3"`
	SocketURLs []string            `json:"zpw_ws"`
	SendToMeID model.ID            `json:"send2me_id"`
	ViewerKey  string              `json:"viewerkey"`
}

// serverInfo is what Zalo tells about its web client.
type serverInfo struct {
	// Zalo writes "setttings" with three t. The right spelling is there in case that is ever corrected.
	Setttings *session.Settings `json:"setttings"`
	Settings  *session.Settings `json:"settings"`
	ExtraVer  struct {
		Phonebook model.Int `json:"phonebook"`
	} `json:"extra_ver"`
}

func (i *serverInfo) settings() *session.Settings {
	if i.Setttings != nil {
		return i.Setttings
	}
	return i.Settings
}

// serverInfoOptions are the parts of the request that differ before and after the login.
type serverInfoOptions struct {
	spMtn, bkt               int
	floatMenuPos, sentViewer string
}

// Login uses the cookies of the session to log in. Use zca.Login or zca.LoginQR, which build the session.
func Login(ctx context.Context, s *session.Session) (*Client, error) {
	s.DetectVersion(ctx)

	// Zalo Web asks twice. The first answer has two numbers that belong into the second request; without them it works too.
	spMtn, bkt := -1, -1
	if before, err := getServerInfo(ctx, s, serverInfoOptions{spMtn: -1, bkt: -1, sentViewer: s.ViewerKey}); err != nil {
		s.Log.Warn("zalo: no server information before the login", "error", err)
	} else if settings := before.settings(); settings != nil && settings.Features.DRConfig != nil {
		if value := settings.Features.DRConfig.SupportMaintenance; value != nil {
			spMtn = int(*value)
		}
		if value := settings.Features.DRConfig.BucketID; value != nil {
			bkt = int(*value)
		}
	}

	info, err := getLoginInfo(ctx, s)
	if err != nil {
		return nil, err
	}
	server, err := getServerInfo(ctx, s, serverInfoOptions{spMtn: spMtn, bkt: bkt, floatMenuPos: "null"})
	if err != nil {
		return nil, err
	}
	settings := server.settings()
	if settings == nil {
		return nil, errors.New("zalo: the server information has no settings")
	}
	s.UID, s.SecretKey, s.Services, s.SocketURLs = info.UID, info.SecretKey, info.Services, info.SocketURLs
	s.SendToMeID, s.ViewerKey = info.SendToMeID, info.ViewerKey
	s.Settings, s.PhonebookNo = *settings, server.ExtraVer.Phonebook
	return &Client{s: s}, nil
}

// refuse marks an answer that says no to the session, so that the caller knows a new QR login is needed.
func refuse(err error) error { return fmt.Errorf("%w: %w", errs.ErrSessionRefused, err) }

func isUnauthorized(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusForbidden
}

func getLoginInfo(ctx context.Context, s *session.Session) (*loginInfo, error) {
	key := wire.NewLoginKey(s.APIType, s.IMEI, s.Now().UnixMilli(), s.NewZCIDExt())
	text, err := wire.EncodeJSON(struct {
		ComputerName string `json:"computer_name"`
		IMEI         string `json:"imei"`
		Language     string `json:"language"`
		TS           int64  `json:"ts"`
	}{"Web", s.IMEI, s.Language, s.Now().UnixMilli()})
	if err != nil {
		return nil, err
	}
	params := map[string]string{
		"zcid": key.ZCID, "zcid_ext": key.ZCIDExt, "enc_ver": "v2", "params": key.Seal(text),
		"type": strconv.Itoa(s.APIType), "client_version": strconv.Itoa(s.APIVersion),
	}
	params["signkey"] = wire.Sign("getlogininfo", params)
	params["nretry"] = "0"
	address, err := s.AddVersion(loginInfoURL)
	if err != nil {
		return nil, err
	}
	answer, err := s.Do(ctx, session.Request{URL: address, Query: params})
	if err != nil {
		return nil, err
	}
	if err := answer.Check(); err != nil {
		if isUnauthorized(answer.Status) {
			err = refuse(err)
		}
		return nil, err
	}

	// zca-js doesn't look at the two error codes here and only says that the login failed.
	var outer struct {
		session.Reply
		Data string `json:"data"`
	}
	if err := answer.Decode(&outer); err != nil {
		return nil, err
	}
	if err := outer.Err(); err != nil {
		return nil, refuse(err)
	}
	opened, err := key.Open(outer.Data)
	if err != nil {
		return nil, err
	}
	var inner struct {
		session.Reply
		Data *loginInfo `json:"data"`
	}
	if err := wire.DecodeJSON(opened, &inner); err != nil {
		return nil, errors.New("zalo: the answer to the login is not the JSON we expect")
	}
	if err := inner.Err(); err != nil {
		return nil, refuse(err)
	}
	if inner.Data == nil || inner.Data.UID == "" || inner.Data.SecretKey == "" || len(inner.Data.SocketURLs) == 0 {
		return nil, errors.New("zalo: the answer to the login is not complete")
	}
	return inner.Data, nil
}

func getServerInfo(ctx context.Context, s *session.Session, options serverInfoOptions) (*serverInfo, error) {
	params := map[string]string{
		"imei": s.IMEI, "type": strconv.Itoa(s.APIType), "client_version": strconv.Itoa(s.APIVersion),
		"computer_name": "Web", "sp_mtn": strconv.Itoa(options.spMtn), "bkt": strconv.Itoa(options.bkt),
	}
	if options.floatMenuPos != "" {
		params["floatMenuPos"] = options.floatMenuPos
	}
	if options.sentViewer != "" {
		params["viewerKey"] = options.sentViewer
	}
	params["signkey"] = wire.Sign("getserverinfo", params)
	answer, err := s.Do(ctx, session.Request{URL: serverInfoURL, Query: params})
	if err != nil {
		return nil, err
	}
	if err := answer.Check(); err != nil {
		if isUnauthorized(answer.Status) {
			err = refuse(err)
		}
		return nil, err
	}
	var reply struct {
		session.Reply
		Data json.RawMessage `json:"data"`
	}
	if err := answer.Decode(&reply); err != nil {
		return nil, err
	}
	if err := reply.Err(); err != nil {
		return nil, err
	}
	var info serverInfo
	if err := wire.DecodeJSON(reply.Data, &info); err != nil {
		return nil, errors.New("zalo: the server information is not the JSON we expect")
	}
	return &info, nil
}
