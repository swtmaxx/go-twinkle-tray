package winapi

// IsNightLightBlobEnabled reports whether a Windows 10/11 CloudStore Night Light
// registry binary blob represents the enabled state, along with whether the blob is valid.
func IsNightLightBlobEnabled(blob []byte) (enabled bool, ok bool) {
	if len(blob) < 41 || blob[0] != 0x43 || blob[1] != 0x42 || blob[2] != 0x01 || blob[3] != 0x00 {
		return false, false
	}
	if blob[23] == 0x10 && blob[24] == 0x00 {
		return true, true
	}
	return false, true
}

// ToggleNightLightBlob toggles the Night Light enabled bit inside a Windows CloudStore
// binary blob and increments the modification counter bytes [10:15].
func ToggleNightLightBlob(blob []byte) (next []byte, newState bool, ok bool) {
	currentlyOn, valid := IsNightLightBlobEnabled(blob)
	if !valid {
		return nil, false, false
	}
	if currentlyOn {
		next = make([]byte, 0, len(blob)-2)
		next = append(next, blob[:23]...)
		next = append(next, blob[25:]...)
		if next[18] >= 2 {
			next[18] -= 2
		}
	} else {
		next = make([]byte, 0, len(blob)+2)
		next = append(next, blob[:23]...)
		next = append(next, 0x10, 0x00)
		next = append(next, blob[23:]...)
		next[18] += 2
	}
	for i := 10; i < 15; i++ {
		if next[i] != 0xFF {
			next[i]++
			break
		}
		next[i] = 0
	}
	return next, !currentlyOn, true
}
