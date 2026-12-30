// Package zca is an unofficial client for personal Zalo accounts: zca-js (https://github.com/RFS-ADRENO/zca-js) in Go.
//
// It acts as Zalo Web. Zalo can restrict an account that uses it, and only one web session per account works at a time.
package zca

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/panoti/zca-go/api"
	"github.com/panoti/zca-go/errs"
	"github.com/panoti/zca-go/internal/jar"
	"github.com/panoti/zca-go/internal/session"
	"github.com/panoti/zca-go/internal/wire"
	"github.com/panoti/zca-go/model"
)

// defaultUserAgent is the browser we say we are, the same as in zca-js.
const defaultUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:133.0) Gecko/20100101 Firefox/133.0"

type (
	// Client is a logged-in account.
	Client = api.Client
	// Credentials are what is needed to log in again without a QR code. Store them like a password.
	Credentials = api.Credentials
	// QREvent is a step of the QR login.
	QREvent = api.QREvent
	// Event is something that Listen reports.
	Event = model.Event
	// APIError is a request that Zalo answered with a refusal.
	APIError = errs.APIError
	// CloseError is a live connection that ended and may not be opened again under Zalo's own rules.
	CloseError = errs.CloseError
)

// The steps of a QR login.
const (
	QRCodeGenerated = api.QRCodeGenerated
	QRCodeScanned   = api.QRCodeScanned
)

// The errors a caller can tell apart, for errors.Is. See package errs.
var (
	ErrKicked           = errs.ErrKicked
	ErrSessionRefused   = errs.ErrSessionRefused
	ErrQRExpired        = errs.ErrQRExpired
	ErrQRDeclined       = errs.ErrQRDeclined
	ErrNotListening     = errs.ErrNotListening
	ErrDisconnected     = errs.ErrDisconnected
	ErrAlreadyListening = errs.ErrAlreadyListening
	ErrLoggedOut        = errs.ErrLoggedOut
	ErrSyncDeclined     = errs.ErrSyncDeclined
	ErrSyncNotConfirmed = errs.ErrSyncNotConfirmed
	ErrSyncNoAnswer     = errs.ErrSyncNoAnswer
)

// Options are all optional.
type Options struct {
	// Transport makes the requests, for example through a proxy. nil means http.DefaultTransport.
	Transport http.RoundTripper
	// Logger gets warnings, and every request at debug level: address and status, never cookies, keys or texts.
	Logger *slog.Logger
	// UserAgent and Language are for LoginQR. Login takes them from the credentials.
	UserAgent string
	Language  string
	// APIType and APIVersion are read from Zalo Web's page if they are 0.
	APIType    int
	APIVersion int
}

func (o Options) newSession(credentials Credentials) *session.Session {
	return session.New(session.Config{
		IMEI: credentials.IMEI, UserAgent: credentials.UserAgent, Language: credentials.Language,
		ViewerKey: credentials.ViewerKey, Jar: jar.New(credentials.Cookies),
		APIType: o.APIType, APIVersion: o.APIVersion, Transport: o.Transport, Log: o.Logger,
	})
}

// Login logs in with saved credentials. errors.Is(err, ErrSessionRefused) means a new QR login is needed; after any
// other error the same credentials can be tried again later.
func Login(ctx context.Context, credentials Credentials, options Options) (*Client, error) {
	if credentials.IMEI == "" || len(credentials.Cookies) == 0 || credentials.UserAgent == "" {
		return nil, errors.New("zalo: the credentials are not complete")
	}
	return api.Login(ctx, options.newSession(credentials))
}

// LoginQR logs in with a QR code. onEvent gets the code to show, and is called again when it was scanned. After
// ErrQRExpired or ErrQRDeclined, call LoginQR again for a new code.
func LoginQR(ctx context.Context, options Options, onEvent func(QREvent)) (*Client, error) {
	userAgent := cmp.Or(options.UserAgent, defaultUserAgent)
	s := options.newSession(Credentials{IMEI: wire.NewIMEI(userAgent), UserAgent: userAgent, Language: options.Language})
	if err := api.ScanQR(ctx, s, onEvent); err != nil {
		return nil, err
	}
	return api.Login(ctx, s)
}
