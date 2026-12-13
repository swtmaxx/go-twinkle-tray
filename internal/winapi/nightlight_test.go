package winapi

import (
	"bytes"
	"testing"
)

func sampleDisabledBlob() []byte {
	b := make([]byte, 41)
	copy(b[0:4], []byte{0x43, 0x42, 0x01, 0x00})
	b[10] = 0x05
	b[18] = 0x13
	b[23] = 0xD0
	b[24] = 0x0A
	return b
}

func TestNightLightBlobRoundTrip(t *testing.T) {
	orig := sampleDisabledBlob()
	if enabled, ok := IsNightLightBlobEnabled(orig); !ok || enabled {
		t.Fatalf("expected valid disabled blob, got enabled=%v ok=%v", enabled, ok)
	}

	onBlob, newState, ok := ToggleNightLightBlob(orig)
	if !ok || !newState {
		t.Fatalf("expected toggle to ON succeed, got state=%v ok=%v", newState, ok)
	}
	if len(onBlob) != 43 {
		t.Fatalf("expected length 43, got %d", len(onBlob))
	}
	if onBlob[10] != 0x06 {
		t.Fatalf("expected version counter bump 5->6, got %d", onBlob[10])
	}
	if onBlob[23] != 0x10 || onBlob[24] != 0x00 || onBlob[25] != 0xD0 {
		t.Fatalf("unexpected inserted marker/tail: %v", onBlob[22:27])
	}

	offBlob, newState2, ok2 := ToggleNightLightBlob(onBlob)
	if !ok2 || newState2 {
		t.Fatalf("expected toggle back to OFF succeed, got state=%v ok=%v", newState2, ok2)
	}
	if len(offBlob) != 41 {
		t.Fatalf("expected length 41, got %d", len(offBlob))
	}
	if offBlob[10] != 0x07 {
		t.Fatalf("expected version counter bump 6->7, got %d", offBlob[10])
	}
	expected := sampleDisabledBlob()
	expected[10] = 0x07
	if !bytes.Equal(offBlob, expected) {
		t.Fatalf("roundtrip mismatch:\ngot:  %v\nwant: %v", offBlob, expected)
	}
}

func TestNightLightBlobInvalid(t *testing.T) {
	if _, _, ok := ToggleNightLightBlob([]byte{0x43, 0x42, 0x01, 0x00}); ok {
		t.Fatal("expected short blob to fail")
	}
	bad := sampleDisabledBlob()
	bad[0] = 0x00
	if _, _, ok := ToggleNightLightBlob(bad); ok {
		t.Fatal("expected invalid header to fail")
	}
}
