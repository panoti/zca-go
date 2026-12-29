package api

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/panoti/zca-go/errs"
	"github.com/panoti/zca-go/internal/session"
	"github.com/panoti/zca-go/model"
)

const (
	accountURL     = "https://id.zalo.me/account"
	loginPageURL   = accountURL + "?continue=https%3A%2F%2Fchat.zalo.me%2F"
	checkURL       = accountURL + "/checksession?continue=https%3A%2F%2Fchat.zalo.me%2Findex.html"
	webUserInfoURL = "https://jr.chat.zalo.me/jr/userinfo"
	webReferer     = "https://chat.zalo.me/"

	// Error codes of the login pages.
	codeWaiting  = 8
	codeDeclined = -13
	codeExpired  = -14
	// Values of status after a scan.
	statusSecondScan = 4
	statusFailed     = 5

	pollTimeout = 2 * time.Minute
)

var (
	loginVersionPattern = regexp.MustCompile(`https://stc-zlogin\.zdn\.vn/main-([\d.]+)\.js`)
	// qrLifetime is how long a code can be scanned.
	qrLifetime = 100 * time.Second
	// pollPause keeps a server that answers at once from being asked without a pause.
	pollPause = 200 * time.Millisecond
)

// QREventType is a step of the QR login.
type QREventType int

const (
	// QRCodeGenerated has a code to show. It can come twice: Zalo sometimes wants a second scan, with a new code.
	QRCodeGenerated QREventType = iota
	// QRCodeScanned means the code was scanned and has to be confirmed on the phone.
	QRCodeScanned
)

// QREvent is a step of the QR login.
type QREvent struct {
	Type QREventType
	// Image is a PNG. Code and Token belong to it. Only for QRCodeGenerated.
	Image       []byte
	Code, Token string
	// DisplayName and Avatar are of the person who scanned. Only for QRCodeScanned.
	DisplayName, Avatar string
}

type qrData struct {
	Code        string    `json:"code"`
	Image       string    `json:"image"`
	Token       string    `json:"token"`
	Status      model.Int `json:"status"`
	DisplayName string    `json:"display_name"`
	Avatar      string    `json:"avatar"`
	URL         string    `json:"url"`
}

// qrLogin is one QR login.
type qrLogin struct {
	s       *session.Session
	version string
	onEvent func(QREvent)
}

// ScanQR gets the cookies of an account with a QR code and leaves them in the session; Login comes next. It returns
// errs.ErrQRExpired and errs.ErrQRDeclined when that happened: start again for a new code. Use zca.LoginQR.
func ScanQR(ctx context.Context, s *session.Session, onEvent func(QREvent)) error {
	q := &qrLogin{s: s, onEvent: onEvent}
	header := session.PageHeader("same-site")
	header["Cache-Control"], header["Sec-Fetch-User"], header["Referer"] = "max-age=0", "?1", webReferer
	page, err := s.Do(ctx, session.Request{URL: loginPageURL, Header: header})
	if err != nil {
		return err
	}
	match := loginVersionPattern.FindSubmatch(page.Body)
	if match == nil {
		return errors.New("zalo: the login page has no version, Zalo may have changed it")
	}
	q.version = string(match[1])

	// Zalo Web makes this request too. Its answer is not needed.
	if _, err := q.post(ctx, "/logininfo", nil); err != nil {
		return err
	}
	reply, err := q.post(ctx, "/authen/qr/generate", map[string]string{"cliGenQR": "0"})
	if err != nil {
		return err
	}
	if err := reply.Err(); err != nil {
		return err
	}
	if reply.Data == nil || reply.Data.Code == "" {
		return errors.New("zalo: got no QR code")
	}
	code, err := q.waitForScan(ctx, *reply.Data)
	if err != nil {
		return err
	}
	finish, err := q.waitForConfirm(ctx, code)
	if err != nil {
		return err
	}
	return q.finish(ctx, finish)
}

type qrReply struct {
	session.Reply
	Data *qrData `json:"data"`
}

