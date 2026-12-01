# Port log

Python to Go: humanize 4.17.0 (tag `4.17.0`, commit `a950045`), the number, file size
and list functions. Recorded on Python 3.12.3; port built with Go 1.27.1.

Tapes: suite (475 calls from the project's tests and doctests), random (4,000 calls,
seed 20261202), edge (hand-picked hard cases, 18,505 calls in its final form), holdout
(19,982 calls, seed 7, recorded after the port matched the first three and never used to
fix anything). The counts below are exact; the replay's headline rounds to one decimal
place, so it can print 100.0% while a few calls differ, and every count here was taken
from the full report (`--out`) or from `go test`.

| Iteration | Suite | Random | Edge | Group fixed |
|---|---|---|---|---|
| 1 | 475 of 475 | 3,985 of 4,000 | not yet recorded | Two groups on the random tape. 9 calls used a field like `{0.real}` in clamp's format string, which the first port did not implement (answered unsupported). 6 calls passed the string `"-NaN"`: Go's `strconv.ParseFloat` refuses a signed NaN, so the port fell back to `str(value)` and answered `-NaN` where Python answers `NaN`. Fixed both: attribute access for the attributes numbers have, and signed NaN parsed by hand. |
| 2 | 475 of 475 | 4,000 of 4,000 | 18,426 of 18,426 | None. The first edge recording held 1,509,693 calls (every combination of format specifications) and could not be loaded (see below); it was cut to a fixed sample of 3,000 specifications. |
| 3 | 475 of 475 | 4,000 of 4,000 | 18,470 of 18,470 | None. The mutation check (below) showed that no tape caught a change to where `repr()` switches to an exponent, so values either side of 1e16 and 1e-4 were added to the edge tape. |
| 4 | 475 of 475 | 4,000 of 4,000 | 18,489 of 18,505 | 16 calls with characters Unicode added after 15.0 (Garay and outlined digits, and new letters). Python 3.12 knows Unicode 15.0 and Go 1.27's `unicode` package 17.0, so the port read `"\U00010d41\U00010d42"` as the number 12 where Python refuses it, and printed new letters that Python's `repr()` escapes. Fixed by generating the three character tables the port needs (decimal digits, whitespace, printable) from Python's own `unicodedata` (`fuzz/gen_unicode.py`). |
| 5 | 475 of 475 | 4,000 of 4,000 | 18,505 of 18,505 | None. Holdout: 19,982 of 19,982, on its first replay (after iteration 3) and again after iteration 4. |

A unit test of the typed Go functions found one bug no tape could see: `Scientific(-1000, 2)`
passed a Go `int`, which the port did not convert to a Python int. The adapter only ever
passes JSON values, so the tapes never exercised it. Fixed in `Call`; the tapes were
replayed again with no change.

## Mutation check

Five one-line changes to the port, each replayed on all four tapes, to see that the tapes
can fail. Calls that differ, of the tape's total:

| Mutation | Suite (475) | Random (4,000) | Edge (18,470) | Holdout (19,982) |
|---|---|---|---|---|
| `repr()` switches to an exponent at 1e15 instead of 1e16 | 0 | 2 | 16 | 15 |
| `,` groups digits in fours instead of threes | 34 | 146 | 481 | 700 |
| `Fraction.limit_denominator` breaks a tie toward the other bound | 0 | 0 | 0 | 0 |
| `naturalsize` steps up a suffix only above `base`, not at it | 12 | 0 | 8 | 2 |
| a signed `"-nan"` string is refused | 6 | 16 | 0 | 64 |

The edge tape here is the 18,470-call version, before the Unicode cases were added.

The tie mutation survives every tape, and probably cannot be caught through
`fractional()`: it only matters when a value lies exactly halfway between the two best
fractions with denominators up to 1,000, and a search of every float k/2^n for n up to
15 found no such value. The `repr()` mutation is caught only by a handful of calls, so a
clean replay is evidence, not a guarantee.

## Problems found in the recorder

- A string containing U+0085, U+2028 or U+2029 is written into the tape as is, and the
  tape loader splits lines with Python's `str.splitlines()`, which also splits on those
  characters. One such call makes the whole tape fail to load. The generators here drop
  such calls before saving and print how many: 9 from the edge tape, 18 from the holdout
  tape, none from the random tape.
- The replay's headline rounds the match rate to one decimal place: with 2 of 4,000 calls
  differing it prints `100.0% of 4000 calls match`.
