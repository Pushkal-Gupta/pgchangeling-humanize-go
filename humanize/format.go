package humanize

// format(value, spec): Python's format specification mini-language for int, float, bool,
// str and None, following CPython 3.12 (Python/formatter_unicode.c and pystrtod.c).

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// dtoa returns the digits (no trailing zeros) and the decimal point position of |x|, as
// _Py_dg_dtoa does: mode 0 is the shortest repr, mode 2 is n significant digits, mode 3
// is n digits after the point. Zero is "0" with decpt 1.
func dtoa(x float64, mode, n int) (string, int) {
	x = math.Abs(x)
	if x == 0 {
		return "0", 1
	}
	if mode == 3 {
		s := strconv.FormatFloat(x, 'f', n, 64)
		intPart, frac, _ := strings.Cut(s, ".")
		digits := intPart + frac
		decpt := len(intPart)
		i := 0
		for i < len(digits) && digits[i] == '0' {
			i++
		}
		digits = digits[i:]
		decpt -= i
		digits = strings.TrimRight(digits, "0")
		if digits == "" {
			return "", -n
		}
		return digits, decpt
	}
	prec := -1
	if mode == 2 {
		prec = n - 1
	}
	s := strconv.FormatFloat(x, 'e', prec, 64)
	mant, exp, _ := strings.Cut(s, "e")
	e, _ := strconv.Atoi(exp)
	digits := strings.Replace(mant, ".", "", 1)
	digits = strings.TrimRight(digits, "0")
	if digits == "" {
		digits = "0"
	}
	return digits, e + 1
}

// formatFloatShort is PyOS_double_to_string with format code 'e', 'f', 'g' or 'r' (upper
// case handled by the caller through upper), and the flags alt, addDot0 and noNeg0.
func formatFloatShort(x float64, code byte, precision int, alt, addDot0, noNeg0 bool) string {
	upper := false
	switch code {
	case 'E', 'F', 'G':
		upper = true
		code += 'a' - 'A'
	}
	if math.IsNaN(x) {
		if upper {
			return "NAN"
		}
		return "nan"
	}
	if math.IsInf(x, 0) {
		s := "inf"
		if upper {
			s = "INF"
		}
		if x < 0 {
			return "-" + s
		}
		return s
	}
	mode := 0
	switch code {
	case 'e':
		mode = 2
		precision++
	case 'f':
		mode = 3
	case 'g':
		mode = 2
		if precision == 0 {
			precision = 1
		}
	case 'r':
		mode = 0
		precision = 0
	}
	digits, decpt := dtoa(x, mode, precision)
	neg := math.Signbit(x)
	if noNeg0 && neg && (digits == "" || digits == "0") {
		neg = false
	}
	digitsLen := len(digits)
	vEnd := digitsLen
	useExp := false
	switch code {
	case 'e':
		useExp = true
		vEnd = precision
	case 'f':
		vEnd = decpt + precision
	case 'g':
		lim := precision
		if addDot0 {
			lim = precision - 1
		}
		if decpt <= -4 || decpt > lim {
			useExp = true
		}
		if alt {
			vEnd = precision
		}
	case 'r':
		if decpt <= -4 || decpt > 16 {
			useExp = true
		}
	}
	exp := 0
	if useExp {
		exp = decpt - 1
		decpt = 1
	}
	vStart := 0
	if decpt <= 0 {
		vStart = decpt - 1
	}
	if !useExp && addDot0 {
		if vEnd <= decpt {
			vEnd = decpt + 1
		}
	} else if vEnd < decpt {
		vEnd = decpt
	}
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	if decpt <= 0 {
		b.WriteString(strings.Repeat("0", decpt-vStart))
		b.WriteByte('.')
		b.WriteString(strings.Repeat("0", -decpt))
	} else {
		b.WriteString(strings.Repeat("0", -vStart))
	}
	if decpt > 0 && decpt <= digitsLen {
		b.WriteString(digits[:decpt])
		b.WriteByte('.')
		b.WriteString(digits[decpt:])
	} else {
		b.WriteString(digits)
	}
	if digitsLen < decpt {
		b.WriteString(strings.Repeat("0", decpt-digitsLen))
		b.WriteByte('.')
		b.WriteString(strings.Repeat("0", vEnd-decpt))
	} else {
		b.WriteString(strings.Repeat("0", vEnd-digitsLen))
	}
	out := b.String()
	if strings.HasSuffix(out, ".") && !alt {
		out = out[:len(out)-1]
	}
	if useExp {
		e := 'e'
		if upper {
			e = 'E'
		}
		sign := '+'
		if exp < 0 {
			sign = '-'
			exp = -exp
		}
		es := strconv.Itoa(exp)
		if len(es) < 2 {
			es = "0" + es
		}
		out += string(e) + string(sign) + es
	}
	if upper {
		out = strings.ToUpper(out)
	}
	return out
}

