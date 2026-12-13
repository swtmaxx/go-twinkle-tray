package gamma

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

type Breakpoint struct {
	Input  float64
	Output float64
}

// ParseBreakpoints parses "0:10,50:40,100:100" into sorted breakpoints.
func ParseBreakpoints(raw string) []Breakpoint {
	var pts []Breakpoint
	for _, tok := range strings.Split(raw, ",") {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		parts := strings.SplitN(tok, ":", 2)
		if len(parts) != 2 {
			continue
		}
		inV, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
		outV, err2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		if err1 != nil || err2 != nil {
			continue
		}
		inV = clamp(inV, 0, 100)
		outV = clamp(outV, 0, 100)
		pts = append(pts, Breakpoint{Input: inV, Output: outV})
	}
	sort.Slice(pts, func(i, j int) bool { return pts[i].Input < pts[j].Input })
	return pts
}

// MapBrightness applies piecewise linear remapping when breakpoints are present.
func MapBrightness(val float64, pts []Breakpoint) float64 {
	val = clamp(val, 0, 100)
	if len(pts) == 0 {
		return val
	}
	if val <= pts[0].Input {
		return pts[0].Output
	}
	last := pts[len(pts)-1]
	if val >= last.Input {
		return last.Output
	}
	for i := 0; i < len(pts)-1; i++ {
		a, b := pts[i], pts[i+1]
		if val >= a.Input && val <= b.Input {
			span := b.Input - a.Input
			if span <= 0 {
				return b.Output
			}
			t := (val - a.Input) / span
			return a.Output + t*(b.Output-a.Output)
		}
	}
	return val
}

// ScaleFactor maps brightness 0..100 into [minFactor, 1.0].
func ScaleFactor(brightness int, minFactor float64) float64 {
	b := clamp(float64(brightness), 0, 100) / 100.0
	minFactor = clamp(minFactor, 0.05, 1.0)
	return minFactor + (1.0-minFactor)*b
}

// BuildRamp builds a 3x256 RGB gamma ramp scaled by factor (0.05..1.0).
func BuildRamp(factor float64) [3][256]uint16 {
	factor = clamp(factor, 0.05, 1.0)
	var ramp [3][256]uint16
	for i := 0; i < 256; i++ {
		norm := float64(i) / 255.0
		v := uint16(math.Round(norm * factor * 65535.0))
		ramp[0][i] = v
		ramp[1][i] = v
		ramp[2][i] = v
	}
	return ramp
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
