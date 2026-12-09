package humanize

// fmt % arg with a single, non-tuple argument: Python's printf-style formatting as
// CPython 3.12 does it (Objects/unicodeobject.c, PyUnicode_Format).

import (
	"math"
	"math/big"
	"strings"
)

const (
	fLJust = 1 << iota
	fSign
	fBlank
	fAlt
	fZero
)

// percentFormat is `format % arg` where arg is not a tuple or a mapping.
func percentFormat(format string, arg Value) string {
	rs := []rune(format)
	var out strings.Builder
	used := false
	pos := 0
	for pos < len(rs) {
		if rs[pos] != '%' {
			out.WriteRune(rs[pos])
			pos++
			continue
		}
		pos++
		if pos < len(rs) && rs[pos] == '%' {
			out.WriteByte('%')
			pos++
			continue
		}
		if pos < len(rs) && rs[pos] == '(' {
			raise("TypeError", "format requires a mapping")
		}
		incomplete := func() { raise("ValueError", "incomplete format") }
		next := func() rune {
			if pos >= len(rs) {
				incomplete()
			}
			c := rs[pos]
			pos++
			return c
		}
		flags := 0
		var ch rune
	flagLoop:
		for {
			ch = next()
			switch ch {
			case '-':
				flags |= fLJust
			case '+':
				flags |= fSign
			case ' ':
				flags |= fBlank
			case '#':
				flags |= fAlt
			case '0':
				flags |= fZero
			default:
				break flagLoop
			}
		}
		width, prec := -1, -1
		takeArg := func() Value {
			if used {
				raise("TypeError", "not enough arguments for format string")
			}
			used = true
			return arg
		}
		if ch == '*' {
			if _, ok := takeArg().(*big.Int); !ok {
				raise("TypeError", "* wants int")
			}
			raise("TypeError", "not enough arguments for format string")
		} else if ch >= '0' && ch <= '9' {
			width = int(ch - '0')
			for {
				ch = next()
				if ch < '0' || ch > '9' {
					break
				}
				if width > (math.MaxInt64-int(ch-'0'))/10 {
					raise("ValueError", "width too big")
				}
				width = width*10 + int(ch-'0')
			}
		}
		if ch == '.' {
			prec = 0
			ch = next()
			if ch == '*' {
				if _, ok := takeArg().(*big.Int); !ok {
					raise("TypeError", "* wants int")
				}
				raise("TypeError", "not enough arguments for format string")
			} else if ch >= '0' && ch <= '9' {
				prec = int(ch - '0')
				for {
					ch = next()
					if ch < '0' || ch > '9' {
						break
					}
					if prec > (math.MaxInt32-int(ch-'0'))/10 {
						raise("ValueError", "precision too big")
					}
					prec = prec*10 + int(ch-'0')
				}
			}
		}
		if ch == 'h' || ch == 'l' || ch == 'L' {
			ch = next()
		}
		v := takeArg()
		var body string
		sign := false
		switch ch {
		case 's', 'r', 'a':
			switch ch {
			case 's':
				body = pyStr(v)
			case 'r':
				body = pyRepr(v)
			default:
				body = pyASCII(v)
			}
			if prec >= 0 {
				r := []rune(body)
				if len(r) > prec {
					body = string(r[:prec])
				}
			}
		case 'i', 'd', 'u', 'o', 'x', 'X':
			sign = true
			body = printfLong(v, ch, flags, prec)
		case 'e', 'E', 'f', 'F', 'g', 'G':
			sign = true
			p := prec
			if p < 0 {
				p = 6
			}
			if p > 1<<30 {
				unsupported("a precision of more than 2**30 digits")
			}
			body = formatFloatShort(asDouble(v), byte(ch), p, flags&fAlt != 0, false, false)
		case 'c':
			switch x := v.(type) {
			case *big.Int:
				if !x.IsInt64() || x.Int64() < 0 || x.Int64() > 0x10ffff {
					raise("OverflowError", "%%c arg not in range(0x110000)")
				}
				body = string(rune(x.Int64()))
			case string:
				if runeLen(x) != 1 {
					raise("TypeError", "%%c requires int or char")
				}
				body = x
			default:
				raise("TypeError", "%%c requires int or char")
			}
		default:
			raise("ValueError", "unsupported format character '%c' (0x%x) at index %d", ch, ch, pos-1)
		}
		out.WriteString(printfOutput(body, sign, flags, width, ch, out.String()))
	}
	if !used {
		raise("TypeError", "not all arguments converted during string formatting")
	}
	return out.String()
}

func printfLong(v Value, ch rune, flags, prec int) string {
	var n *big.Int
	switch x := v.(type) {
	case bool, *big.Int:
		n, _ = asBigInt(x)
	case float64:
		if ch == 'o' || ch == 'x' || ch == 'X' {
			raise("TypeError", "%%%c format: an integer is required, not float", ch)
		}
		n = floatToInt(x)
	default:
		if ch == 'o' || ch == 'x' || ch == 'X' {
			raise("TypeError", "%%%c format: an integer is required, not %s", ch, typeName(v))
		}
		raise("TypeError", "%%%c format: a real number is required, not %s", ch, typeName(v))
	}
	base := 10
	switch ch {
	case 'o':
		base = 8
	case 'x', 'X':
		base = 16
	}
	abs := new(big.Int).Abs(n)
	var digits string
	if base == 10 {
		digits = intStr(abs)
	} else {
		digits = abs.Text(base)
	}
	if ch == 'X' {
		digits = strings.ToUpper(digits)
	}
	if prec > len(digits) {
		checkLength(prec, digits)
		digits = strings.Repeat("0", prec-len(digits)) + digits
	}
	if flags&fAlt != 0 {
		switch ch {
		case 'o':
			digits = "0o" + digits
		case 'x':
			digits = "0x" + digits
		case 'X':
			digits = "0X" + digits
		}
	}
	if n.Sign() < 0 {
		return "-" + digits
	}
	return digits
}

// printfOutput is unicode_format_arg_output: sign, zero or space padding, justification.
// before is the text the result already holds.
func printfOutput(body string, sign bool, flags, width int, ch rune, before string) string {
	fill := ' '
	if sign && flags&fZero != 0 {
		fill = '0'
	}
	rs := []rune(body)
	var signChar rune
	if sign {
		if len(rs) > 0 && (rs[0] == '-' || rs[0] == '+') {
			signChar = rs[0]
			rs = rs[1:]
		} else if flags&fSign != 0 {
			signChar = '+'
		} else if flags&fBlank != 0 {
			signChar = ' '
		} else {
			sign = false
		}
	}
	length := len(rs)
	if width < length {
		width = length
	} else if width > length {
		checkLength(width, before+body)
	}
	var b strings.Builder
	if sign {
		if fill != ' ' {
			b.WriteRune(signChar)
		}
		if width > length {
			width--
		}
	}
	prefixLen := 0
	if flags&fAlt != 0 && (ch == 'x' || ch == 'X' || ch == 'o') {
		prefixLen = 2
		if fill != ' ' {
			b.WriteString(string(rs[:2]))
		}
		width -= 2
		if width < 0 {
			width = 0
		}
		length -= 2
	}
	if width > length && flags&fLJust == 0 {
		b.WriteString(strings.Repeat(string(fill), width-length))
		width = length
	}
	if fill == ' ' {
		if sign {
			b.WriteRune(signChar)
		}
		if prefixLen > 0 {
			b.WriteString(string(rs[:2]))
		}
	}
	b.WriteString(string(rs[prefixLen:]))
	if width > length {
		b.WriteString(strings.Repeat(" ", width-length))
	}
	return b.String()
}
