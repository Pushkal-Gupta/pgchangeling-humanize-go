// Package oracle answers the names of the release-testing oracles in qa/oracle/, which
// carry values a JSON tape cannot hold, as the Python wrappers do, then calls the port's
// own function; every other name goes to humanize.Call unchanged. The adapter and the tape
// test call it. Like the adapter, it is test plumbing and not part of the port:
//
//   - special_float:<fn>(convert, *args, **kwargs): each argument named in convert (a
//     position in args, from 0, or a keyword) is the text "nan", "inf" or "-inf", read as
//     float() reads it;
//   - big_int:<fn>(convert, *args, **kwargs): each argument named in convert is an int of
//     any length in decimal text;
//   - digest:<fn>(*args, **kwargs): a str answer is replaced by "<length> <sha256>", its
//     length in characters and the SHA-256 of its UTF-8 bytes in hex.
package oracle

import (
	"crypto/sha256"
	"encoding/hex"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Pushkal-Gupta/pgchangeling-humanize-go/humanize"
)

// Call is humanize.Call, with the oracles' names (special_float:, big_int: and digest:)
// answered here.
func Call(fn string, args []humanize.Value, kwargs *humanize.Dict) (humanize.Value, error) {
	if i := strings.LastIndexByte(fn, ':'); i >= 0 {
		switch module := fn[:i]; module {
		case "special_float", "big_int", "digest":
			return call(module, "humanize:"+fn[i+1:], args, kwargs)
		}
	}
	return humanize.Call(fn, args, kwargs)
}

func call(module, fn string, args []humanize.Value, kwargs *humanize.Dict) (humanize.Value, error) {
	if module == "digest" {
		res, err := humanize.Call(fn, args, kwargs)
		if s, ok := res.(string); ok && err == nil {
			sum := sha256.Sum256([]byte(s))
			return strconv.Itoa(utf8.RuneCountInString(s)) + " " + hex.EncodeToString(sum[:]), nil
		}
		return res, err
	}
	unsupported := func(what string) error { return &humanize.Unsupported{What: module + " " + what} }
	if len(args) == 0 {
		return nil, unsupported("without the arguments to convert")
	}
	keys, ok := args[0].([]humanize.Value)
	if !ok {
		return nil, unsupported("without the arguments to convert")
	}
	rest := append([]humanize.Value(nil), args[1:]...)
	var kw *humanize.Dict
	if kwargs != nil {
		kw = &humanize.Dict{Keys: kwargs.Keys, Vals: append([]humanize.Value(nil), kwargs.Vals...)}
	}
	for _, key := range keys {
		var slot *humanize.Value
		switch k := key.(type) {
		case *big.Int:
			if k.IsInt64() && k.Int64() >= 0 && k.Int64() < int64(len(rest)) {
				slot = &rest[k.Int64()]
			}
		case string:
			for i := 0; kw != nil && i < len(kw.Vals); i++ {
				if kw.Keys[i] == k {
					slot = &kw.Vals[i]
				}
			}
		}
		if slot == nil {
			return nil, unsupported("naming an argument that is not there")
		}
		text, isText := (*slot).(string)
		if !isText {
			return nil, unsupported("with an argument that is not text")
		}
		var v humanize.Value
		switch module {
		case "special_float":
			f, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return nil, unsupported("with the text " + strconv.Quote(text))
			}
			v = f
		default: // big_int
			n, ok := new(big.Int).SetString(text, 10)
			if !ok {
				return nil, unsupported("with the text " + strconv.Quote(text))
			}
			v = n
		}
		*slot = v
	}
	return humanize.Call(fn, rest, kw)
}
