package model

import (
	"fmt"
	"strconv"
	"strings"
)

// Color is a color as Zalo writes it: a negative number that holds the opacity and the color.
type Color int32

// ParseColor reads a color such as "#00FF00". It may start with the opacity, such as "#8000FF00".
func ParseColor(text string) (Color, error) {
	digits := strings.TrimPrefix(text, "#")
	if len(digits) == 6 {
		digits = "FF" + digits
	}
	value, err := strconv.ParseUint(digits, 16, 32)
	if err != nil || len(digits) != 8 {
		return 0, fmt.Errorf("zalo: %q is not a color", text)
	}
	return Color(uint32(value)), nil
}

// String returns the color without its opacity, such as "#00ff00".
func (c Color) String() string { return fmt.Sprintf("#%06x", uint32(c)&0xffffff) }

// UnmarshalJSON accepts a number or text.
func (c *Color) UnmarshalJSON(data []byte) error {
	var n Int
	err := n.UnmarshalJSON(data)
	*c = Color(uint32(n))
	return err
}
