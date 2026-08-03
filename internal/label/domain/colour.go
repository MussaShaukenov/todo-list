package domain

import "regexp"

// hexColour matches a 6-digit hex RGB colour with a leading '#', e.g. "#1A2B3C".
// The domain fixes a single canonical colour format so every storage and
// transport layer validates it identically.
var hexColour = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Colour is a Label's display colour, held as a distinct string type rather than
// a bare string so an invalid value cannot flow through the system silently. Its
// canonical form is a 6-digit hex RGB string with a leading '#', e.g. "#4CAF50".
type Colour string

// Valid reports whether c is a well-formed 6-digit hex RGB colour.
func (c Colour) Valid() bool {
	return hexColour.MatchString(string(c))
}

// String implements fmt.Stringer.
func (c Colour) String() string {
	return string(c)
}
