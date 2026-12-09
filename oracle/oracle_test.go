package oracle

import (
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/Pushkal-Gupta/pgchangeling-humanize-go/humanize"
)

func TestOracleNames(t *testing.T) {
	kw := func(k string, v humanize.Value) *humanize.Dict {
		return &humanize.Dict{Keys: []string{k}, Vals: []humanize.Value{v}}
	}
	cases := []struct {
		fn     string
		args   []humanize.Value
		kwargs *humanize.Dict
		want   humanize.Value
	}{
		{"special_float:intcomma", []humanize.Value{[]humanize.Value{big.NewInt(0)}, "-inf"}, nil, "-Inf"},
		{"special_float:clamp", []humanize.Value{[]humanize.Value{"floor"}, big.NewInt(1)}, kw("floor", "inf"), "<inf"},
		{"big_int:intcomma", []humanize.Value{[]humanize.Value{big.NewInt(0)}, "1234567"}, nil, "1,234,567"},
		// sha256("1") in hex
		{"digest:clamp", []humanize.Value{big.NewInt(1)}, nil,
			"1 6b86b273ff34fce19d6b804eff5a3f5747ada4eaa22f1d49c01e52ddb7875b4b"},
		{"humanize:intcomma", []humanize.Value{big.NewInt(1000)}, nil, "1,000"},
	}
	for _, c := range cases {
		got, err := Call(c.fn, c.args, c.kwargs)
		if err != nil || got != c.want {
			t.Errorf("%s: got %v, %v; want %v", c.fn, got, err, c.want)
		}
	}
	if got, err := Call("digest:clamp", []humanize.Value{nil}, nil); err != nil || got != nil {
		t.Errorf("digest of None: got %v, %v", got, err)
	}
	var u *humanize.Unsupported
	for _, args := range [][]humanize.Value{nil, {"x"}, {[]humanize.Value{big.NewInt(1)}, "nan"},
		{[]humanize.Value{big.NewInt(0)}, 1.5}, {[]humanize.Value{big.NewInt(0)}, "lots"}} {
		if _, err := Call("special_float:intcomma", args, nil); !errors.As(err, &u) {
			t.Errorf("special_float:intcomma %v: got %v, want unsupported", args, err)
		}
	}
	big5000 := strings.Repeat("9", 5000)
	if _, err := Call("big_int:clamp", []humanize.Value{[]humanize.Value{big.NewInt(0)}, big5000},
		kw("format", "{:d}")); err == nil || errors.As(err, &u) {
		t.Errorf("an int of 5,000 digits as {:d}: got %v, want ValueError", err)
	}
}