// --- the specification -----------------------------------------------------------------

type fmtSpec struct {
	fill      rune
	align     rune
	sign      rune
	noNeg0    bool
	alt       bool
	width     int
	thousands rune // 0, ',', '_', or '4' for underscores every four digits
	precision int
	typ       rune
	before    string // the text written ahead of the field (see renderField)
}

func isAlign(r rune) bool { return r == '<' || r == '>' || r == '=' || r == '^' }

// getInteger reads decimal digits (any Unicode decimal) from rs at *pos.
func getInteger(rs []rune, pos *int) (int, int) {
	n, consumed := 0, 0
	for *pos < len(rs) {
		d := decimalValue(rs[*pos])
		if d < 0 {
			break
		}
		if n > (math.MaxInt64-d)/10 {
			raise("ValueError", "Too many decimal digits in format string")
		}
		n = n*10 + d
		*pos++
		consumed++
	}
	return n, consumed
}

func parseSpec(spec string, defaultType, defaultAlign rune, obj Value, before string) fmtSpec {
	rs := []rune(spec)
	f := fmtSpec{fill: ' ', align: defaultAlign, width: -1, precision: -1, typ: defaultType, before: before}
	pos := 0
	fillSet, alignSet := false, false
	if len(rs)-pos >= 2 && isAlign(rs[pos+1]) {
		f.align, f.fill = rs[pos+1], rs[pos]
		fillSet, alignSet = true, true
		pos += 2
	} else if len(rs)-pos >= 1 && isAlign(rs[pos]) {
		f.align = rs[pos]
		alignSet = true
		pos++
	}
	if pos < len(rs) && (rs[pos] == '+' || rs[pos] == '-' || rs[pos] == ' ') {
		f.sign = rs[pos]
		pos++
	}
	if pos < len(rs) && rs[pos] == 'z' {
		f.noNeg0 = true
		pos++
	}
	if pos < len(rs) && rs[pos] == '#' {
		f.alt = true
		pos++
	}
	if !fillSet && pos < len(rs) && rs[pos] == '0' {
		f.fill = '0'
		if !alignSet && defaultAlign == '>' {
			f.align = '='
		}
		pos++
	}
	w, consumed := getInteger(rs, &pos)
	if consumed > 0 {
		f.width = w
	}
	if pos < len(rs) && rs[pos] == ',' {
		f.thousands = ','
		pos++
	}
	if pos < len(rs) && rs[pos] == '_' {
		if f.thousands != 0 {
			raise("ValueError", "Cannot specify both ',' and '_'.")
		}
		f.thousands = '_'
		pos++
	}
	if pos < len(rs) && rs[pos] == ',' && f.thousands == '_' {
		raise("ValueError", "Cannot specify both ',' and '_'.")
	}
	if pos < len(rs) && rs[pos] == '.' {
		pos++
		p, consumed := getInteger(rs, &pos)
		if consumed == 0 {
			raise("ValueError", "Format specifier missing precision")
		}
		f.precision = p
	}
	if len(rs)-pos > 1 {
		raise("ValueError", "Invalid format specifier '%s' for object of type '%s'", spec, typeName(obj))
	}
	if len(rs)-pos == 1 {
		f.typ = rs[pos]
	}
	if f.thousands != 0 {
		switch f.typ {
		case 'd', 'e', 'f', 'g', 'E', 'G', '%', 'F', 0:
		case 'b', 'o', 'x', 'X':
			if f.thousands == '_' {
				f.thousands = '4'
				break
			}
			fallthrough
		default:
			if f.typ > 32 && f.typ < 128 {
				raise("ValueError", "Cannot specify '%c' with '%c'.", f.thousands, f.typ)
			}
			raise("ValueError", "Cannot specify '%c' with '\\x%x'.", f.thousands, f.typ)
		}
	}
	return f
}

// --- numbers ---------------------------------------------------------------------------

