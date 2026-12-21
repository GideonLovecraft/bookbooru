package ao3

import (
	"testing"
	"time"
)

func TestRequestGapRangeIsInclusive(t *testing.T) {
	if got := requestGapRange(5*time.Second, 5*time.Second); got != 5*time.Second {
		t.Fatalf("equal bounds gap = %v", got)
	}
	if got := requestGapRange(0, 0); got != 0 {
		t.Fatalf("zero gap = %v", got)
	}
	for i := 0; i < 500; i++ {
		got := requestGapRange(3*time.Second, 18*time.Second)
		if got < 3*time.Second || got > 18*time.Second {
			t.Fatalf("gap %v outside 3s..18s", got)
		}
	}
}
