package web

import (
	"testing"
	"time"
)

func TestSearchTimeFormatting(t *testing.T) {
	cases := map[time.Duration]string{
		850 * time.Microsecond:  "0.85 ms",
		12 * time.Millisecond:   "12 ms",
		999 * time.Millisecond:  "999 ms",
		1500 * time.Millisecond: "1.5 s",
	}
	for d, want := range cases {
		if got := searchTime(d); got != want {
			t.Errorf("searchTime(%v) = %q, want %q", d, got, want)
		}
	}
}
