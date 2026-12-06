package e2eprobe

import "testing"

func TestAtLeast(t *testing.T) {
	for _, c := range []struct {
		n, min int
		want   bool
	}{{5, 3, true}, {3, 3, true}, {1, 3, false}} {
		if got := AtLeast(c.n, c.min); got != c.want {
			t.Errorf("AtLeast(%d, %d): got %v, want %v", c.n, c.min, got, c.want)
		}
	}
}
