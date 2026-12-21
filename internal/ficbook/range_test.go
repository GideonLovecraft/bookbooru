package ficbook

import (
	"testing"
	"time"
)

func TestRequestGapRangeIsInclusive(t *testing.T) {
	for i := 0; i < 500; i++ {
		got := ficbookRequestGapRange(3*time.Second, 18*time.Second)
		if got < 3*time.Second || got > 18*time.Second {
			t.Fatalf("gap %v outside 3s..18s", got)
		}
	}
}
