package chat

import (
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
)

func pythonJSON(v any) string {
	var out strings.Builder
	writePythonJSON(&out, v)
	return out.String()
}

func writePythonJSON(out *strings.Builder, v any) {
	switch value := v.(type) {
	case nil:
		out.WriteString("null")
	case bool:
		if value {
			out.WriteString("true")
		} else {
			out.WriteString("false")
		}
	case string:
		writePythonString(out, value)
	case float64:
		out.WriteString(pythonFloat(value))
	case float32:
		out.WriteString(pythonFloat(float64(value)))
	case int:
		out.WriteString(strconv.Itoa(value))
	case int64:
		out.WriteString(strconv.FormatInt(value, 10))
	case []any:
		out.WriteByte('[')
		for i, item := range value {
			if i > 0 {
				out.WriteString(", ")
			}
			writePythonJSON(out, item)
		}
		out.WriteByte(']')
	case map[string]any:
		out.WriteByte('{')
		for i, key := range slices.Sorted(maps.Keys(value)) {
			if i > 0 {
				out.WriteString(", ")
			}
			writePythonString(out, key)
			out.WriteString(": ")
			writePythonJSON(out, value[key])
		}
		out.WriteByte('}')
	default:
		writePythonString(out, "")
	}
}

func pythonFloat(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case f == math.Trunc(f) && math.Abs(f) < 1e16:
		return strconv.FormatFloat(f, 'f', 0, 64)
	}
	abs := math.Abs(f)
	if abs < 1e-4 || abs >= 1e16 {
		text := strconv.FormatFloat(f, 'e', -1, 64)
		mantissa, exponent, _ := strings.Cut(text, "e")
		sign := exponent[0]
		digits := strings.TrimLeft(exponent[1:], "0")
		if len(digits) < 2 {
			digits = strings.Repeat("0", 2-len(digits)) + digits
		}
		return mantissa + "e" + string(sign) + digits
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func writePythonString(out *strings.Builder, s string) {
	out.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			out.WriteString(`\"`)
		case '\\':
			out.WriteString(`\\`)
		case '\n':
			out.WriteString(`\n`)
		case '\r':
			out.WriteString(`\r`)
		case '\t':
			out.WriteString(`\t`)
		case '\b':
			out.WriteString(`\b`)
		case '\f':
			out.WriteString(`\f`)
		default:
			switch {
			case r < 0x20 || (r >= 0x7f && r <= 0xffff):
				writeEscape(out, r)
			case r > 0xffff:
				high, low := utf16.EncodeRune(r)
				writeEscape(out, high)
				writeEscape(out, low)
			default:
				out.WriteRune(r)
			}
		}
	}
	out.WriteByte('"')
}

func writeEscape(out *strings.Builder, r rune) {
	hex := strconv.FormatInt(int64(r), 16)
	out.WriteString(`\u`)
	out.WriteString(strings.Repeat("0", 4-len(hex)))
	out.WriteString(hex)
}
