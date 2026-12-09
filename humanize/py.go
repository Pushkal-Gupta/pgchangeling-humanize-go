package humanize

// Python's built-ins as the ported functions use them: float(), int(), str(), repr(),
// truthiness, and the exact comparison and division of ints and floats.

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"
)

// maxStrDigits is CPython's default limit on int <-> str conversion (sys.int_info).
const maxStrDigits = 4300

func typeName(v Value) string {
	switch v.(type) {
	case nil:
		return "NoneType"
	case bool:
		return "bool"
	case *big.Int:
		return "int"
	case float64:
		return "float"
	case string:
		return "str"
	case []Value:
		return "list"
	case *Dict:
		return "dict"
	}
	return "object"
}

// --- characters ------------------------------------------------------------------------

// inRanges reports whether r falls in one of the sorted, disjoint ranges.
func inRanges(r rune, rs [][2]rune) (int, bool) {
	lo, hi := 0, len(rs)
	for lo < hi {
		m := (lo + hi) / 2
		switch {
		case r < rs[m][0]:
			hi = m
		case r > rs[m][1]:
			lo = m + 1
		default:
			return m, true
		}
	}
	return 0, false
}

// pyIsSpace is Py_UNICODE_ISSPACE, from the tables of the recorded Python.
func pyIsSpace(r rune) bool {
	if r < 0x80 {
		return (r >= '\t' && r <= '\r') || (r >= 0x1c && r <= 0x1f) || r == ' '
	}
	_, ok := inRanges(r, spaceRanges)
	return ok
}

// asciiSpace is Py_ISSPACE, the C-level ASCII test.
func asciiSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\v' || b == '\f'
}

// decimalValue is Py_UNICODE_TODECIMAL: the digit value of a decimal digit, or -1.
// Every run of decimal digits is whole 0..9 sequences (fuzz/gen_unicode.py checks it),
// so the value is the distance from the start of its run, modulo 10.
func decimalValue(r rune) int {
	if r >= '0' && r <= '9' {
		return int(r - '0')
	}
	if r < 0x80 {
		return -1
	}
	if i, ok := inRanges(r, decimalRanges); ok {
		return int(r-decimalRanges[i][0]) % 10
	}
	return -1
}

// toASCIIDigits is _PyUnicode_TransformDecimalAndSpaceToASCII: non-ASCII spaces become
// ' ', non-ASCII decimal digits their ASCII digit, any other non-ASCII character '?'.
func toASCIIDigits(s string) string {
	ascii := true
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			ascii = false
			break
		}
	}
	if ascii {
		return s
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case r < 127:
			b.WriteRune(r)
		case pyIsSpace(r):
			b.WriteByte(' ')
		default:
			if d := decimalValue(r); d >= 0 {
				b.WriteByte(byte('0' + d))
			} else {
				b.WriteByte('?')
			}
		}
	}
	return b.String()
}

// --- float() and int() -----------------------------------------------------------------

func intToFloat(n *big.Int) float64 {
	if n.IsInt64() {
		i := n.Int64()
		if i > -(1<<53) && i < 1<<53 {
			return float64(i)
		}
	}
	f, _ := new(big.Float).SetInt(n).Float64()
	if math.IsInf(f, 0) {
		raise("OverflowError", "int too large to convert to float")
	}
	return f
}

// pyFloat is float(v).
func pyFloat(v Value) float64 {
	switch x := v.(type) {
	case bool:
		if x {
			return 1
		}
		return 0
	case *big.Int:
		return intToFloat(x)
	case float64:
		return x
	case string:
		f, ok := parseFloatString(x)
		if !ok {
			raise("ValueError", "could not convert string to float: %s", reprStr(x))
		}
		return f
	}
	raise("TypeError", "float() argument must be a string or a real number, not '%s'", typeName(v))
	return 0
}

// asDouble is PyFloat_AsDouble, used by math functions and float formatting: it takes
// numbers only.
func asDouble(v Value) float64 {
	switch x := v.(type) {
	case bool, *big.Int, float64:
		return pyFloat(x)
	}
	raise("TypeError", "must be real number, not %s", typeName(v))
	return 0
}

