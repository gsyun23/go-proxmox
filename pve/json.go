package pve

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// jsonOptions maps PVE's JSON to Go types.
//
// PVE is written in Perl, so the types of its values are inconsistent. It may send the same number as 100 or
// "100", and it represents true and false as 1 and 0.
var jsonOptions = json.JoinOptions(
	json.WithMarshalers(json.MarshalToFunc(func(e *jsontext.Encoder, b bool) error {
		if b {
			return e.WriteToken(jsontext.Int(1))
		}
		return e.WriteToken(jsontext.Int(0))
	})),
	json.WithUnmarshalers(json.JoinUnmarshalers(
		json.UnmarshalFromFunc(func(d *jsontext.Decoder, p *string) (err error) {
			*p, err = text(d)
			return err
		}),
		json.UnmarshalFromFunc(func(d *jsontext.Decoder, p *bool) error { return parse(d, p, parseBool) }),
		json.UnmarshalFromFunc(func(d *jsontext.Decoder, p *int) error { return parse(d, p, parseInt) }),
		json.UnmarshalFromFunc(func(d *jsontext.Decoder, p *int64) error { return parse(d, p, parseInt64) }),
		json.UnmarshalFromFunc(func(d *jsontext.Decoder, p *float64) error { return parse(d, p, parseFloat64) }),
	)),
)

// text reads a single value as a string. null becomes an empty string.
func text(d *jsontext.Decoder) (string, error) {
	v, err := d.ReadValue()
	if err != nil {
		return "", err
	}
	switch v.Kind() {
	case 'n':
		return "", nil
	case '"':
		var s string
		err := json.Unmarshal(v, &s, jsontext.AllowInvalidUTF8(true))
		return s, err
	}
	return string(v), nil
}

// parse converts a single value with convert and stores it in p.
// In PVE, null and an empty string mean that there is no value.
func parse[T any](d *jsontext.Decoder, p *T, convert func(string) (T, error)) error {
	s, err := text(d)
	if err != nil {
		return err
	}
	var zero T
	*p = zero
	if s == "" {
		return nil
	}
	*p, err = convert(s)
	return err
}

func parseBool(s string) (bool, error) {
	switch strings.ToLower(s) {
	case "1", "true", "yes", "on":
		return true, nil
	case "0", "false", "no", "off":
		return false, nil
	}
	return false, fmt.Errorf("invalid boolean: %q", s)
}

func parseInt(s string) (int, error) {
	n, err := parseInt64(s)
	return int(n), err
}

func parseInt64(s string) (int64, error) {
	n, err := strconv.ParseInt(s, 10, 64)
	// Perl may write large integers like 1.5e+15.
	if f, ferr := strconv.ParseFloat(s, 64); err != nil && ferr == nil && f == math.Trunc(f) && math.Abs(f) < 1<<63 {
		return int64(f), nil
	}
	return n, err
}

func parseFloat64(s string) (float64, error) { return strconv.ParseFloat(s, 64) }
