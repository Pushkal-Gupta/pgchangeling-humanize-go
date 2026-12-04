package humanize

// The functions of humanize.number, without translations (the default English locale).

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

var superscript = map[rune]string{
	'0': "⁰", '1': "¹", '2': "²", '3': "³", '4': "⁴",
	'5': "⁵", '6': "⁶", '7': "⁷", '8': "⁸", '9': "⁹",
	'-': "⁻",
}

var ordinalSuffixes = [10]string{"th", "st", "nd", "rd", "th", "th", "th", "th", "th", "th"}

var apWords = [10]string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine"}

func formatNotFinite(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, -1):
		return "-Inf"
	case math.IsInf(f, 1):
		return "+Inf"
	}
	return ""
}

func finite(f float64) bool { return !math.IsInf(f, 0) && !math.IsNaN(f) }

// isConversionError reports whether a raised value is TypeError or ValueError, the two
// exceptions the original catches around float() and int().
func tryConvert(f func()) (failed bool) {
	defer func() {
		if r := recover(); r != nil {
			if pe, ok := r.(*PyError); ok && (pe.Type == "TypeError" || pe.Type == "ValueError") {
				failed = true
				return
			}
			panic(r)
		}
	}()
	f()
	return false
}

// toIntOrStr is the common prologue: float(value) must be finite, then int(value); on
// TypeError or ValueError the answer is str(value).
func toIntOrStr(value Value) (n *big.Int, early string, done bool) {
	failed := tryConvert(func() {
		if f := pyFloat(value); !finite(f) {
			early, done = formatNotFinite(f), true
			return
		}
		n = pyInt(value)
	})
	if failed {
		return nil, pyStr(value), true
	}
	return n, early, done
}

func ordinal(value, gender Value) string {
	n, early, done := toIntOrStr(value)
	if done {
		return early
	}
	m := new(big.Int).Mod(n, big.NewInt(100)).Int64() // Mod is Euclidean: 0..99
	digit := m % 10
	if m == 11 || m == 12 || m == 13 {
		digit = 0
	}
	_ = gender // both genders use the same English suffixes
	return intStr(n) + ordinalSuffixes[digit]
}

func intcomma(value, ndigits Value) string {
	var result string
	failed := tryConvert(func() {
		switch x := value.(type) {
		case string:
			s := strings.ReplaceAll(x, ",", "")
			value = s
			if f := pyFloat(s); !finite(f) {
				result = formatNotFinite(f)
				return
			}
			if strings.Contains(s, ".") {
				value = pyFloat(s)
			} else {
				value = pyInt(s)
			}
		case bool, *big.Int:
		default:
			if f := pyFloat(value); !finite(f) {
				result = formatNotFinite(f)
				return
			}
		}
	})
	if failed {
		return pyStr(value)
	}
	if result != "" {
		return result
	}
	if ndigits != nil {
		return pyFormat(value, ",."+pyStr(ndigits)+"f")
	}
	return pyFormat(value, ",")
}

var powers []*big.Int

var humanPowers = []string{"thousand", "million", "billion", "trillion", "quadrillion",
	"quintillion", "sextillion", "septillion", "octillion", "nonillion", "decillion", "googol"}

func init() {
	for _, e := range []int{3, 6, 9, 12, 15, 18, 21, 24, 27, 30, 33, 100} {
		powers = append(powers, pow10Int(e))
	}
}

// pyCeilCheck is math.ceil's errors for a float that is not finite.
func pyCeilCheck(f float64) {
	if math.IsNaN(f) {
		raise("ValueError", "cannot convert float NaN to integer")
	}
	if math.IsInf(f, 0) {
		raise("OverflowError", "cannot convert float infinity to integer")
	}
}

