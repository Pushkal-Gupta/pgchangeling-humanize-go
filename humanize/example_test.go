package humanize_test

import (
	"fmt"

	"github.com/Pushkal-Gupta/pgchangeling-humanize-go/humanize"
)

// The examples in the README's "Use it" section, checked by `go test`.
func Example() {
	s, _ := humanize.Intcomma(humanize.Int(1234567), nil)
	fmt.Println(s)
	s, _ = humanize.Intword(humanize.Int(1_200_000_000), "%.1f")
	fmt.Println(s)
	s, _ = humanize.Naturalsize(humanize.Int(3000), true, false, "%.1f")
	fmt.Println(s)
	s, _ = humanize.Ordinal("103")
	fmt.Println(s)
	s, _ = humanize.NaturalList([]humanize.Value{"one", "two", "three"})
	fmt.Println(s)
	// Output:
	// 1,234,567
	// 1.2 billion
	// 2.9 KiB
	// 103rd
	// one, two and three
}
