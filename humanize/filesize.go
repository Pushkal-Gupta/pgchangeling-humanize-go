package humanize

// humanize.filesize.naturalsize and humanize.lists.natural_list.

import (
	"math"
	"math/big"
	"strings"
)

var (
	decimalSuffixes = []string{"kB", "MB", "GB", "TB", "PB", "EB", "ZB", "YB", "RB", "QB"}
	binarySuffixes  = []string{"KiB", "MiB", "GiB", "TiB", "PiB", "EiB", "ZiB", "YiB", "RiB", "QiB"}
	gnuSuffixes     = []string{"K", "M", "G", "T", "P", "E", "Z", "Y", "R", "Q"}
)

// mLog is CPython's m_log: log(x) for x > 0, nan for nan, ValueError otherwise.
func mLog(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 1) {
		return x
	}
	if x <= 0 {
		raise("ValueError", "math domain error")
	}
	return cLog(x)
}

func naturalsize(value, binary, gnu, format Value) string {
	suffix := decimalSuffixes
	isGnu := truthy(gnu)
	if isGnu {
		suffix = gnuSuffixes
	} else if truthy(binary) {
		suffix = binarySuffixes
	}
	base := 1000
	if isGnu || truthy(binary) {
		base = 1024
	}
	bytes := pyFloat(value)
	abs := math.Abs(bytes)
	if abs == 1 && !isGnu {
		return percentFormat("%d Byte", floatToInt(bytes))
	}
	if abs < float64(base) {
		if isGnu {
			return intStr(floatToInt(bytes)) + "B"
		}
		return percentFormat("%d Bytes", floatToInt(bytes))
	}
	// int(min(log(abs_bytes, base), len(suffix))); min keeps the first unless the
	// second is smaller, so a NaN logarithm survives and int() raises.
	lg := mLog(abs) / mLog(float64(base))
	n := float64(len(suffix))
	if n < lg {
		lg = n
	}
	exp := int(floatToInt(lg).Int64())
	if isNumber(format) {
		// `format % x` is Python's float modulo: it converts format to a float (an int
		// too large raises OverflowError) and cannot fail otherwise, as x is never zero
		// here; then float + str raises TypeError.
		pyFloat(format)
		raise("TypeError", "unsupported operand type(s) for +: 'float' and 'str'")
	}
	fmtStr := sizeFormatOperand(format)
	if exp < len(suffix) {
		scaled := abs / pyFloat(new(big.Int).Exp(big.NewInt(int64(base)), big.NewInt(int64(exp)), nil))
		if math.Abs(pyFloat(percentFormat(fmtStr, scaled))) >= float64(base) {
			exp++
		}
	}
	space := " "
	if isGnu {
		space = ""
	}
	div := pyFloat(new(big.Int).Exp(big.NewInt(int64(base)), big.NewInt(int64(exp)), nil))
	return percentFormat(fmtStr, bytes/div) + space + suffix[pyIndex(exp-1, len(suffix))]
}

// pyIndex maps a Python index (negative from the end) onto a slice of length n.
func pyIndex(i, n int) int {
	if i < 0 {
		i += n
	}
	if i < 0 || i >= n {
		raise("IndexError", "tuple index out of range")
	}
	return i
}

func sizeFormatOperand(format Value) string {
	s, ok := format.(string)
	if !ok {
		raise("TypeError", "unsupported operand type(s) for %%: '%s' and 'float'", typeName(format))
	}
	return s
}

func naturalList(items Value) string {
	var strs []string
	switch x := items.(type) {
	case []Value:
		for _, e := range x {
			strs = append(strs, pyStr(e))
		}
	case string:
		for _, r := range x {
			strs = append(strs, string(r))
		}
	case *Dict:
		strs = append(strs, x.Keys...)
	default:
		raise("TypeError", "'%s' object is not iterable", typeName(items))
	}
	switch len(strs) {
	case 0:
		return ""
	case 1:
		return strs[0]
	case 2:
		return strs[0] + " and " + strs[1]
	}
	return strings.Join(strs[:len(strs)-1], ", ") + " and " + strs[len(strs)-1]
}
