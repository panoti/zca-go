// Package errs holds the errors a caller can tell apart. The main package passes them through (zca.ErrKicked).
package errs

import (
	"errors"
	"fmt"
)

var (
	// ErrKicked means Zalo Web was opened for this account somewhere else. Don't reconnect on your own: two clients
	// taking the session from each other is what gets accounts noticed.
	ErrKicked = errors.New("zalo: another web session took over")
	// ErrSessionRefused means Zalo answered and did not accept the session. A new QR login is needed.
	ErrSessionRefused = errors.New("zalo: session refused")
	// ErrQRExpired means nobody scanned or confirmed the QR code in time.
	ErrQRExpired = errors.New("zalo: QR code expired")
	// ErrQRDeclined means the login was declined on the phone.
	ErrQRDeclined = errors.New("zalo: QR login declined on the phone")
	// ErrNotListening means the call needs the live connection: run Listen first.
	ErrNotListening = errors.New("zalo: not listening")
	// ErrDisconnected means the live connection ended before the answer came. The call can be repeated when it is back.
	ErrDisconnected = errors.New("zalo: the live connection ended before the answer")
	// ErrAlreadyListening means Listen is already running for this client.
	ErrAlreadyListening = errors.New("zalo: already listening")
	// ErrSyncDeclined means the sync was refused or stopped on the phone.
	ErrSyncDeclined = errors.New("zalo: sync declined on the phone")
	// ErrSyncNotConfirmed means nobody agreed to the sync on the phone in time.
	ErrSyncNotConfirmed = errors.New("zalo: sync not confirmed on the phone in time")
	// ErrSyncNoAnswer means the phone didn't answer. It may be offline, or Zalo isn't open there.
	ErrSyncNoAnswer = errors.New("zalo: the phone doesn't answer")
	// ErrLoggedOut is what Listen returns after Logout.
	ErrLoggedOut = errors.New("zalo: logged out")
)

// APIError is a request that Zalo answered with a refusal.
type APIError struct {
	// Status is the HTTP status, 0 when it was a normal answer that carried an error code.
	Status int
	// Code is Zalo's own error code, 0 when Status is set.
	Code int
	// Message is Zalo's text for it.
	Message string
}

func (e *APIError) Error() string {
	if e.Status != 0 {
		return fmt.Sprintf("zalo: HTTP status %d", e.Status)
	}
	return fmt.Sprintf("zalo: error %d: %s", e.Code, e.Message)
}

// CloseError is a live connection that ended and may not be opened again under Zalo's own rules.
type CloseError struct {
	// Code is the WebSocket close code, 1006 when the connection just broke.
	Code   int
	Reason string
	// Err is the underlying network error, if any.
	Err error
}

func (e *CloseError) Error() string {
	text := fmt.Sprintf("zalo: connection closed with %d", e.Code)
	if e.Reason != "" {
		text += " " + e.Reason
	}
	if e.Err != nil {
		text += ": " + e.Err.Error()
	}
	return text
}

func (e *CloseError) Unwrap() error { return e.Err }