// groupDigits is _PyUnicode_InsertThousandsGrouping: digits with sep every group
// digits (group 0: no grouping), left-padded with zeros to at least minWidth.
func groupDigits(digits string, group int, sep string, minWidth int) string {
	var parts []string // built right to left
	remaining := len(digits)
	end := len(digits)
	useSep := false
	emit := func(l int) {
		nZeros := max(0, l-remaining)
		nChars := max(0, min(remaining, l))
		chunk := strings.Repeat("0", nZeros) + digits[end-nChars:end]
		if useSep {
			chunk += sep
		}
		parts = append(parts, chunk)
		end -= nChars
		remaining -= nChars
	}
	broken := false
	if group > 0 {
		for {
			l := min(group, max(remaining, minWidth, 1))
			emit(l)
			useSep = true
			minWidth -= l
			if remaining <= 0 && minWidth <= 0 {
				broken = true
				break
			}
			minWidth -= len(sep)
		}
	}
	if !broken {
		l := max(remaining, minWidth, 1)
		emit(l)
	}
	var b strings.Builder
	for i := len(parts) - 1; i >= 0; i-- {
		b.WriteString(parts[i])
	}
	return b.String()
}

// fillNumber lays out sign, prefix, digits (grouped), decimal and remainder with padding:
// calc_number_widths and fill_number.
func fillNumber(f fmtSpec, signChar rune, prefix, digits string, hasDecimal bool, remainder string, locale bool) string {
	group, sep := 0, ""
	if !locale {
		switch f.thousands {
		case ',':
			group, sep = 3, ","
		case '_':
			group, sep = 3, "_"
		case '4':
			group, sep = 4, "_"
		}
	}
	var sign string
	switch f.sign {
	case '+':
		if signChar == '-' {
			sign = "-"
		} else {
			sign = "+"
		}
	case ' ':
		if signChar == '-' {
			sign = "-"
		} else {
			sign = " "
		}
	default:
		if signChar == '-' {
			sign = "-"
		}
	}
	nDecimal := 0
	if hasDecimal {
		nDecimal = 1
	}
	nonDigit := len(sign) + runeLen(prefix) + nDecimal + runeLen(remainder)
	if f.width > nonDigit+len(digits) {
		checkLength(f.width, f.before+string(f.fill)+sign+prefix+digits+remainder)
	}
	minWidth := 0
	if f.fill == '0' && f.align == '=' {
		minWidth = f.width - nonDigit
	}
	grouped := ""
	if len(digits) > 0 {
		grouped = groupDigits(digits, group, sep, minWidth)
	}
	padding := f.width - (nonDigit + len(grouped))
	var lpad, spad, rpad int
	if padding > 0 {
		switch f.align {
		case '<':
			rpad = padding
		case '^':
			lpad = padding / 2
			rpad = padding - lpad
		case '=':
			spad = padding
		default:
			lpad = padding
		}
	}
	fill := string(f.fill)
	var b strings.Builder
	b.WriteString(strings.Repeat(fill, lpad))
	b.WriteString(sign)
	b.WriteString(prefix)
	b.WriteString(strings.Repeat(fill, spad))
	b.WriteString(grouped)
	if hasDecimal {
		b.WriteByte('.')
	}
	b.WriteString(remainder)
	b.WriteString(strings.Repeat(fill, rpad))
	return b.String()
}

func formatLong(n *big.Int, f fmtSpec) string {
	if f.precision != -1 {
		raise("ValueError", "Precision not allowed in integer format specifier")
	}
	if f.noNeg0 {
		raise("ValueError", "Negative zero coercion (z) not allowed in integer format specifier")
	}
	if f.typ == 'c' {
		if f.sign != 0 {
			raise("ValueError", "Sign not allowed with integer format specifier 'c'")
		}
		if f.alt {
			raise("ValueError", "Alternate form (#) not allowed with integer format specifier 'c'")
		}
		if !n.IsInt64() {
			raise("OverflowError", "Python int too large to convert to C long")
		}
		x := n.Int64()
		if x < 0 || x > 0x10ffff {
			raise("OverflowError", "%%c arg not in range(0x110000)")
		}
		return fillNumber(f, 0, "", "", false, string(rune(x)), false)
	}
	base, prefix := 10, ""
	switch f.typ {
	case 'b':
		base, prefix = 2, "0b"
	case 'o':
		base, prefix = 8, "0o"
	case 'x':
		base, prefix = 16, "0x"
	case 'X':
		base, prefix = 16, "0X"
	}
	if !f.alt {
		prefix = ""
	}
	abs := new(big.Int).Abs(n)
	var digits string
	if base == 10 {
		digits = intStr(abs)
	} else {
		digits = abs.Text(base)
		if f.typ == 'X' {
			digits = strings.ToUpper(digits)
		}
	}
	var signChar rune
	if n.Sign() < 0 {
		signChar = '-'
	}
	return fillNumber(f, signChar, prefix, digits, false, "", f.typ == 'n')
}