func intword(value, format Value) string {
	n, early, done := toIntOrStr(value)
	if done {
		return early
	}
	neg := ""
	if n.Sign() < 0 {
		n = new(big.Int).Neg(n)
		neg = "-"
	}
	if n.Cmp(powers[0]) < 0 {
		return neg + intStr(n)
	}
	// bisect_right(powers, n)
	ord := 0
	for ord < len(powers) && powers[ord].Cmp(n) <= 0 {
		ord++
	}
	largest := ord == len(powers)
	ord--
	power := powers[ord]
	chopped := intTrueDiv(n, power)
	if isNumber(format) {
		return intwordNumberFormat(pyFloat(format), chopped)
	}
	fmtStr := formatOperand(format)
	rounded := pyFloat(percentFormat(fmtStr, chopped))
	if !largest {
		ratio := new(big.Int).Quo(powers[ord+1], power)
		if pyCompare(rounded, ratio, "==") == 0 {
			ord++
			rounded = 1.0
		}
	}
	pyCeilCheck(rounded)
	number := percentFormat(fmtStr, rounded)
	return neg + number + " " + humanPowers[ord]
}

// intwordNumberFormat follows intword with a number as its format. `format % chopped` is
// Python's float modulo, so rounded_value is a float, and the second `format %
// rounded_value` either divides by zero or gives a float, which has no .replace. The carry
// to the next power and math.ceil between them only turn one nonzero float into another,
// so whether the remainder is zero is all that decides the exception.
func intwordNumberFormat(f, chopped float64) string {
	rounded := floatMod(f, chopped)
	floatMod(f, rounded)
	raise("AttributeError", "'float' object has no attribute 'replace'")
	return ""
}

// floatMod is Python's float x % y as far as these callers need it: ZeroDivisionError
// for y == 0, and zero exactly when fmod is zero (Python moves a nonzero remainder to the
// sign of y, which never makes it zero).
func floatMod(x, y float64) float64 {
	if y == 0 {
		raise("ZeroDivisionError", "float modulo")
	}
	return math.Mod(x, y)
}

// formatOperand is the left side of `format % x` in intword. A number there is Python's
// float modulo, whose float result later has no .replace (AttributeError); anything
// else that is not a str cannot take % at all (TypeError).
func formatOperand(format Value) string {
	s, ok := format.(string)
	if !ok {
		raise("TypeError", "unsupported operand type(s) for %%: '%s' and 'float'", typeName(format))
	}
	return s
}

func apnumber(value Value) string {
	n, early, done := toIntOrStr(value)
	if done {
		return early
	}
	if n.Sign() < 0 || n.Cmp(big.NewInt(10)) >= 0 {
		return intStr(n)
	}
	return apWords[n.Int64()]
}

// limitDenominator is Fraction.limit_denominator (CPython 3.12) on an exact rational.
func limitDenominator(r *big.Rat, maxDen int64) *big.Rat {
	md := big.NewInt(maxDen)
	if r.Denom().Cmp(md) <= 0 {
		return new(big.Rat).Set(r)
	}
	p0, q0, p1, q1 := big.NewInt(0), big.NewInt(1), big.NewInt(1), big.NewInt(0)
	n, d := new(big.Int).Set(r.Num()), new(big.Int).Set(r.Denom())
	for {
		a := floorDivBig(n, d)
		q2 := new(big.Int).Add(q0, new(big.Int).Mul(a, q1))
		if q2.Cmp(md) > 0 {
			break
		}
		p0, q0, p1, q1 = p1, q1, new(big.Int).Add(p0, new(big.Int).Mul(a, p1)), q2
		n, d = d, new(big.Int).Sub(n, new(big.Int).Mul(a, d))
	}
	k := floorDivBig(new(big.Int).Sub(md, q0), q1)
	bound1 := new(big.Rat).SetFrac(new(big.Int).Add(p0, new(big.Int).Mul(k, p1)),
		new(big.Int).Add(q0, new(big.Int).Mul(k, q1)))
	bound2 := new(big.Rat).SetFrac(p1, q1)
	d2 := new(big.Rat).Abs(new(big.Rat).Sub(bound2, r))
	d1 := new(big.Rat).Abs(new(big.Rat).Sub(bound1, r))
	if d2.Cmp(d1) <= 0 {
		return bound2
	}
	return bound1
}

