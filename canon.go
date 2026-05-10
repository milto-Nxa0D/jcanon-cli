package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Canonicalize decodes exactly one JSON value and returns a compact encoding.
// Object keys follow encoding/json's deterministic map ordering.
func Canonicalize(data []byte) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()

	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, fmt.Errorf("decode json: %w", err)
	}
	if err := ensureSingleValue(dec); err != nil {
		return nil, err
	}

	canonical, err := canonicalValue(value)
	if err != nil {
		return nil, err
	}

	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(canonical); err != nil {
		return nil, fmt.Errorf("encode canonical json: %w", err)
	}
	return bytes.TrimSuffix(out.Bytes(), []byte("\n")), nil
}

func ensureSingleValue(dec *json.Decoder) error {
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("decode json: multiple top-level values")
		}
		return fmt.Errorf("decode json: %w", err)
	}
	return nil
}

func canonicalValue(value any) (any, error) {
	switch typed := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(typed))
		for key, item := range typed {
			next, err := canonicalValue(item)
			if err != nil {
				return nil, fmt.Errorf("key %q: %w", key, err)
			}
			out[key] = next
		}
		return out, nil
	case []any:
		out := make([]any, len(typed))
		for i, item := range typed {
			next, err := canonicalValue(item)
			if err != nil {
				return nil, fmt.Errorf("index %d: %w", i, err)
			}
			out[i] = next
		}
		return out, nil
	case json.Number:
		normalized, err := normalizeNumber(string(typed))
		if err != nil {
			return nil, fmt.Errorf("number %q: %w", string(typed), err)
		}
		return json.Number(normalized), nil
	case string, bool, nil:
		return typed, nil
	default:
		return nil, fmt.Errorf("unsupported value type %T", value)
	}
}

func normalizeNumber(raw string) (string, error) {
	if raw == "" {
		return "", fmt.Errorf("empty number")
	}

	sign := ""
	text := raw
	if text[0] == '-' {
		sign = "-"
		text = text[1:]
	}
	if text == "" {
		return "", fmt.Errorf("missing digits")
	}

	exponent := 0
	if i := strings.IndexAny(text, "eE"); i >= 0 {
		expText := text[i+1:]
		text = text[:i]
		if expText == "" {
			return "", fmt.Errorf("missing exponent")
		}
		parsed, err := strconv.Atoi(expText)
		if err != nil {
			return "", fmt.Errorf("invalid exponent: %w", err)
		}
		if parsed < -10000 || parsed > 10000 {
			return "", fmt.Errorf("exponent out of range")
		}
		exponent = parsed
	}

	intPart := text
	fracPart := ""
	if i := strings.IndexByte(text, '.'); i >= 0 {
		intPart = text[:i]
		fracPart = text[i+1:]
	}
	if !allDigits(intPart) {
		return "", fmt.Errorf("invalid integer part")
	}
	if fracPart != "" && !allDigits(fracPart) {
		return "", fmt.Errorf("invalid fractional part")
	}

	digits := intPart + fracPart
	point := len(intPart) + exponent

	lead := 0
	for lead < len(digits) && digits[lead] == '0' {
		lead++
	}
	digits = digits[lead:]
	point -= lead
	if digits == "" {
		return "0", nil
	}

	end := len(digits)
	for end > 0 && digits[end-1] == '0' {
		end--
	}
	digits = digits[:end]

	var out strings.Builder
	if sign == "-" {
		out.WriteByte('-')
	}
	switch {
	case point <= 0:
		out.WriteString("0.")
		out.WriteString(strings.Repeat("0", -point))
		out.WriteString(digits)
	case point >= len(digits):
		out.WriteString(digits)
		out.WriteString(strings.Repeat("0", point-len(digits)))
	default:
		out.WriteString(digits[:point])
		out.WriteByte('.')
		out.WriteString(digits[point:])
	}
	return out.String(), nil
}

func allDigits(text string) bool {
	if text == "" {
		return false
	}
	for i := 0; i < len(text); i++ {
		if text[i] < '0' || text[i] > '9' {
			return false
		}
	}
	return true
}
