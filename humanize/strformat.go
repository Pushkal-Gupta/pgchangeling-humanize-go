package humanize

// template.format(*args): Python's str.format with positional arguments only, following
// CPython 3.12 (Objects/stringlib/unicode_format.h). Attribute and item access in a field
// name works for the attributes numbers have (real, imag, numerator, denominator).

import (
	"math"
	"math/big"
	"strings"
)

// Unsupported is raised (as a panic value) for input the port does not handle.
type Unsupported struct{ What string }

func unsupported(what string) { panic(&Unsupported{What: what}) }

// checkLength guards a result padded to n characters, which CPython stores with one, two
// or four bytes per character as the widest character of text needs (charKind). CPython
// raises MemoryError when it cannot allocate the string: on the recording machine (arm64
// macOS, a user address space of less than 2**47 bytes) every request of 2**47 bytes or
// more fails at once; requests from about 0.9966 * 2**47 bytes fail too, by what else is
// mapped. Below that it builds a string of up to terabytes, which the port does not: above
// 2**30 characters it answers unsupported.
func checkLength(n int, text string) {
	if n >= (1<<47)/charKind(text) {
		raise("MemoryError", "")
	}
	if n > 1<<30 {
		unsupported("a result of more than 2**30 characters")
	}
}

// charKind is the number of bytes per character of a CPython string whose widest character
// is the widest in s: 1 up to U+00FF, 2 up to U+FFFF and 4 above.
func charKind(s string) int {
	kind := 1
	for _, r := range s {
		if r > 0xffff {
			return 4
		}
		if r > 0xff {
			kind = 2
		}
	}
	return kind
}

type autoNumber struct {
	state int // 0 unknown, 1 auto, 2 manual
	next  int
}

func strFormat(template string, args []Value) string {
	var an autoNumber
	return buildString(template, args, &an, 2)
}

func buildString(template string, args []Value, an *autoNumber, depth int) string {
	if depth <= 0 {
		raise("ValueError", "Max string recursion exceeded")
	}
	rs := []rune(template)
	var out strings.Builder
	i := 0
	for i < len(rs) {
		c := rs[i]
		if c == '}' {
			if i+1 < len(rs) && rs[i+1] == '}' {
				out.WriteByte('}')
				i += 2
				continue
			}
			raise("ValueError", "Single '}' encountered in format string")
		}
		if c != '{' {
			out.WriteRune(c)
			i++
			continue
		}
		if i+1 < len(rs) && rs[i+1] == '{' {
			out.WriteByte('{')
			i += 2
			continue
		}
		// A replacement field: find its end the way CPython's MarkupIterator does.
		start := i + 1
		j := fieldEnd(rs, start)
		field := rs[start:j]
		i = j + 1
		out.WriteString(renderField(field, args, an, depth, out.String()))
	}
	return out.String()
}

// fieldEnd scans a replacement field that starts at rs[start] (just after its '{') and
// returns the index of the '}' that closes it, raising the ValueError CPython's
// MarkupIterator raises. The field name runs to ':', '!' or '}' outside square brackets
// and may not hold '{'; a conversion is one character, followed by ':' or '}'; the format
// spec counts nested braces.
func fieldEnd(rs []rune, start int) int {
	n := len(rs)
	i := start
	if i >= n {
		raise("ValueError", "Single '{' encountered in format string")
	}
	bracket := false
	for {
		if i >= n {
			raise("ValueError", "expected '}' before end of string")
		}
		c := rs[i]
		if bracket {
			if c == ']' {
				bracket = false
			}
			i++
			continue
		}
		if c == '[' {
			bracket = true
			i++
			continue
		}
		if c == '{' {
			raise("ValueError", "unexpected '{' in field name")
		}
		if c == ':' || c == '!' || c == '}' {
			break
		}
		i++
	}
	if rs[i] == '!' {
		i++
		if i >= n {
			raise("ValueError", "end of string while looking for conversion specifier")
		}
		i++
		if i >= n {
			raise("ValueError", "unmatched '{' in format spec")
		}
		if rs[i] != ':' && rs[i] != '}' {
			raise("ValueError", "expected ':' after conversion specifier")
		}
	}
	if rs[i] == ':' {
		i++
		level := 1
		for ; i < n; i++ {
			if rs[i] == '{' {
				level++
			} else if rs[i] == '}' {
				level--
				if level == 0 {
					break
				}
			}
		}
		if i >= n {
			raise("ValueError", "unmatched '{' in format spec")
		}
	}
	return i
}