// stripUnderscores is _Py_string_to_number_with_underscores: an underscore must sit
// between two digits.
func stripUnderscores(s string) (string, bool) {
	if !strings.Contains(s, "_") {
		return s, true
	}
	var b strings.Builder
	var prev byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '_' {
			if !(prev >= '0' && prev <= '9') {
				return "", false
			}
		} else {
			b.WriteByte(c)
			if prev == '_' && !(c >= '0' && c <= '9') {
				return "", false
			}
		}
		prev = c
	}
	if prev == '_' {
		return "", false
	}
	return b.String(), true
}

func parseFloatString(s string) (float64, bool) {
	t, ok := stripUnderscores(toASCIIDigits(s))
	if !ok {
		return 0, false
	}
	i, j := 0, len(t)
	for i < j && asciiSpace(t[i]) {
		i++
	}
	for j > i && asciiSpace(t[j-1]) {
		j--
	}
	t = t[i:j]
	if !validFloatSyntax(t) {
		return 0, false
	}
	if strings.EqualFold(strings.TrimLeft(t, "+-"), "nan") {
		return math.NaN(), true // Go's ParseFloat refuses a signed NaN
	}
	if !dtoaDigitsOK(t) {
		return 0, false
	}
	f, err := strconv.ParseFloat(t, 64)
	if err != nil {
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			return f, true
		}
		return 0, false
	}
	return f, true
}

// validFloatSyntax accepts what PyOS_string_to_double accepts in full:
// [sign] (inf | infinity | nan | digits [. digits] | . digits) [e [sign] digits].
func validFloatSyntax(s string) bool {
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	rest := strings.ToLower(s[i:])
	if rest == "inf" || rest == "infinity" || rest == "nan" {
		return true
	}
	digits := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		digits++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		exp := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			exp++
		}
		if exp == 0 {
			return false
		}
	}
	return i == len(s)
}

// parseIntString is int(s) in base 10.
func parseIntString(s string) (*big.Int, bool) {
	t := toASCIIDigits(s)
	i := 0
	for i < len(t) && asciiSpace(t[i]) {
		i++
	}
	neg := false
	if i < len(t) && (t[i] == '+' || t[i] == '-') {
		neg = t[i] == '-'
		i++
	}
	var b strings.Builder
	prevDigit := false
	ndigits := 0
	for i < len(t) {
		c := t[i]
		if c >= '0' && c <= '9' {
			b.WriteByte(c)
			prevDigit = true
			ndigits++
		} else if c == '_' {
			if !prevDigit || i+1 >= len(t) || t[i+1] < '0' || t[i+1] > '9' {
				return nil, false
			}
			prevDigit = false
		} else {
			break
		}
		i++
	}
	if ndigits == 0 {
		return nil, false
	}
	for i < len(t) && asciiSpace(t[i]) {
		i++
	}
	if i != len(t) {
		return nil, false
	}
	if ndigits > maxStrDigits {
		raise("ValueError", "Exceeds the limit (%d digits) for integer string conversion: value has %d digits; use sys.set_int_max_str_digits() to increase the limit", maxStrDigits, ndigits)
	}
	n, _ := new(big.Int).SetString(b.String(), 10)
	if neg {
		n.Neg(n)
	}
	return n, true
}

func floatToInt(f float64) *big.Int {
	if math.IsNaN(f) {
		raise("ValueError", "cannot convert float NaN to integer")
	}
	if math.IsInf(f, 0) {
		raise("OverflowError", "cannot convert float infinity to integer")
	}
	if f > -(1<<62) && f < 1<<62 {
		return big.NewInt(int64(f))
	}
	n, _ := new(big.Float).SetFloat64(math.Trunc(f)).Int(nil)
	return n
}

// pyInt is int(v).
func pyInt(v Value) *big.Int {
	switch x := v.(type) {
	case bool:
		if x {
			return big.NewInt(1)
		}
		return big.NewInt(0)
	case *big.Int:
		return x
	case float64:
		return floatToInt(x)
	case string:
		n, ok := parseIntString(x)
		if !ok {
			raise("ValueError", "invalid literal for int() with base 10: %s", reprStr(x))
		}
		return n
	}
	raise("TypeError", "int() argument must be a string, a bytes-like object or a real number, not '%s'", typeName(v))
	return nil
}