func floorDivBig(a, b *big.Int) *big.Int {
	q, m := new(big.Int).QuoRem(a, b, new(big.Int))
	if m.Sign() != 0 && (m.Sign() < 0) != (b.Sign() < 0) {
		q.Sub(q, big.NewInt(1))
	}
	return q
}

// fmt0f is f"{n:.0f}" for an int n: converted to float, then formatted.
func fmt0f(n *big.Int) string {
	return pyFormat(n, ".0f")
}

func fractional(value Value) string {
	var number float64
	var early string
	done := false
	failed := tryConvert(func() {
		number = pyFloat(value)
		if !finite(number) {
			early, done = formatNotFinite(number), true
		}
	})
	if failed {
		return pyStr(value)
	}
	if done {
		return early
	}
	whole := floatToInt(number)
	rest := number - intToFloat(whole)
	r := new(big.Rat).SetFloat64(rest)
	frac := limitDenominator(r, 1000)
	num, den := frac.Num(), frac.Denom()
	if den.Cmp(big.NewInt(1)) == 0 {
		return fmt0f(new(big.Int).Add(whole, num))
	}
	if whole.Sign() == 0 {
		return fmt0f(num) + "/" + fmt0f(den)
	}
	return fmt0f(whole) + " " + fmt0f(new(big.Int).Abs(num)) + "/" + fmt0f(den)
}

func scientific(value, precision Value) string {
	var x float64
	var early string
	done := false
	failed := tryConvert(func() {
		x = pyFloat(value)
		if !finite(x) {
			early, done = formatNotFinite(x), true
		}
	})
	if failed {
		return pyStr(value)
	}
	if done {
		return early
	}
	p := pyInt(precision)
	n := strFormat("{:."+intStr(p)+"e}", []Value{x})
	part1, part2, _ := strings.Cut(n, "e")
	e, _ := strconv.Atoi(part2)
	var b strings.Builder
	b.WriteString(part1)
	b.WriteString(" x 10")
	for _, c := range strconv.Itoa(e) {
		b.WriteString(superscript[c])
	}
	return b.String()
}

// clamp returns nil (Python None) when value is None.
func clamp(value, format, floor, ceil, floorToken, ceilToken Value) Value {
	if value == nil {
		return nil
	}
	if f := asDouble(value); !finite(f) {
		return formatNotFinite(f)
	}
	var token Value
	if floor != nil && less(value, floor) {
		value, token = floor, floorToken
	} else if ceil != nil && greater(value, ceil) {
		value, token = ceil, ceilToken
	} else {
		token = ""
	}
	if s, ok := format.(string); ok {
		return concat(token, strFormat(s, []Value{value}))
	}
	raise("ValueError", "Invalid format. Must be either a valid formatting string, or a function that accepts value and returns a string.")
	return nil
}

// concat is token + s, which needs token to be a str.
func concat(token Value, s string) string {
	t, ok := token.(string)
	if !ok {
		if isNumber(token) {
			raise("TypeError", "unsupported operand type(s) for +: '%s' and 'str'", typeName(token))
		}
		raise("TypeError", "can only concatenate %s (not \"str\") to %s", typeName(token), typeName(token))
	}
	return t + s
}

const metricBig = "kMGTPEZYRQ"

var metricSmall = []string{"m", "μ", "n", "p", "f", "a", "z", "y", "r", "q"}

// pyPow10 is 10 ** n: an int for n >= 0, else the float C pow(10.0, n).
func pyPow10(n int) Value {
	if n >= 0 {
		return pow10Int(n)
	}
	return cPow(10, float64(n))
}