// post makes a request of the login page.
func (q *qrLogin) post(ctx context.Context, path string, fields map[string]string) (*qrReply, error) {
	form := map[string]string{"continue": webReferer, "v": q.version}
	maps.Copy(form, fields)
	answer, err := q.s.Do(ctx, session.Request{
		Method: http.MethodPost, URL: accountURL + path, Form: form, Header: session.ScriptHeader("same-origin", loginPageURL),
		Timeout: pollTimeout,
	})
	if err != nil {
		return nil, err
	}
	if answer.Status == http.StatusBadGateway || answer.Status == http.StatusGatewayTimeout {
		return &qrReply{Reply: session.Reply{ErrorCode: codeWaiting}}, nil
	}
	if err := answer.Check(); err != nil {
		return nil, err
	}
	reply := &qrReply{}
	return reply, answer.Decode(reply)
}

// poll repeats a request for as long as Zalo says that nothing happened yet.
func (q *qrLogin) poll(ctx context.Context, path, code string) (*qrReply, error) {
	for {
		reply, err := q.post(ctx, path, map[string]string{"code": code})
		if err != nil || reply.ErrorCode != codeWaiting {
			return reply, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(pollPause):
		}
	}
}

// waitForScan shows the code, and another one if Zalo wants a second scan. It returns the code that was scanned last.
func (q *qrLogin) waitForScan(ctx context.Context, qr qrData) (string, error) {
	for {
		image, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(qr.Image, "data:image/png;base64,"))
		if err != nil {
			return "", errors.New("zalo: the QR code is not a picture")
		}
		q.report(QREvent{Type: QRCodeGenerated, Image: image, Code: qr.Code, Token: qr.Token})

		scanCtx, cancel := context.WithTimeout(ctx, qrLifetime)
		reply, err := q.poll(scanCtx, "/authen/qr/waiting-scan", qr.Code)
		expired := scanCtx.Err() != nil && ctx.Err() == nil
		cancel()
		switch {
		case err != nil && expired:
			return "", errs.ErrQRExpired
		case err != nil:
			return "", err
		case reply.ErrorCode == codeExpired:
			return "", errs.ErrQRExpired
		case reply.Data == nil:
			if err := reply.Err(); err != nil {
				return "", err
			}
			return "", errors.New("zalo: got no result of the scan")
		case reply.Data.Status == statusFailed:
			return "", errors.New("zalo: the scan failed")
		case reply.Data.Status != statusSecondScan:
			q.report(QREvent{Type: QRCodeScanned, DisplayName: reply.Data.DisplayName, Avatar: reply.Data.Avatar})
			return qr.Code, nil
		case reply.Data.Code == "" || reply.Data.Token == "":
			return "", errors.New("zalo: a second scan is needed, but there is no code for it")
		}
		qr = *reply.Data
	}
}

func (q *qrLogin) report(event QREvent) {
	if q.onEvent != nil {
		q.onEvent(event)
	}
}

// waitForConfirm waits for the answer on the phone. It returns the page to finish with, if Zalo names one.
func (q *qrLogin) waitForConfirm(ctx context.Context, code string) (string, error) {
	reply, err := q.poll(ctx, "/authen/qr/waiting-confirm", code)
	if err != nil {
		return "", err
	}
	switch reply.ErrorCode {
	case codeDeclined:
		return "", errs.ErrQRDeclined
	case codeExpired:
		return "", errs.ErrQRExpired
	}
	if err := reply.Err(); err != nil {
		return "", err
	}
	if reply.Data == nil {
		return "", nil
	}
	return reply.Data.URL, nil
}

// finish picks up the cookies and checks that they are good.
func (q *qrLogin) finish(ctx context.Context, page string) error {
	if page == "" {
		page = checkURL
	}
	header := session.PageHeader("same-origin")
	header["Referer"] = loginPageURL
	if _, err := q.s.Do(ctx, session.Request{URL: page, Header: header}); err != nil {
		return err
	}
	answer, err := q.s.Do(ctx, session.Request{URL: webUserInfoURL, Header: session.ScriptHeader("same-site", webReferer)})
	if err != nil {
		return err
	}
	if err := answer.Check(); err != nil {
		return err
	}
	var reply struct {
		session.Reply
		Data *struct {
			Logged bool `json:"logged"`
		} `json:"data"`
	}
	if err := answer.Decode(&reply); err != nil {
		return err
	}
	if err := reply.Err(); err != nil {
		return err
	}
	if reply.Data == nil || !reply.Data.Logged {
		return fmt.Errorf("%w: confirmed on the phone, but not logged in", errs.ErrSessionRefused)
	}
	return nil
}
