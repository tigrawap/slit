package ansi

import (
	"bytes"
	"strconv"
	"strings"
)

type RuneAttr struct {
	Fg    uint8
	Bg    uint8
	Style uint8
}

type Astring struct {
	Runes []rune
	Attrs []RuneAttr
}

type Style uint8

const (
	StyleNormal Style = iota
	StyleBold
)

type Color uint8

const (
	ColorBlack Color = iota
	ColorRed
	ColorGreen
	ColorYellow
	ColorBlue
	ColorMagenta
	ColorCyan
	ColorGray
)

func FgColor(color Color) uint8 {
	return uint8(color) + 30
}

func BgColor(color Color) uint8 {
	return uint8(color) + 40
}

// NewAstring returns new Astring, struct containing bytes converted to runes and ansi attributes per rune
func NewAstring(src []byte) Astring {
	var attr RuneAttr
	var r rune

	rr := bytes.Runes(src)
	max := len(rr)
	astring := Astring{
		make([]rune, max),
		make([]RuneAttr, max),
	}
	ri := 0
	for i := 0; i < len(rr); i++ {
		r = rr[i]
		if r == 27 && i != max-1 { // [27 91] is control sequence
			if rr[i+1] == 91 {
				if end, ok := parseSGR(rr, i+2, &attr); ok {
					i = end
					continue
				}
				// Ignore bare/unterminated CSI introducer as before when no 'm' follows
				if !hasSGRTerminator(rr[i+2:]) {
					i = i + 1
					continue
				}
			}
			if rr[i+1] == 40 || rr[i+1] == 41 { // [27 {40,41}] is charset shift sequence, ignore
				i += 2 // all shift sequences are two bytes
				continue
			}
		} else if r == 8 { // CTRL+H/Backspace
			if i > 0 && len(rr) > i+1 {
				prevChar := rr[i-1]
				nextChar := rr[i+1]
				i++ // Will move 1 char forward to skip next char, we are using it now
				astring.Runes[ri-1] = nextChar
				if prevChar == nextChar {
					astring.Attrs[ri-1].Fg = FgColor(ColorRed)
					astring.Attrs[ri-1].Style = uint8(StyleBold)
				} else if prevChar == '_' {
					astring.Attrs[ri-1].Fg = FgColor(ColorGreen)
					astring.Attrs[ri-1].Style = uint8(StyleBold)
				}
				continue // No need to advance ri, used previous one

			}
		}
		astring.Runes[ri] = r
		astring.Attrs[ri] = attr
		ri++
	}
	astring.Runes = astring.Runes[:ri]
	astring.Attrs = astring.Attrs[:ri]
	return astring
}

func hasSGRTerminator(rr []rune) bool {
	for _, ch := range rr {
		if ch == 'm' {
			return true
		}
	}
	return false
}

// parseSGR parses an ANSI SGR parameter sequence starting immediately after ESC [.
// If rr[start:] begins with valid SGR parameters terminated by 'm', it updates attr
// and returns the index of 'm' and true.
func parseSGR(rr []rune, start int, attr *RuneAttr) (int, bool) {
	end := start
	for end < len(rr) {
		ch := rr[end]
		if (ch >= '0' && ch <= '9') || ch == ';' || ch == ':' {
			end++
			continue
		}
		break
	}
	if end >= len(rr) || rr[end] != 'm' {
		return 0, false
	}

	next := *attr
	if end == start {
		next = RuneAttr{}
		*attr = next
		return end, true
	}

	data := string(rr[start:end])
	parts := strings.Split(data, ";")
	for idx := 0; idx < len(parts); idx++ {
		part := parts[idx]
		if part == "" {
			next = RuneAttr{}
			continue
		}
		if strings.ContainsRune(part, ':') {
			if !applyColonSGR(part, &next) {
				return 0, false
			}
			continue
		}
		f, err := strconv.Atoi(part)
		if err != nil {
			return 0, false
		}
		switch {
		case f == 0:
			next = RuneAttr{}
		case f >= 30 && f <= 37:
			next.Fg = uint8(f)
		case f == 39:
			next.Fg = 0
		case f >= 40 && f <= 47:
			next.Bg = uint8(f)
		case f == 49:
			next.Bg = 0
		case f >= 90 && f <= 97:
			next.Fg = uint8(f - 90 + 30)
			next.Style = uint8(StyleBold)
		case f >= 100 && f <= 107:
			next.Bg = uint8(f - 100 + 40)
		case f == 38 || f == 48:
			consumed, ok := applyExtendedColor(f == 38, parts[idx+1:], &next)
			if !ok {
				return 0, false
			}
			idx += consumed
		default:
			next.Style = uint8(f)
		}
	}

	*attr = next
	return end, true
}

