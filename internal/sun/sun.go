package sun

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	zenithSunrise = 90.833
	zenithCivil   = 96.0
)

// SolarEvents holds local-time minute-of-day timestamps (0..1440).
// Polar day/night leaves sunrise/sunset/dawn/dusk nil.
type SolarEvents struct {
	CivilDawn *float64
	Sunrise   *float64
	SolarNoon float64
	Sunset    *float64
	CivilDusk *float64
}

func Compute(year, month, day int, latitude, longitude, utcOffsetMinutes float64) SolarEvents {
	if math.IsNaN(latitude) || math.IsInf(latitude, 0) ||
		math.IsNaN(longitude) || math.IsInf(longitude, 0) ||
		math.IsNaN(utcOffsetMinutes) || math.IsInf(utcOffsetMinutes, 0) {
		return SolarEvents{SolarNoon: 720}
	}

	doy := float64(dayOfYear(year, month, day))
	daysInYear := 365.0
	if isLeap(year) {
		daysInYear = 366.0
	}
	gamma := 2.0 * math.Pi / daysInYear * (doy - 1.0)

	eqtime := 229.18 * (0.000075 + 0.001868*math.Cos(gamma) -
		0.032077*math.Sin(gamma) -
		0.014615*math.Cos(2.0*gamma) -
		0.040849*math.Sin(2.0*gamma))

	decl := 0.006918 - 0.399912*math.Cos(gamma) + 0.070257*math.Sin(gamma) -
		0.006758*math.Cos(2.0*gamma) +
		0.000907*math.Sin(2.0*gamma) -
		0.002697*math.Cos(3.0*gamma) +
		0.00148*math.Sin(3.0*gamma)

	latRad := latitude * math.Pi / 180.0
	noonUTC := 720.0 - 4.0*longitude - eqtime

	hourAngle := func(zenith float64) (float64, bool) {
		zRad := zenith * math.Pi / 180.0
		cosHA := (math.Cos(zRad) / (math.Cos(latRad) * math.Cos(decl))) - math.Tan(latRad)*math.Tan(decl)
		if cosHA < -1.0 || cosHA > 1.0 {
			return 0, false
		}
		return math.Acos(cosHA) * 180.0 / math.Pi, true
	}

	toLocal := func(utcMin float64) float64 {
		return normalizeMinutes(utcMin + utcOffsetMinutes)
	}

	ev := SolarEvents{
		SolarNoon: toLocal(noonUTC),
	}
	if ha, ok := hourAngle(zenithSunrise); ok {
		sr := toLocal(noonUTC - 4.0*ha)
		ss := toLocal(noonUTC + 4.0*ha)
		ev.Sunrise = &sr
		ev.Sunset = &ss
	}
	if ha, ok := hourAngle(zenithCivil); ok {
		cd := toLocal(noonUTC - 4.0*ha)
		ck := toLocal(noonUTC + 4.0*ha)
		ev.CivilDawn = &cd
		ev.CivilDusk = &ck
	}
	return ev
}

func FormatMinutes(minutes float64) string {
	total := int(math.Round(normalizeMinutes(minutes))) % 1440
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}

func ParseClock(text string) (float64, bool) {
	parts := strings.SplitN(strings.TrimSpace(text), ":", 2)
	if len(parts) != 2 {
		return 0, false
	}
	h, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	m, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil || h < 0 || h >= 24 || m < 0 || m >= 60 {
		return 0, false
	}
	return float64(h*60 + m), true
}

// ResolveRuleTime converts "HH:MM" or solar expressions like "sunrise",
// "sunrise+15", "sunset-30", "dawn", "dusk", "noon" into normalized "HH:MM".
func ResolveRuleTime(spec string, ev SolarEvents) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(spec))
	if s == "" {
		return "", false
	}
	if min, ok := ParseClock(s); ok {
		return FormatMinutes(min), true
	}

	var baseName string
	var offset int
	if idx := strings.IndexAny(s, "+-"); idx >= 0 {
		baseName = strings.TrimSpace(s[:idx])
		off, err := strconv.Atoi(strings.TrimSpace(s[idx:]))
		if err != nil {
			return "", false
		}
		offset = off
	} else {
		baseName = s
	}

	var baseMin *float64
	switch baseName {
	case "sunrise":
		baseMin = ev.Sunrise
	case "sunset":
		baseMin = ev.Sunset
	case "dawn", "civil_dawn":
		baseMin = ev.CivilDawn
	case "dusk", "civil_dusk":
		baseMin = ev.CivilDusk
	case "noon", "solar_noon":
		v := ev.SolarNoon
		baseMin = &v
	default:
		return "", false
	}
	if baseMin == nil {
		return "", false
	}
	return FormatMinutes(*baseMin + float64(offset)), true
}

func normalizeMinutes(m float64) float64 {
	v := math.Mod(m, 1440.0)
	if v < 0 {
		v += 1440.0
	}
	return v
}

func dayOfYear(year, month, day int) int {
	days := []int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	total := day
	for i := 0; i < month-1 && i < 12; i++ {
		total += days[i]
	}
	if month > 2 && isLeap(year) {
		total++
	}
	return total
}

func isLeap(year int) bool {
	return (year%4 == 0 && year%100 != 0) || year%400 == 0
}
