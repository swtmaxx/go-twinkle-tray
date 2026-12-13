package winapi

// SdrRawToPercent converts Windows DISPLAYCONFIG_SDR_WHITE_LEVEL (1000..6000)
// to a 0..100 slider percentage.
func SdrRawToPercent(raw uint32) int {
	if raw <= 1000 {
		return 0
	}
	pct := int((raw - 1000) / 50)
	if pct > 100 {
		return 100
	}
	return pct
}

// SdrPercentToRaw converts 0..100 percentage to Windows SDR white level (1000..6000).
func SdrPercentToRaw(pct int) uint32 {
	if pct < 0 {
		pct = 0
	} else if pct > 100 {
		pct = 100
	}
	return 1000 + uint32(pct)*50
}
