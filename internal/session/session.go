// Package session holds what a logged-in account needs for every request, and makes the requests.
package session

import (
	"cmp"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/panoti/zca-go/internal/jar"
	"github.com/panoti/zca-go/internal/wire"
	"github.com/panoti/zca-go/model"
)

const (
	// DefaultAPIType and DefaultAPIVersion are used when they can't be read from Zalo Web's page.
	DefaultAPIType    = 30
	DefaultAPIVersion = 695
	defaultLanguage   = "vi"
)

// Config is what a session starts with. Empty fields get a default.
type Config struct {
	IMEI, UserAgent, Language, ViewerKey string
	APIType, APIVersion                  int
	Jar                                  *jar.Jar
	Transport                            http.RoundTripper
	Log                                  *slog.Logger
}

// Session is one account.
type Session struct {
	Config

	// These are empty until the login.
	UID         model.ID
	SecretKey   string
	Services    map[string][]string
	SocketURLs  []string
	SendToMeID  model.ID
	Settings    Settings
	PhonebookNo model.Int

	// Now and NewZCIDExt are replaced in tests, so that requests can be compared with recordings.
	Now        func() time.Time
	NewZCIDExt func() string

	mu           sync.Mutex
	lastClientID int64
}

// New returns a session that is not logged in yet.
func New(config Config) *Session {
	config.Language = cmp.Or(config.Language, defaultLanguage)
	config.Jar = cmp.Or(config.Jar, jar.New(nil))
	config.Log = cmp.Or(config.Log, slog.New(slog.DiscardHandler))
	return &Session{Config: config, Now: time.Now, NewZCIDExt: wire.NewZCIDExt}
}

// NewClientID returns an id for something we send: the time in milliseconds, but never the same one twice.
func (s *Session) NewClientID() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastClientID = max(s.lastClientID+1, s.Now().UnixMilli())
	return s.lastClientID
}

// Settings are Zalo's own rules for its web client.
type Settings struct {
	Features struct {
		Socket SocketSettings `json:"socket"`
		// ShareFile are the limits for files we send.
		ShareFile ShareFile `json:"sharefile"`
		DRConfig  *struct {
			SupportMaintenance *model.Int `json:"supportMaintenance"`
			BucketID           *model.Int `json:"bucketId"`
		} `json:"dr_config"`
	} `json:"features"`
}

// ShareFile are the limits for files we send.
type ShareFile struct {
	MaxFile           model.Int      `json:"max_file"`
	MaxSizeV3         model.Int      `json:"max_size_share_file_v3"` // in megabytes
	ChunkSize         model.Int      `json:"chunk_size_file"`
	RestrictedExtFile model.JSONText `json:"restricted_ext_file"`
}

// Restricts says whether files with this ending are refused.
func (s ShareFile) Restricts(extension string) bool {
	var list []string
	return json.Unmarshal(s.RestrictedExtFile, &list) == nil && slices.Contains(list, extension)
}

// SocketSettings say how the live connection behaves.
type SocketSettings struct {
	PingInterval       model.Int        `json:"ping_interval"`
	MaxMsgSize         model.Int        `json:"max_msg_size"`
	RotateErrorCodes   []int            `json:"rotate_error_codes"`
	CloseAndRetryCodes []int            `json:"close_and_retry_codes"`
	Retries            map[string]Retry `json:"retries"`
}

// Retry says how often and after how many milliseconds to connect again.
type Retry struct {
	Max   int
	Times []int
}

// UnmarshalJSON accepts one time or a list of times.
func (r *Retry) UnmarshalJSON(data []byte) error {
	var raw struct {
		Max   model.Int       `json:"max"`
		Times json.RawMessage `json:"times"`
	}
	*r = Retry{}
	if json.Unmarshal(data, &raw) != nil {
		return nil
	}
	r.Max = int(raw.Max)
	if json.Unmarshal(raw.Times, &r.Times) != nil {
		var one model.Int
		_ = json.Unmarshal(raw.Times, &one)
		r.Times = []int{int(one)}
	}
	return nil
}
