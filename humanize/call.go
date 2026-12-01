package humanize

import (
	"math/big"
	"strings"
)

type param struct {
	name string
	def  Value
	req  bool
}

type function struct {
	params []param
	run    func(a []Value) Value
}

func req(name string) param          { return param{name: name, req: true} }
func opt(name string, d Value) param { return param{name: name, def: d} }

var functions = map[string]function{
	"ordinal": {[]param{req("value"), opt("gender", "male")},
		func(a []Value) Value { return ordinal(a[0], a[1]) }},
	"intcomma": {[]param{req("value"), opt("ndigits", nil)},
		func(a []Value) Value { return intcomma(a[0], a[1]) }},
	"intword": {[]param{req("value"), opt("format", "%.1f")},
		func(a []Value) Value { return intword(a[0], a[1]) }},
	"apnumber": {[]param{req("value")},
		func(a []Value) Value { return apnumber(a[0]) }},
	"fractional": {[]param{req("value")},
		func(a []Value) Value { return fractional(a[0]) }},
	"scientific": {[]param{req("value"), opt("precision", big.NewInt(2))},
		func(a []Value) Value { return scientific(a[0], a[1]) }},
	"clamp": {[]param{req("value"), opt("format", "{:}"), opt("floor", nil), opt("ceil", nil),
		opt("floor_token", "<"), opt("ceil_token", ">")},
		func(a []Value) Value { return clamp(a[0], a[1], a[2], a[3], a[4], a[5]) }},
	"metric": {[]param{req("value"), opt("unit", ""), opt("precision", big.NewInt(3))},
		func(a []Value) Value { return metric(a[0], a[1], a[2]) }},
	"naturalsize": {[]param{req("value"), opt("binary", false), opt("gnu", false), opt("format", "%.1f")},
		func(a []Value) Value { return naturalsize(a[0], a[1], a[2], a[3]) }},
	"natural_list": {[]param{req("items")},
		func(a []Value) Value { return naturalList(a[0]) }},
}

// bind is Python's argument binding for a plain def with positional-or-keyword
// parameters.
func bind(name string, ps []param, args []Value, kwargs *Dict) []Value {
	if len(args) > len(ps) {
		raise("TypeError", "%s() takes from 1 to %d positional arguments but %d were given", name, len(ps), len(args))
	}
	out := make([]Value, len(ps))
	set := make([]bool, len(ps))
	for i, a := range args {
		out[i], set[i] = a, true
	}
	if kwargs != nil {
		for i, k := range kwargs.Keys {
			found := false
			for j, p := range ps {
				if p.name == k {
					if set[j] {
						raise("TypeError", "%s() got multiple values for argument '%s'", name, k)
					}
					out[j], set[j], found = kwargs.Vals[i], true, true
					break
				}
			}
			if !found {
				raise("TypeError", "%s() got an unexpected keyword argument '%s'", name, k)
			}
		}
	}
	for j, p := range ps {
		if !set[j] {
			if p.req {
				raise("TypeError", "%s() missing 1 required positional argument: '%s'", name, p.name)
			}
			out[j] = p.def
		}
	}
	return out
}

// Call runs the function named fn (with or without a module prefix such as
// "humanize:" or "humanize.number:") on Python-style arguments. It returns the result,
// a *PyError for an exception the original raises, or an *Unsupported error.
func Call(fn string, args []Value, kwargs *Dict) (result Value, err error) {
	if i := strings.LastIndexByte(fn, ':'); i >= 0 {
		fn = fn[i+1:]
	}
	f, ok := functions[fn]
	if !ok {
		return nil, &Unsupported{What: "function " + fn}
	}
	defer func() {
		if r := recover(); r != nil {
			switch e := r.(type) {
			case *PyError:
				result, err = nil, e
			case *Unsupported:
				result, err = nil, e
			default:
				panic(r)
			}
		}
	}()
	norm := make([]Value, len(args))
	for i, a := range args {
		norm[i] = normalize(a)
	}
	if kwargs != nil {
		kw := &Dict{Keys: kwargs.Keys, Vals: make([]Value, len(kwargs.Vals))}
		for i, a := range kwargs.Vals {
			kw.Vals[i] = normalize(a)
		}
		kwargs = kw
	}
	return f.run(bind(fn, f.params, norm, kwargs)), nil
}

// normalize turns Go numbers and string slices into the Value types the port uses, so
// Go callers can pass 1000 or 1.5 directly.
func normalize(v Value) Value {
	switch x := v.(type) {
	case int:
		return big.NewInt(int64(x))
	case int64:
		return big.NewInt(x)
	case int32:
		return big.NewInt(int64(x))
	case uint64:
		return new(big.Int).SetUint64(x)
	case float32:
		return float64(x)
	case []string:
		out := make([]Value, len(x))
		for i, s := range x {
			out[i] = s
		}
		return out
	case []Value:
		out := make([]Value, len(x))
		for i, e := range x {
			out[i] = normalize(e)
		}
		return out
	}
	return v
}

func (u *Unsupported) Error() string { return "unsupported: " + u.What }

// The typed entry points, for Go callers.

func str1(v Value, err error) (string, error) {
	if err != nil {
		return "", err
	}
	s, _ := v.(string)
	return s, nil
}

// Ordinal is humanize.ordinal(value).
func Ordinal(value Value) (string, error) { return str1(Call("ordinal", []Value{value}, nil)) }

// Intcomma is humanize.intcomma(value, ndigits); pass nil for no rounding.
func Intcomma(value, ndigits Value) (string, error) {
	return str1(Call("intcomma", []Value{value, ndigits}, nil))
}

// Intword is humanize.intword(value, format).
func Intword(value Value, format string) (string, error) {
	return str1(Call("intword", []Value{value, format}, nil))
}

// Apnumber is humanize.apnumber(value).
func Apnumber(value Value) (string, error) { return str1(Call("apnumber", []Value{value}, nil)) }

// Fractional is humanize.fractional(value).
func Fractional(value Value) (string, error) {
	return str1(Call("fractional", []Value{value}, nil))
}

// Scientific is humanize.scientific(value, precision).
func Scientific(value Value, precision int64) (string, error) {
	return str1(Call("scientific", []Value{value, big.NewInt(precision)}, nil))
}

// Metric is humanize.metric(value, unit, precision).
func Metric(value Value, unit string, precision int64) (string, error) {
	return str1(Call("metric", []Value{value, unit, big.NewInt(precision)}, nil))
}

// Naturalsize is humanize.naturalsize(value, binary, gnu, format).
func Naturalsize(value Value, binary, gnu bool, format string) (string, error) {
	return str1(Call("naturalsize", []Value{value, binary, gnu, format}, nil))
}

// NaturalList is humanize.natural_list(items).
func NaturalList(items []Value) (string, error) {
	return str1(Call("natural_list", []Value{items}, nil))
}
