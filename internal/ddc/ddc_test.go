package ddc

import "testing"

func TestParseCapabilities(t *testing.T) {
	raw := "(prot(monitor)type(LCD)model(DELL U2723QE)vcp(10 12 60(0F 11 12) D6(01 04 05)))"
	caps := ParseCapabilities(raw)
	if caps.Model != "DELL U2723QE" {
		t.Fatalf("unexpected model: %q", caps.Model)
	}
	if !caps.Supports(VcpBrightness) || !caps.Supports(VcpInputSource) || !caps.Supports(VcpPowerMode) {
		t.Fatalf("missing expected VCP codes: %v", caps.Codes)
	}
	if len(caps.Values[VcpInputSource]) != 3 {
		t.Fatalf("expected 3 input sources, got %v", caps.Values[VcpInputSource])
	}
	if got := PickPowerOffValue(caps.Values[VcpPowerMode], 6); got != 5 {
		t.Fatalf("expected fallback 5, got %d", got)
	}
}
