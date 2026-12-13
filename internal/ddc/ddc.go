package ddc

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	VcpBrightness  uint8  = 0x10
	VcpContrast    uint8  = 0x12
	VcpInputSource uint8  = 0x60
	VcpVolume      uint8  = 0x62
	VcpPowerMode   uint8  = 0xD6

	PowerOn           uint32 = 1
	PowerStandby      uint32 = 2
	PowerSuspend      uint32 = 3
	PowerOff          uint32 = 4
	PowerOffHard      uint32 = 5
	PowerOffWriteOnly uint32 = 6
)

type Capabilities struct {
	Raw      string
	Model    string
	Type     string
	Codes    []uint8
	Values   map[uint8][]uint8
}

func (c *Capabilities) Supports(code uint8) bool {
	for _, v := range c.Codes {
		if v == code {
			return true
		}
	}
	return false
}

// ParseCapabilities parses a MCCS capability string such as
// "(prot(monitor)type(LCD)model(DELL U2723QE)cmds(...)vcp(10 12 60(0F 11 12) D6(01 04 05)))"
func ParseCapabilities(raw string) Capabilities {
	caps := Capabilities{
		Raw:    raw,
		Values: map[uint8][]uint8{},
	}
	if idx := strings.Index(raw, "model("); idx >= 0 {
		rest := raw[idx+len("model("):]
		if end := strings.IndexByte(rest, ')'); end >= 0 {
			caps.Model = strings.TrimSpace(rest[:end])
		}
	}
	if idx := strings.Index(raw, "type("); idx >= 0 {
		rest := raw[idx+len("type("):]
		if end := strings.IndexByte(rest, ')'); end >= 0 {
			caps.Type = strings.TrimSpace(rest[:end])
		}
	}
	vcpBody := extractGroup(raw, "vcp(")
	if vcpBody == "" {
		return caps
	}
	tokens := splitTopLevel(vcpBody)
	for _, tok := range tokens {
		if p := strings.IndexByte(tok, '('); p >= 0 {
			codeStr := strings.TrimSpace(tok[:p])
			inner := strings.TrimSuffix(strings.TrimSpace(tok[p+1:]), ")")
			var vals []uint8
			for _, vt := range strings.Fields(inner) {
				if v, ok := parseHexByte(vt); ok {
					vals = append(vals, v)
				}
			}
			if codeStr == "" {
				if len(caps.Codes) > 0 {
					last := caps.Codes[len(caps.Codes)-1]
					caps.Values[last] = append(caps.Values[last], vals...)
				}
				continue
			}
			if code, ok := parseHexByte(codeStr); ok {
				caps.Codes = append(caps.Codes, code)
				caps.Values[code] = vals
			}
		} else if code, ok := parseHexByte(tok); ok {
			caps.Codes = append(caps.Codes, code)
		}
	}
	return caps
}

func extractGroup(s, prefix string) string {
	idx := strings.Index(s, prefix)
	if idx < 0 {
		return ""
	}
	start := idx + len(prefix)
	depth := 1
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return s[start:i]
			}
		}
	}
	return ""
}

func splitTopLevel(body string) []string {
	var out []string
	var cur strings.Builder
	depth := 0
	for i := 0; i < len(body); i++ {
		ch := body[i]
		switch ch {
		case '(':
			depth++
			cur.WriteByte(ch)
		case ')':
			if depth > 0 {
				depth--
			}
			cur.WriteByte(ch)
			if depth == 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		case ' ', '\t', '\r', '\n':
			if depth == 0 {
				if cur.Len() > 0 {
					out = append(out, cur.String())
					cur.Reset()
				}
			} else {
				cur.WriteByte(ch)
			}
		default:
			cur.WriteByte(ch)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func parseHexByte(s string) (uint8, bool) {
	s = strings.TrimSpace(strings.TrimPrefix(strings.ToLower(s), "0x"))
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseUint(s, 16, 8)
	if err != nil {
		return 0, false
	}
	return uint8(v), true
}

func PickPowerOffValue(supportedD6 []uint8, preferred uint32) uint32 {
	if len(supportedD6) == 0 {
		return preferred
	}
	for _, v := range supportedD6 {
		if uint32(v) == preferred {
			return preferred
		}
	}
	for _, cand := range []uint32{5, 4, 3, 2, 6} {
		for _, v := range supportedD6 {
			if uint32(v) == cand {
				return cand
			}
		}
	}
	return preferred
}

func InputSourceName(code uint8) string {
	switch code {
	case 0x01:
		return "VGA-1"
	case 0x02:
		return "VGA-2"
	case 0x03:
		return "DVI-1"
	case 0x04:
		return "DVI-2"
	case 0x0F:
		return "DisplayPort-1"
	case 0x10:
		return "DisplayPort-2"
	case 0x11:
		return "HDMI-1"
	case 0x12:
		return "HDMI-2"
	case 0x13:
		return "HDMI-3"
	case 0x1B:
		return "USB-C"
	default:
		return fmt.Sprintf("Input 0x%02X", code)
	}
}
