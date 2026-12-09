package humanize

// Cases found by release testing (qa/spec.toml, shadow/qa/), each checked against
// humanize 4.17.0 on Python 3.12.3 before the port was changed.

import (
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"
)

func huge400() Value { return pow10Int(400) }

func TestQAFindings(t *testing.T) {
	huge, _ := new(big.Int).SetString("9223372036854775808", 10)
	cases := []struct {
		name   string
		fn     string
		args   []Value
		kwargs *Dict
		want   string // a result, or "!Type" for an exception
	}{
		// CPython refuses a float precision above INT_MAX ("precision too big") before
		// formatting; the port tried to build a string of that many digits and hung.
		{"intcomma precision 2**31", "intcomma", []Value{1234567, 2147483648}, nil, "!ValueError"},
		{"intcomma precision 2**63-1", "intcomma", []Value{1234567, int64(9223372036854775807)}, nil, "!ValueError"},
		{"intcomma precision 2**63", "intcomma", []Value{1234567, huge}, nil, "!ValueError"},
		{"metric precision 2**63-1", "metric", []Value{1500, "", int64(9223372036854775807)}, nil, "!ValueError"},
		{"scientific precision 2**31", "scientific", []Value{1.5, 2147483648}, nil, "!ValueError"},
		{"metric precision 2**31+1", "metric", []Value{1500, "", 2147483649}, nil, "!ValueError"},
		{"metric precision 1e300", "metric", []Value{1500, "", 1e300}, nil, "!ValueError"},
		// A number as intword's or naturalsize's format is Python's float modulo; the
		// port answered unsupported.
		{"intword format 5", "intword", []Value{1200000000, 5}, nil, "!AttributeError"},
		{"intword format 1.5", "intword", []Value{1200000000, 1.5}, nil, "!AttributeError"},
		{"intword format 0.0", "intword", []Value{1953, 0.0}, nil, "!ZeroDivisionError"},
		{"intword format 2 divides", "intword", []Value{2000, 2}, nil, "!ZeroDivisionError"},
		{"intword format True", "intword", []Value{2000, true}, nil, "!AttributeError"},
		{"intword format False", "intword", []Value{2000, false}, nil, "!ZeroDivisionError"},
		{"intword format huge int", "intword", []Value{1000000, huge400()}, nil, "!OverflowError"},
		{"intword small value ignores format", "intword", []Value{5, huge400()}, nil, "5"},
		{"intword googol format 7", "intword", []Value{pow10Int(101), 7}, nil, "!AttributeError"},
		{"naturalsize format -1", "naturalsize", []Value{867361737988, true, false, -1}, nil, "!TypeError"},
		{"naturalsize format huge int", "naturalsize", []Value{3000, false, false, huge400()}, nil, "!OverflowError"},
		{"naturalsize bytes ignore format", "naturalsize", []Value{5, false, false, huge400()}, nil, "5 Bytes"},
		// str.format reads a field number with any Unicode decimal digit and refuses one
		// above 2**63-1; the port used strconv.Atoi (fuzz, seed 1).
		{"clamp field Arabic-Indic zero", "clamp", []Value{1.5, "{\u0660}"}, nil, "1.5"},
		{"clamp field math zero", "clamp", []Value{1.5, "{\U0001d7ce:.2f}"}, nil, "1.50"},
		{"clamp field mixed digits", "clamp", []Value{1.5, "{0\u0660}"}, nil, "1.5"},
		{"clamp field number overflow", "clamp", []Value{1.5, "{99999999999999999999}"}, nil, "!ValueError"},
		{"clamp field number 2**63", "clamp", []Value{1.5, "{9223372036854775808}"}, nil, "!ValueError"},
		{"clamp field number 2**63-1", "clamp", []Value{1.5, "{9223372036854775807}"}, nil, "!IndexError"},
		{"clamp field superscript two", "clamp", []Value{1.5, "{\u00b2}"}, nil, "!KeyError"},
		// A '{' in a field name, or a '}' inside its brackets, is scanned as CPython's
		// MarkupIterator scans it; the port counted braces only (fuzz, seeds 3 and 4).
		{"clamp brace in field name", "clamp", []Value{0.0, "{a{}}"}, nil, "!ValueError"},
		{"clamp brace after attribute", "clamp", []Value{0.0, "{0.{}}"}, nil, "!ValueError"},
		{"clamp brace in brackets", "clamp", []Value{0.0, "{0[{}]}"}, nil, "!TypeError"},
		{"clamp close brace in brackets", "clamp", []Value{0.0, "{0[}]}"}, nil, "!TypeError"},
		{"clamp unclosed bracket", "clamp", []Value{0.0, "{[}"}, nil, "!ValueError"},
		{"clamp conversion is a brace", "clamp", []Value{0.0, "{0!{}}"}, nil, "!ValueError"},
		{"clamp spec keeps nesting", "clamp", []Value{1.5, "{:{}}"}, nil, "!IndexError"},
		// A width no machine can allocate: CPython raises MemoryError (measured at 2**48
		// and above); the port panicked inside strings.Repeat and the adapter died.
		// Printf widths above 2**63-1 and precisions above INT_MAX raise ValueError while
		// parsing; the port overflowed silently.
		{"clamp width 2**63-1", "clamp", []Value{1.5, "{:9223372036854775807}"}, nil, "!MemoryError"},
		{"clamp width 2**48", "clamp", []Value{1.5, "{:281474976710656}"}, nil, "!MemoryError"},
		{"clamp zero padding 2**48", "clamp", []Value{7, "{:0=281474976710656}"}, nil, "!MemoryError"},
		{"clamp string width 2**48", "clamp", []Value{1, "{!s:281474976710656}"}, nil, "!MemoryError"},
		{"clamp int width 2**48", "clamp", []Value{1, "{:281474976710656d}"}, nil, "!MemoryError"},
		{"intword printf width 2**63-1", "intword", []Value{1234567, "%9223372036854775807f"}, nil, "!MemoryError"},
		{"intword printf width 2**63", "intword", []Value{1234567, "%9223372036854775808f"}, nil, "!ValueError"},
		{"intword printf width 10**20", "intword", []Value{1234567, "%99999999999999999999f"}, nil, "!ValueError"},
		{"intword printf precision 2**31", "intword", []Value{1234567, "%.2147483648f"}, nil, "!ValueError"},
		{"intword printf precision 10**20", "intword", []Value{1234567, "%.99999999999999999999s"}, nil, "!ValueError"},
		{"intword printf string width 2**48", "intword", []Value{1234567, "%281474976710656s"}, nil, "!MemoryError"},
		{"naturalsize printf width 2**48", "naturalsize", []Value{3000, false, false, "%-281474976710656f"}, nil, "!MemoryError"},
		{"naturalsize inf format 5", "naturalsize", []Value{"inf", false, false, 5}, nil, "!TypeError"},
		// CPython stores 1, 2 or 4 bytes per character, as the widest character of the
		// result needs, including the text written ahead of the field; a request of 2**47
		// bytes or more fails at once (mutation testing, shadow/kill.jsonl). The port raised
		// MemoryError only from 2**48 characters and answered unsupported below.
		{"clamp width 2**47", "clamp", []Value{1, "{:>140737488355328}"}, nil, "!MemoryError"},
		{"clamp two-byte fill 2**46", "clamp", []Value{1, "{:Ā>70368744177664}"}, nil, "!MemoryError"},
		{"clamp four-byte fill 2**45", "clamp", []Value{1, "{:\U0001F600>35184372088832}"}, nil, "!MemoryError"},
		{"clamp four-byte char 2**45", "clamp", []Value{0x1F600, "{:>35184372088832c}"}, nil, "!MemoryError"},
		{"clamp two-byte text before 2**46", "clamp", []Value{1.5, "Ā{:>70368744177664}"}, nil, "!MemoryError"},
		{"intword printf two-byte text before 2**46", "intword", []Value{1234567, "Ā%-70368744177664f"}, nil, "!MemoryError"},
	}
	for _, c := range cases {
		done := make(chan struct{})
		var got Value
		var err error
		go func() {
			got, err = Call(c.fn, c.args, c.kwargs)
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatalf("%s: no answer within 10 s", c.name)
		}
		var pe *PyError
		if c.want[0] == '!' {
			if !errors.As(err, &pe) || pe.Type != c.want[1:] {
				t.Errorf("%s: want %s, got %v %v", c.name, c.want[1:], got, err)
			}
		} else if err != nil || got != c.want {
			t.Errorf("%s: want %q, got %v %v", c.name, c.want, got, err)
		}
	}
}

