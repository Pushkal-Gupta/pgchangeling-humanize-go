package humanize_test

// Replays the recorded tapes in shadow/ and shadow/qa/ with go test, without PGchangeling:
// every call must give the recorded result, or raise the recorded exception type. The
// oracles' names (qa/oracle/, shadow/oracle.jsonl) are answered by package oracle.

import (
	"bufio"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	. "github.com/Pushkal-Gupta/pgchangeling-humanize-go/humanize"
	"github.com/Pushkal-Gupta/pgchangeling-humanize-go/oracle"
)

func TestTapes(t *testing.T) {
	tapes, _ := filepath.Glob("../shadow/*.jsonl")
	tapes = withoutLedger(tapes)
	qa, _ := filepath.Glob("../shadow/qa/*.jsonl") // the release-testing tapes (qa/spec.toml)
	tapes = append(tapes, qa...)
	if !testing.Short() { // answers of about 1 GiB, about three minutes (fuzz/oracle_tape.py)
		slow, _ := filepath.Glob("../shadow/slow/*.jsonl")
		tapes = append(tapes, slow...)
	}
	if len(tapes) == 0 {
		t.Skip("no tapes in ../shadow")
	}
	for _, path := range tapes {
		t.Run(filepath.Base(path), func(t *testing.T) {
			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			sc := bufio.NewScanner(f)
			sc.Buffer(make([]byte, 1<<20), 1<<24)
			total, bad := 0, 0
			for sc.Scan() {
				line := sc.Bytes()
				if len(bytes.TrimSpace(line)) == 0 {
					continue
				}
				total++
				v, err := ParseJSON(bytes.NewReader(line))
				if err != nil {
					t.Fatalf("line %d: %v", total, err)
				}
				call := v.(*Dict)
				get := func(k string) Value {
					for i, key := range call.Keys {
						if key == k {
							return call.Vals[i]
						}
					}
					return nil
				}
				args, _ := get("args").([]Value)
				kwargs, _ := get("kwargs").(*Dict)
				got, gotErr := oracle.Call(get("fn").(string), args, kwargs)
				want, wantErr := get("result"), get("error")
				var pe *PyError
				switch {
				case wantErr != nil:
					if !errors.As(gotErr, &pe) || pe.Type != wantErr.(string) {
						bad++
						if bad <= 10 {
							t.Errorf("line %d: want %v, got %v %v", total, wantErr, got, gotErr)
						}
					}
				case gotErr != nil || got != want:
					bad++
					if bad <= 10 {
						t.Errorf("line %d: want %q, got %q %v", total, want, got, gotErr)
					}
				}
			}
			if err := sc.Err(); err != nil {
				t.Fatal(err)
			}
			t.Logf("%d of %d calls match", total-bad, total)
		})
	}
}

func TestTypedAPI(t *testing.T) {
	cases := []struct {
		got  func() (string, error)
		want string
	}{
		{func() (string, error) { return Intcomma(Int(1234567), nil) }, "1,234,567"},
		{func() (string, error) { return Intword(Int(1_200_000_000), "%.1f") }, "1.2 billion"},
		{func() (string, error) { return Naturalsize(Int(3000), true, false, "%.1f") }, "2.9 KiB"},
		{func() (string, error) { return Metric(220e-6, "F", 3) }, "220 μF"},
		{func() (string, error) { return Ordinal("103") }, "103rd"},
		{func() (string, error) { return Fractional(1.3) }, "1 3/10"},
		{func() (string, error) { return Scientific(-1000, 2) }, "-1.00 x 10³"},
		{func() (string, error) { return NaturalList([]Value{"one", "two", "three"}) }, "one, two and three"},
	}
	for i, c := range cases {
		got, err := c.got()
		if err != nil || got != c.want {
			t.Errorf("case %d: got %q, %v; want %q", i, got, err, c.want)
		}
	}
	if _, err := Naturalsize(nil, false, false, "%.1f"); err == nil {
		t.Error("naturalsize(None) should raise TypeError")
	}
}
