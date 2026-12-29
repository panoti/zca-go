// Package model holds Zalo's messages, groups, people and events. The field names in JSON are Zalo's own.
package model

import (
	"bytes"
	"encoding/json"
	"math"
	"strconv"
	"time"
	"unicode/utf16"
)

// ID is a user, group or message id. Zalo sends ids as text or as bare numbers, and some are larger than a float64 can
// hold, so they are always text here.
type ID string

// UnmarshalJSON accepts text, a number or null.
func (id *ID) UnmarshalJSON(data []byte) error {
	*id = ID(scalarText(data))
	return nil
}

// Timestamp is a time in milliseconds, kept as Zalo wrote it.
type Timestamp string

// UnmarshalJSON accepts text, a number or null.
func (t *Timestamp) UnmarshalJSON(data []byte) error {
	*t = Timestamp(scalarText(data))
	return nil
}

// Time converts it. The zero time means there was none.
func (t Timestamp) Time() time.Time {
	ms, err := strconv.ParseInt(string(t), 10, 64)
	if err != nil || ms == 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms)
}

// Int is a number that Zalo sometimes sends as text or as true and false.
type Int int64

// UnmarshalJSON accepts a number, text, true, false or null. Anything else counts as 0: one odd field must not cost a
// whole message.
func (n *Int) UnmarshalJSON(data []byte) error {
	*n = 0
	text := scalarText(data)
	if text == "true" {
		*n = 1
	} else if whole, err := strconv.ParseInt(text, 10, 64); err == nil {
		*n = Int(whole)
	} else if f, err := strconv.ParseFloat(text, 64); err == nil && math.Abs(f) < 1<<63 {
		*n = Int(f)
	}
	return nil
}

// JSONText is a value that Zalo sends either as JSON or as text that contains JSON. It always holds the JSON.
type JSONText json.RawMessage

// UnmarshalJSON unpacks text that contains JSON.
func (j *JSONText) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) > 0 && data[0] == '"' {
		var text string
		if json.Unmarshal(data, &text) == nil && json.Valid([]byte(text)) {
			data = []byte(text)
		}
	}
	*j = append((*j)[:0], data...)
	return nil
}

// MarshalJSON writes the JSON as it is.
func (j JSONText) MarshalJSON() ([]byte, error) {
	if len(j) == 0 {
		return []byte("null"), nil
	}
	return j, nil
}

func scalarText(data []byte) string {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) || data[0] == '{' || data[0] == '[' {
		return ""
	}
	if data[0] == '"' {
		var text string
		_ = json.Unmarshal(data, &text)
		return text
	}
	return string(data)
}

// CountUTF16 is the length of a text as Zalo counts it for mentions and styles: most characters are 1, an emoji is 2.
func CountUTF16(text string) int {
	return len(utf16.Encode([]rune(text)))
}