func applyColonSGR(part string, attr *RuneAttr) bool {
	sub := strings.Split(part, ":")
	if len(sub) < 3 {
		return false
	}
	code, err := strconv.Atoi(sub[0])
	if err != nil || (code != 38 && code != 48) {
		return false
	}
	mode, err := strconv.Atoi(sub[1])
	if err != nil {
		return false
	}
	isFg := code == 38
	switch mode {
	case 5:
		n, err := strconv.Atoi(sub[2])
		if err != nil || n < 0 || n > 255 {
			return false
		}
		setExtendedColor(isFg, uint8(n), attr)
		return true
	case 2:
		// Both 38:2:R:G:B and ITU T.416 38:2:colorspace:R:G:B are used in the wild.
		rgbStart := 2
		if len(sub) >= 6 {
			rgbStart = 3
		} else if len(sub) < 5 {
			return false
		}
		r, errR := strconv.Atoi(sub[rgbStart])
		g, errG := strconv.Atoi(sub[rgbStart+1])
		b, errB := strconv.Atoi(sub[rgbStart+2])
		if errR != nil || errG != nil || errB != nil || !validRGB(r, g, b) {
			return false
		}
		setExtendedColor(isFg, rgbTo256(r, g, b), attr)
		return true
	default:
		return false
	}
}

func applyExtendedColor(isFg bool, rest []string, attr *RuneAttr) (int, bool) {
	if len(rest) == 0 {
		return 0, false
	}
	mode, err := strconv.Atoi(rest[0])
	if err != nil {
		return 0, false
	}
	switch mode {
	case 5:
		if len(rest) < 2 {
			return 0, false
		}
		n, err := strconv.Atoi(rest[1])
		if err != nil || n < 0 || n > 255 {
			return 0, false
		}
		setExtendedColor(isFg, uint8(n), attr)
		return 2, true
	case 2:
		if len(rest) < 4 {
			return 0, false
		}
		r, errR := strconv.Atoi(rest[1])
		g, errG := strconv.Atoi(rest[2])
		b, errB := strconv.Atoi(rest[3])
		if errR != nil || errG != nil || errB != nil || !validRGB(r, g, b) {
			return 0, false
		}
		setExtendedColor(isFg, rgbTo256(r, g, b), attr)
		return 4, true
	default:
		return 0, false
	}
}

func validRGB(r, g, b int) bool {
	return r >= 0 && r <= 255 && g >= 0 && g <= 255 && b >= 0 && b <= 255
}

func setExtendedColor(isFg bool, color uint8, attr *RuneAttr) {
	if isFg {
		attr.Fg = color
	} else {
		attr.Bg = color
	}
}

// rgbTo256 maps 24-bit RGB values to the nearest xterm 256-color palette index (16..255).
func rgbTo256(r, g, b int) uint8 {
	if r == g && g == b {
		if r < 8 {
			return 16
		}
		if r > 248 {
			return 231
		}
		return uint8(232 + ((r-8)*24)/247)
	}
	ri := (r * 5) / 255
	gi := (g * 5) / 255
	bi := (b * 5) / 255
	return uint8(16 + 36*ri + 6*gi + bi)
}