// The security probe's 10 MB input: natural_list of three million items. The port built
// the answer with += in a loop, quadratic in the length, and ran out of time (60 s,
// 3.7 GB); Python's ", ".join is linear.
func TestQANaturalListLarge(t *testing.T) {
	items := make([]Value, 3_000_000)
	for i := range items {
		items[i] = big.NewInt(1)
	}
	done := make(chan string, 1)
	go func() {
		got, err := Call("natural_list", []Value{items}, nil)
		if err != nil {
			t.Error(err)
		}
		s, _ := got.(string)
		done <- s
	}()
	select {
	case s := <-done:
		if len(s) != 9_000_001 || s[len(s)-7:] != "1 and 1" {
			t.Errorf("unexpected answer of length %d", len(s))
		}
	case <-time.After(10 * time.Second):
		t.Fatal("natural_list of 3,000,000 items took over 10 s")
	}
}

// float() of a str refuses more than 10**9 significant digits, or more than 10**9 digits
// after the point (dtoa.c's MAX_DIGITS), as naturalsize() meets when its format gives
// 2**30 decimals: the original raises ValueError (shadow/oracle.jsonl, digest:naturalsize).
func TestFloatStringDigitLimit(t *testing.T) {
	const n = 1000000000
	zeros := strings.Repeat("0", n)
	for _, s := range []string{"3." + zeros, "3" + zeros, "0." + zeros + "3", "-0." + zeros[1:] + "31",
		"1" + zeros[:n/2] + "." + zeros[:n/2]} {
		if _, ok := parseFloatString(s); ok {
			t.Errorf("float() of %d characters (%.12s...): want ValueError", len(s), s)
		}
	}
	for _, s := range []string{"0000" + zeros[:n-1] + "3", "0." + zeros[:n-1] + "3e5"} {
		if !dtoaDigitsOK(s) {
			t.Errorf("float() of %d characters (%.12s...): want a number", len(s), s)
		}
	}
}
