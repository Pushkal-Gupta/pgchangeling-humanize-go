// Command bench times 100,000 calls each of the port's Intcomma, Intword and
// Naturalsize on the integers in bench/inputs.json, cycled. Best of five runs.
//
//	go run ./bench
package main

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"runtime"
	"time"

	"github.com/Pushkal-Gupta/pgchangeling-humanize-go/humanize"
)

const n = 100_000

func main() {
	raw, err := os.ReadFile("bench/inputs.json")
	if err != nil {
		panic(err)
	}
	var nums []json.Number
	if err := json.Unmarshal(raw, &nums); err != nil {
		panic(err)
	}
	inputs := make([]humanize.Value, len(nums))
	for i, s := range nums {
		inputs[i], _ = new(big.Int).SetString(string(s), 10)
	}
	fns := []struct {
		name string
		f    func(v humanize.Value) (string, error)
	}{
		{"intcomma", func(v humanize.Value) (string, error) { return humanize.Intcomma(v, nil) }},
		{"intword", func(v humanize.Value) (string, error) { return humanize.Intword(v, "%.1f") }},
		{"naturalsize", func(v humanize.Value) (string, error) {
			return humanize.Naturalsize(v, false, false, "%.1f")
		}},
	}
	fmt.Printf("Go %s\n", runtime.Version())
	for _, fn := range fns {
		best := time.Duration(1 << 62)
		for r := 0; r < 5; r++ {
			t := time.Now()
			for i := 0; i < n; i++ {
				if _, err := fn.f(inputs[i%len(inputs)]); err != nil {
					panic(err)
				}
			}
			if d := time.Since(t); d < best {
				best = d
			}
		}
		fmt.Printf("%-12s %8.1f ms for %d calls\n", fn.name, float64(best.Microseconds())/1000, n)
	}
}