// renderField formats one replacement field; before is the text the result already holds.
func renderField(field []rune, args []Value, an *autoNumber, depth int, before string) string {
	// field_name [! conversion] [: format_spec]; brackets in the name may hold ':' or '!'.
	k := 0
	bracket := false
	for k < len(field) {
		c := field[k]
		if c == '[' {
			bracket = true
		} else if c == ']' {
			bracket = false
		} else if !bracket && (c == ':' || c == '!') {
			break
		}
		k++
	}
	name := string(field[:k])
	var conv rune
	spec := ""
	if k < len(field) {
		if field[k] == '!' {
			if k+1 >= len(field) {
				raise("ValueError", "end of string while looking for conversion specifier")
			}
			conv = field[k+1]
			if k+2 < len(field) {
				if field[k+2] != ':' {
					raise("ValueError", "expected ':' after conversion specifier")
				}
				spec = string(field[k+3:])
			}
		} else {
			spec = string(field[k+1:])
		}
	}
	first := name
	restIdx := strings.IndexAny(name, ".[")
	if restIdx >= 0 {
		first = name[:restIdx]
	}
	var idx int
	if first == "" {
		if an.state == 2 {
			raise("ValueError", "cannot switch from manual field specification to automatic field numbering")
		}
		an.state = 1
		idx = an.next
		an.next++
	} else {
		n, ok := fieldNumber(first)
		if !ok {
			raise("KeyError", "%s", reprStr(first))
		}
		if an.state == 1 {
			raise("ValueError", "cannot switch from automatic field numbering to manual field specification")
		}
		an.state = 2
		idx = n
	}
	if idx >= len(args) {
		raise("IndexError", "Replacement index %d out of range for positional args tuple", idx)
	}
	v := args[idx]
	if restIdx >= 0 {
		v = fieldAccess(v, name[restIdx:])
	}
	switch conv {
	case 0:
	case 'r':
		v = pyRepr(v)
	case 's':
		v = pyStr(v)
	case 'a':
		v = pyASCII(v)
	default:
		raise("ValueError", "Unknown conversion specifier %s", string(conv))
	}
	if strings.ContainsRune(spec, '{') {
		spec = buildString(spec, args, an, depth-1)
	}
	// CPython formats an int, a float or a str straight into the result, whose text before
	// the field then sets the width of its characters too; a bool is formatted on its own.
	if _, ok := v.(bool); ok {
		before = ""
	}
	return pyFormatAt(v, spec, before)
}

// fieldNumber is CPython's get_integer for a field name: every character must be a
// Unicode decimal digit (any script), and a number above 2**63-1 raises ValueError
// as soon as it overflows, before any later character is read.
func fieldNumber(s string) (int, bool) {
	n := 0
	for _, r := range s {
		d := decimalValue(r)
		if d < 0 {
			return 0, false
		}
		if n > (math.MaxInt64-d)/10 {
			raise("ValueError", "Too many decimal digits in format string")
		}
		n = n*10 + d
	}
	return n, true
}

// fieldAccess applies the ".attr" and "[key]" parts of a field name to v.
func fieldAccess(v Value, rest string) Value {
	for rest != "" {
		switch rest[0] {
		case '.':
			rest = rest[1:]
			end := strings.IndexAny(rest, ".[")
			if end < 0 {
				end = len(rest)
			}
			attr := rest[:end]
			rest = rest[end:]
			if attr == "" {
				raise("ValueError", "Empty attribute in format string")
			}
			v = getAttr(v, attr)
		case '[':
			end := strings.IndexByte(rest, ']')
			if end < 0 {
				raise("ValueError", "Missing ']' in format string")
			}
			key := rest[1:end]
			if key == "" {
				raise("ValueError", "Empty attribute in format string")
			}
			// Numbers are never subscriptable, and Python looks the item up before it
			// reads what follows the ']'.
			raise("TypeError", "'%s' object is not subscriptable", typeName(v))
		default:
			raise("ValueError", "Only '.' or '[' may follow ']' in format field specifier")
		}
	}
	return v
}

func getAttr(v Value, attr string) Value {
	switch x := v.(type) {
	case bool, *big.Int:
		n, _ := asBigInt(x)
		switch attr {
		case "real", "numerator":
			return n
		case "imag":
			return big.NewInt(0)
		case "denominator":
			return big.NewInt(1)
		}
	case float64:
		switch attr {
		case "real":
			return x
		case "imag":
			return 0.0
		}
	}
	raise("AttributeError", "'%s' object has no attribute '%s'", typeName(v), attr)
	return nil
}
