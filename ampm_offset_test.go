package dateparse

import (
	"testing"
	"time"
)

// A numeric UTC offset following an AM/PM marker must be parsed as an
// offset, not left as a literal that the layout can mistake for other fields.
func TestParseAMPMWithOffset(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"2014-04-26 12:30:10 AM +0100", "2014-04-26T00:30:10+01:00"},
		{"2014-04-26 01:30:10 PM +0100", "2014-04-26T13:30:10+01:00"},
		{"2014-04-26 1:30:10 PM +0530", "2014-04-26T13:30:10+05:30"},
		{"2014-04-26 05:24:37 PM +01:00", "2014-04-26T17:24:37+01:00"},
		{"2014-04-26 05:24:37 PM -0700", "2014-04-26T17:24:37-07:00"},
	}
	for _, tc := range tests {
		got, err := ParseAny(tc.in)
		if err != nil {
			t.Errorf("ParseAny(%q): %v", tc.in, err)
			continue
		}
		if s := got.Format(time.RFC3339); s != tc.want {
			t.Errorf("ParseAny(%q) = %s, want %s", tc.in, s, tc.want)
		}
	}
}
