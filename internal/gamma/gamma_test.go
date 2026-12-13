package gamma

import "testing"

func TestBreakpointsAndRamp(t *testing.T) {
	pts := ParseBreakpoints("0:10, 50:40, 100:100")
	if len(pts) != 3 {
		t.Fatalf("expected 3 breakpoints, got %d", len(pts))
	}
	if got := MapBrightness(25, pts); got != 25 {
		t.Fatalf("expected 25, got %v", got)
	}
	if got := MapBrightness(75, pts); got != 70 {
		t.Fatalf("expected 70, got %v", got)
	}
	ramp := BuildRamp(0.5)
	if ramp[0][255] < 32000 || ramp[0][255] > 33500 {
		t.Fatalf("unexpected ramp peak: %d", ramp[0][255])
	}
}
