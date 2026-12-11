package base

import (
	"errors"
	"fmt"
	"math"

	"github.com/gogpu/gg"
)

// Colour is a colour in the format #RGB, #RGBA, #RRGGBB, or #RRGGBBAA, with
// channels from 0 to 1, as gg wants them.
type Colour gg.RGBA

// UnmarshalFlag parses a string representation of a colour in the format #RGB, #RGBA, #RRGGBB, or #RRGGBBAA.
func (c *Colour) UnmarshalFlag(value string) error {
	if len(value) == 0 || value[0] != '#' {
		return errors.New("invalid colour: it must start with #")
	}
	parsed, err := gg.ParseHex(value)
	if err != nil {
		return fmt.Errorf("invalid colour: %w", err)
	}
	*c = Colour(parsed)
	return nil
}

// MarshalFlag returns the string representation of a colour in the format #RRGGBBAA.
func (c Colour) MarshalFlag() (string, error) {
	b := func(v float64) int { return int(math.Round(v * 255)) }
	return fmt.Sprintf("#%02X%02X%02X%02X", b(c.R), b(c.G), b(c.B), b(c.A)), nil
}
