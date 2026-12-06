package e2eprobe

import "testing"

func TestAtLeast(t *testing.T) {
	if !AtLeast(5, 3) {
		t.Error("got false, want true for 5, 3")
	}
	if AtLeast(1, 3) {
		t.Error("got true, want false for 1, 3")
	}
}