func isNumber(v Value) bool {
	switch v.(type) {
	case bool, *big.Int, float64:
		return true
	}
	return false
}

// truthy is bool(v).
func truthy(v Value) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case *big.Int:
		return x.Sign() != 0
	case float64:
		return x != 0
	case string:
		return x != ""
	case []Value:
		return len(x) > 0
	case *Dict:
		return len(x.Keys) > 0
	}
	return true
}

// --- str() and repr() ------------------------------------------------------------------

func intStr(n *big.Int) string {
	if n.IsInt64() {
		return strconv.FormatInt(n.Int64(), 10)
	}
	s := n.String()
	d := len(s)
	if n.Sign() < 0 {
		d--
	}
	if d > maxStrDigits {
		raise("ValueError", "Exceeds the limit (%d digits) for integer string conversion; use sys.set_int_max_str_digits() to increase the limit", maxStrDigits)
	}
	return s
}

// floatRepr is repr(float).
func floatRepr(f float64) string {
	return formatFloatShort(f, 'r', 0, false, true, false)
}

// pyStr is str(v).
func pyStr(v Value) string {
	if s, ok := v.(string); ok {
		return s
	}
	return pyRepr(v)
}

// pyRepr is repr(v).
func pyRepr(v Value) string {
	switch x := v.(type) {
	case nil:
		return "None"
	case bool:
		if x {
			return "True"
		}
		return "False"
	case *big.Int:
		return intStr(x)
	case float64:
		return floatRepr(x)
	case string:
		return reprStr(x)
	case []Value:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = pyRepr(e)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *Dict:
		parts := make([]string, len(x.Keys))
		for i, k := range x.Keys {
			parts[i] = reprStr(k) + ": " + pyRepr(x.Vals[i])
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return "<object>"
}

// pyASCII is ascii(v).
func pyASCII(v Value) string {
	r := pyRepr(v)
	var b strings.Builder
	for _, c := range r {
		if c < 0x80 {
			b.WriteRune(c)
		} else {
			writeEscape(&b, c)
		}
	}
	return b.String()
}

// isPrintable is Py_UNICODE_ISPRINTABLE, from the tables of the recorded Python.
func isPrintable(r rune) bool {
	_, ok := inRanges(r, printableRanges)
	return ok
}

const hexdigits = "0123456789abcdef"

func writeEscape(b *strings.Builder, c rune) {
	switch {
	case c <= 0xff:
		b.WriteString(`\x`)
		b.WriteByte(hexdigits[c>>4])
		b.WriteByte(hexdigits[c&15])
	case c <= 0xffff:
		b.WriteString(`\u`)
		for s := 12; s >= 0; s -= 4 {
			b.WriteByte(hexdigits[(c>>s)&15])
		}
	default:
		b.WriteString(`\U`)
		for s := 28; s >= 0; s -= 4 {
			b.WriteByte(hexdigits[(c>>s)&15])
		}
	}
}

// reprStr is repr(str).
func reprStr(s string) string {
	quote := byte('\'')
	if strings.IndexByte(s, '\'') >= 0 && strings.IndexByte(s, '"') < 0 {
		quote = '"'
	}
	var b strings.Builder
	b.WriteByte(quote)
	for _, c := range s {
		switch {
		case c == rune(quote) || c == '\\':
			b.WriteByte('\\')
			b.WriteRune(c)
		case c == '\t':
			b.WriteString(`\t`)
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\r':
			b.WriteString(`\r`)
		case c < ' ' || c == 0x7f:
			writeEscape(&b, c)
		case c < 0x7f:
			b.WriteRune(c)
		case isPrintable(c):
			b.WriteRune(c)
		default:
			writeEscape(&b, c)
		}
	}
	b.WriteByte(quote)
	return b.String()
}

func runeLen(s string) int { return utf8.RuneCountInString(s) }

// --- numbers ---------------------------------------------------------------------------

// exactRat is the exact rational value of a finite number.
func exactRat(v Value) *big.Rat {
	switch x := v.(type) {
	case bool:
		if x {
			return big.NewRat(1, 1)
		}
		return new(big.Rat)
	case *big.Int:
		return new(big.Rat).SetInt(x)
	case float64:
		r := new(big.Rat).SetFloat64(x)
		return r
	}
	return nil
}

// pyCompare compares two numbers exactly, as Python compares int and float: -1, 0, 1.
// The second result is false when either is NaN (every comparison is then False).
func pyCompare(a, b Value, op string) int {
	if !isNumber(a) || !isNumber(b) {
		raise("TypeError", "'%s' not supported between instances of '%s' and '%s'", op, typeName(a), typeName(b))
	}
	fa, aIsF := a.(float64)
	fb, bIsF := b.(float64)
	if aIsF && bIsF {
		switch {
		case fa < fb:
			return -1
		case fa > fb:
			return 1
		case fa == fb:
			return 0
		}
		return 2 // NaN: unordered
	}
	if aIsF && (math.IsNaN(fa) || math.IsInf(fa, 0)) {
		if math.IsNaN(fa) {
			return 2
		}
		if fa > 0 {
			return 1
		}
		return -1
	}
	if bIsF && (math.IsNaN(fb) || math.IsInf(fb, 0)) {
		if math.IsNaN(fb) {
			return 2
		}
		if fb > 0 {
			return -1
		}
		return 1
	}
	return exactRat(a).Cmp(exactRat(b))
}

func less(a, b Value) bool    { return pyCompare(a, b, "<") == -1 }
func greater(a, b Value) bool { return pyCompare(a, b, ">") == 1 }

// intTrueDiv is int / int, correctly rounded like CPython.
func intTrueDiv(a, b *big.Int) float64 {
	if b.Sign() == 0 {
		raise("ZeroDivisionError", "division by zero")
	}
	f, _ := new(big.Rat).SetFrac(a, b).Float64()
	if math.IsInf(f, 0) {
		raise("OverflowError", "integer division result too large for a float")
	}
	return f
}

// trueDiv is a / b for numbers a and b.
func trueDiv(a, b Value) float64 {
	ai, aInt := asBigInt(a)
	bi, bInt := asBigInt(b)
	if aInt && bInt {
		return intTrueDiv(ai, bi)
	}
	fa, fb := pyFloat(a), pyFloat(b)
	if fb == 0 {
		raise("ZeroDivisionError", "float division by zero")
	}
	return fa / fb
}

func asBigInt(v Value) (*big.Int, bool) {
	switch x := v.(type) {
	case bool:
		if x {
			return big.NewInt(1), true
		}
		return big.NewInt(0), true
	case *big.Int:
		return x, true
	}
	return nil, false
}

var bigTen = big.NewInt(10)

func pow10Int(n int) *big.Int {
	return new(big.Int).Exp(bigTen, big.NewInt(int64(n)), nil)
}

// floorDiv and floorMod are Python's // and % on machine ints.
func floorDiv(a, b int) int {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}

func floorMod(a, b int) int {
	m := a % b
	if m != 0 && ((m < 0) != (b < 0)) {
		m += b
	}
	return m
}

// dtoaDigitsOK is the range check of CPython's _Py_dg_strtod on a valid finite number:
// it refuses more than 10**9 digits, not counting leading zeros, or more than 10**9 digits
// after the point (MAX_DIGITS), and float() then raises ValueError.
func dtoaDigitsOK(t string) bool {
	digit := func(i int) bool { return i < len(t) && t[i] >= '0' && t[i] <= '9' }
	i := 0
	if i < len(t) && (t[i] == '+' || t[i] == '-') {
		i++
	}
	for i < len(t) && t[i] == '0' {
		i++
	}
	start := i
	for digit(i) {
		i++
	}
	ndigits, fraclen := i-start, 0
	if i < len(t) && t[i] == '.' {
		i++
		if ndigits == 0 { // zeros after the point and before the first other digit
			start = i
			for i < len(t) && t[i] == '0' {
				i++
			}
			fraclen = i - start
		}
		start = i
		for digit(i) {
			i++
		}
		ndigits += i - start
		fraclen += i - start
	}
	return ndigits <= 1000000000 && fraclen <= 1000000000
}