func metric(value, unit, precision Value) string {
	if f := asDouble(value); !finite(f) {
		return formatNotFinite(f)
	}
	exponent := 0
	if pyCompare(value, big.NewInt(0), "!=") != 0 {
		exponent = int(math.Floor(cLog10(math.Abs(asDouble(value)))))
	}
	if exponent >= 33 || exponent < -30 {
		return concat2(scientific(value, sub1(precision)), unit)
	}
	oldBucket := floorDiv(exponent, 3) * 3
	v := trueDiv(value, pyPow10(oldBucket))
	digits := metricDigits(precision, exponent)
	if exponent < 30 && pyRound(math.Abs(v), roundDigits(digits)) >= math.Pow(10, float64(floorMod(exponent, 3)+1)) {
		exponent++
		newBucket := floorDiv(exponent, 3) * 3
		v = trueDiv(v, pyPow10(newBucket-oldBucket))
		digits = metricDigits(precision, exponent)
	}
	ord := ""
	if exponent >= 3 {
		ord = string(metricBig[exponent/3-1])
	} else if exponent < 0 {
		ord = metricSmall[(-exponent-1)/3]
	}
	val := pyFormat(v, "."+strconv.Itoa(metricPrecision(digits))+"f")
	space := " "
	us, isStr := unit.(string)
	if !(truthy(unit) || ord != "") || (isStr && (us == "°" || us == "′" || us == "″")) {
		space = ""
	}
	return val + space + ord + pyStr(unit)
}

// concat2 is s + unit, which needs unit to be a str.
func concat2(s string, unit Value) string {
	u, ok := unit.(string)
	if !ok {
		raise("TypeError", "can only concatenate str (not \"%s\") to str", typeName(unit))
	}
	return s + u
}

// sub1 is precision - 1.
func sub1(p Value) Value {
	switch x := p.(type) {
	case bool, *big.Int:
		n, _ := asBigInt(x)
		return new(big.Int).Sub(n, big.NewInt(1))
	case float64:
		return x - 1
	}
	raise("TypeError", "unsupported operand type(s) for -: '%s' and 'int'", typeName(p))
	return nil
}

// metricDigits is int(max(0, precision - exponent % 3 - 1)), or -1 when that is above
// 2**63-1 (Python keeps it as an int; only the format at the end refuses it).
func metricDigits(precision Value, exponent int) int64 {
	k := big.NewInt(int64(floorMod(exponent, 3) + 1))
	switch x := precision.(type) {
	case bool, *big.Int:
		n, _ := asBigInt(x)
		d := new(big.Int).Sub(n, k)
		if d.Sign() < 0 {
			return 0
		}
		if !d.IsInt64() {
			return -1
		}
		return d.Int64()
	case float64:
		d := (x - float64(floorMod(exponent, 3))) - 1
		if !(d > 0) { // max(0, d) keeps 0 unless d is greater, so NaN gives 0 too
			return 0
		}
		if d >= 9223372036854775808.0 {
			return -1
		}
		return int64(d)
	}
	raise("TypeError", "unsupported operand type(s) for -: '%s' and 'int'", typeName(precision))
	return 0
}

// metricPrecision is the digits as format(value, f".{digits}f") reads them: CPython
// refuses more than 2**63-1 digits while parsing the spec and more than INT_MAX when it
// formats a float. Between 2**30 and INT_MAX the answer is a string of gigabytes, which
// the port does not build.
func metricPrecision(digits int64) int {
	switch {
	case digits < 0:
		raise("ValueError", "Too many decimal digits in format string")
	case digits > math.MaxInt32:
		raise("ValueError", "precision too big")
	case digits > 1<<30:
		unsupported("a precision too large to format")
	}
	return int(digits)
}

// roundDigits is the ndigits round() sees: any count above 330 leaves a float as it is.
func roundDigits(d int64) int {
	if d < 0 || d > 331 {
		return 331
	}
	return int(d)
}

// pyRound is round(x, n) for a float x: correctly rounded through its decimal string.
func pyRound(x float64, n int) float64 {
	if n > 330 {
		return x
	}
	f, _ := strconv.ParseFloat(strconv.FormatFloat(x, 'f', n, 64), 64)
	return f
}