func formatFloatSpec(x float64, f fmtSpec) string {
	typ := f.typ
	precision := f.precision
	addDot0 := false
	defaultPrecision := 6
	if typ == 0 {
		addDot0 = true
		typ = 'r'
		defaultPrecision = 0
	}
	if typ == 'n' {
		typ = 'g'
	}
	addPct := false
	if typ == '%' {
		typ = 'f'
		x *= 100
		addPct = true
	}
	if precision > math.MaxInt32 {
		// CPython's format_float_internal: a precision above INT_MAX is refused before
		// any digit is produced.
		raise("ValueError", "precision too big")
	}
	if precision > 1<<30 {
		unsupported("a precision of more than 2**30 digits")
	}
	if precision < 0 {
		precision = defaultPrecision
	} else if typ == 'r' {
		typ = 'g'
	}
	s := formatFloatShort(x, byte(typ), precision, f.alt, addDot0, f.noNeg0)
	if addPct {
		s += "%"
	}
	var signChar rune
	if strings.HasPrefix(s, "-") {
		signChar = '-'
		s = s[1:]
	}
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	digits, rest := s[:i], s[i:]
	hasDecimal := strings.HasPrefix(rest, ".")
	if hasDecimal {
		rest = rest[1:]
	}
	return fillNumber(f, signChar, "", digits, hasDecimal, rest, f.typ == 'n')
}

func formatString(s string, f fmtSpec) string {
	if f.sign != 0 {
		raise("ValueError", "Sign not allowed in string format specifier")
	}
	if f.noNeg0 {
		raise("ValueError", "Negative zero coercion (z) not allowed in format specifier")
	}
	if f.alt {
		raise("ValueError", "Alternate form (#) not allowed in string format specifier")
	}
	if f.align == '=' {
		raise("ValueError", "'=' alignment not allowed in string format specifier")
	}
	if f.typ != 's' {
		raise("ValueError", "Unknown format code '%c' for object of type 'str'", f.typ)
	}
	rs := []rune(s)
	if f.precision >= 0 && len(rs) > f.precision {
		rs = rs[:f.precision]
	}
	n := len(rs)
	pad := f.width - n
	if pad > 0 {
		checkLength(f.width, f.before+string(f.fill)+string(rs))
	}
	var lpad, rpad int
	if pad > 0 {
		switch f.align {
		case '>':
			lpad = pad
		case '^':
			lpad = pad / 2
			rpad = pad - lpad
		default:
			rpad = pad
		}
	}
	fill := string(f.fill)
	return strings.Repeat(fill, lpad) + string(rs) + strings.Repeat(fill, rpad)
}

// pyFormat is format(v, spec).
func pyFormat(v Value, spec string) string { return pyFormatAt(v, spec, "") }

// pyFormatAt is format(v, spec) written into a result that already holds before.
func pyFormatAt(v Value, spec string, before string) string {
	switch x := v.(type) {
	case string:
		if spec == "" {
			return x
		}
		return formatString(x, parseSpec(spec, 's', '<', v, before))
	case bool, *big.Int:
		if spec == "" {
			return pyStr(v)
		}
		n, _ := asBigInt(x)
		f := parseSpec(spec, 'd', '>', v, before)
		switch f.typ {
		case 'b', 'c', 'd', 'o', 'x', 'X', 'n':
			return formatLong(n, f)
		case 'e', 'E', 'f', 'F', 'g', 'G', '%':
			return formatFloatSpec(intToFloat(n), f)
		}
		raise("ValueError", "Unknown format code '%c' for object of type '%s'", f.typ, typeName(v))
	case float64:
		if spec == "" {
			return floatRepr(x)
		}
		f := parseSpec(spec, 0, '>', v, before)
		switch f.typ {
		case 0, 'e', 'E', 'f', 'F', 'g', 'G', 'n', '%':
			return formatFloatSpec(x, f)
		}
		raise("ValueError", "Unknown format code '%c' for object of type 'float'", f.typ)
	}
	if spec == "" {
		return pyStr(v)
	}
	raise("TypeError", "unsupported format string passed to %s.__format__", typeName(v))
	return ""
}
