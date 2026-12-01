// Package humanize is a Go port of the number, file size and list functions of the
// Python library humanize 4.17.0 (MIT, Jason Moiron and contributors).
//
// The functions take Python-like values, because the Python originals accept anything
// int(), float() or str() accepts and answer with str(value) otherwise. A Value is one of:
//
//	nil        Python None
//	bool       True or False
//	*big.Int   int, of any size
//	float64    float
//	string     str
//	[]Value    list
//	*Dict      dict with string keys, in insertion order
//
// Where the original raises, the Go function returns a *PyError naming the Python
// exception type.
package humanize

import (
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"strings"
)

// Value is a Python value as JSON can carry it. See the package comment.
type Value = any

// Dict is a Python dict with string keys, keeping insertion order.
type Dict struct {
	Keys []string
	Vals []Value
}

// PyError is the exception the Python original raises for the same input.
type PyError struct {
	Type string // the Python exception type, such as "TypeError"
	Msg  string
}

func (e *PyError) Error() string { return e.Type + ": " + e.Msg }

func raise(typ, format string, a ...any) {
	panic(&PyError{Type: typ, Msg: fmt.Sprintf(format, a...)})
}

// catch runs f and turns a raised PyError into an error.
func catch(f func() Value) (v Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			if pe, ok := r.(*PyError); ok {
				v, err = nil, pe
				return
			}
			panic(r)
		}
	}()
	return f(), nil
}

// Int returns a Value holding the integer n.
func Int(n int64) Value { return big.NewInt(n) }

// DecodeJSON reads one JSON value from dec, which must have UseNumber set, keeping
// integers as *big.Int, other numbers as float64 and object keys in order.
func DecodeJSON(dec *json.Decoder) (Value, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	return decodeFrom(dec, tok)
}

func decodeFrom(dec *json.Decoder, tok json.Token) (Value, error) {
	switch t := tok.(type) {
	case nil:
		return nil, nil
	case bool:
		return t, nil
	case string:
		return t, nil
	case json.Number:
		s := string(t)
		if !strings.ContainsAny(s, ".eE") {
			n, ok := new(big.Int).SetString(s, 10)
			if !ok {
				return nil, fmt.Errorf("bad integer %q", s)
			}
			return n, nil
		}
		f, err := t.Float64()
		if err != nil {
			return nil, err
		}
		return f, nil
	case json.Delim:
		switch t {
		case '[':
			out := []Value{}
			for dec.More() {
				v, err := DecodeJSON(dec)
				if err != nil {
					return nil, err
				}
				out = append(out, v)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return out, nil
		case '{':
			d := &Dict{}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				k, _ := kt.(string)
				v, err := DecodeJSON(dec)
				if err != nil {
					return nil, err
				}
				d.Keys = append(d.Keys, k)
				d.Vals = append(d.Vals, v)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return d, nil
		}
	}
	return nil, fmt.Errorf("unexpected JSON token %v", tok)
}

// ParseJSON decodes a whole JSON text into a Value.
func ParseJSON(r io.Reader) (Value, error) {
	dec := json.NewDecoder(r)
	dec.UseNumber()
	return DecodeJSON(dec)
}
