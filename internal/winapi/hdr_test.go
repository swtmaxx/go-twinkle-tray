package winapi

import "testing"

func TestSdrConversion(t *testing.T) {
	if got := SdrRawToPercent(1000); got != 0 {
		t.Fatalf("expected 0 for 1000, got %d", got)
	}
	if got := SdrRawToPercent(3500); got != 50 {
		t.Fatalf("expected 50 for 3500, got %d", got)
	}
	if got := SdrRawToPercent(7000); got != 100 {
		t.Fatalf("expected clamp 100 for 7000, got %d", got)
	}
	if got := SdrPercentToRaw(50); got != 3500 {
		t.Fatalf("expected 3500 for 50%%, got %d", got)
	}
	if got := SdrPercentToRaw(150); got != 6000 {
		t.Fatalf("expected 6000 for 150%%, got %d", got)
	}
}
