package auth

import (
	"encoding/binary"
	"errors"
	"math"
)

// A decoder for the CBOR subset WebAuthn uses (RFC 8949): unsigned and
// negative integers, byte and text strings, arrays, maps, and the simple
// values false, true and null. Lengths must be definite and nesting is
// bounded, so a hostile attestation cannot cost much memory or time.

const (
	cborMaxDepth = 8
	cborMaxItems = 64
)

var errCBOR = errors.New("auth: malformed CBOR")

type cborMap map[any]any

// cborDecode reads one item from b and returns it with the bytes it used.
// Integers are int64, strings are string, byte strings []byte, arrays []any.
func cborDecode(b []byte) (any, int, error) {
	d := &cborReader{b: b}
	v, err := d.item(0)
	if err != nil {
		return nil, 0, err
	}
	return v, d.pos, nil
}

type cborReader struct {
	b   []byte
	pos int
}

func (d *cborReader) take(n uint64) ([]byte, error) {
	if n > uint64(len(d.b)-d.pos) { //nolint:gosec // the remaining length is never negative
		return nil, errCBOR
	}
	s := d.b[d.pos : d.pos+int(n)] //nolint:gosec // n is bounded by len(b) above
	d.pos += int(n)                //nolint:gosec // n was checked against the remaining length
	return s, nil
}

// head reads the initial byte and its argument.
func (d *cborReader) head() (major byte, arg uint64, err error) {
	hb, err := d.take(1)
	if err != nil {
		return 0, 0, err
	}
	major, info := hb[0]>>5, hb[0]&0x1f
	switch {
	case info < 24:
		return major, uint64(info), nil
	case info > 27:
		return 0, 0, errCBOR // indefinite lengths and reserved values
	}
	raw, err := d.take(1 << (info - 24))
	if err != nil {
		return 0, 0, err
	}
	switch len(raw) {
	case 1:
		arg = uint64(raw[0])
	case 2:
		arg = uint64(binary.BigEndian.Uint16(raw))
	case 4:
		arg = uint64(binary.BigEndian.Uint32(raw))
	default:
		arg = binary.BigEndian.Uint64(raw)
	}
	return major, arg, nil
}

func (d *cborReader) item(depth int) (any, error) {
	if depth > cborMaxDepth {
		return nil, errCBOR
	}
	major, arg, err := d.head()
	if err != nil {
		return nil, err
	}
	switch major {
	case 0:
		if arg > math.MaxInt64 {
			return nil, errCBOR
		}
		return int64(arg), nil
	case 1:
		if arg > math.MaxInt64 {
			return nil, errCBOR
		}
		return -1 - int64(arg), nil
	case 2:
		s, err := d.take(arg)
		return append([]byte(nil), s...), err
	case 3:
		s, err := d.take(arg)
		return string(s), err
	case 4:
		if arg > cborMaxItems {
			return nil, errCBOR
		}
		out := make([]any, 0, arg)
		for range arg {
			v, err := d.item(depth + 1)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case 5:
		if arg > cborMaxItems {
			return nil, errCBOR
		}
		out := make(cborMap, arg)
		for range arg {
			k, err := d.item(depth + 1)
			if err != nil {
				return nil, err
			}
			switch k.(type) {
			case int64, string:
			default:
				return nil, errCBOR
			}
			v, err := d.item(depth + 1)
			if err != nil {
				return nil, err
			}
			out[k] = v
		}
		return out, nil
	case 7:
		switch arg {
		case 20:
			return false, nil
		case 21:
			return true, nil
		case 22:
			return nil, nil
		}
	}
	return nil, errCBOR
}
