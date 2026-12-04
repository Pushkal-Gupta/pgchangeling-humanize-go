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

## Proof kit and the move to a new module path (v0.2.0, 2026-12-03)

The module path became `github.com/Pushkal-Gupta/pgchangeling-humanize-go`; the port's
code did not change. Then:

1. **Coverage while recording.** Each tape was recorded again with `--coverage` into a
   scratch directory: the suite with `python -m pgchangeling ... --coverage` from a
   checkout of tag 4.17.0, the others with the generators' new `--coverage` option. All
   four re-recorded tapes were byte for byte the committed ones. Within `number.py`,
   `filesize.py` and `lists.py`, the four tapes together run 208 of 210 lines and 80 of
   82 branches.
2. **Mutants.** `pgchangeling mutate` over `humanize/*.go` (not the tests or the
   generated tables): 1,460 mutants, 1,033 killed, 356 survived, 9 timed out, 62
   unviable, a score of 74.4%, in 26 min 47 s with `-j 12` on a busy machine. These are
   the same counts as a run made earlier on the same tree.
3. **Survivors.** A sample of 40 was read: 30 equivalent, 9 calls missing from the tapes,
   1 needing an int too large for the recorder. One of the 9 was first read as
   equivalent; the new calls killed it, which showed the reading wrong.
4. **New edge calls.** 353 calls recorded from the original were added at the end of the
   edge tape (`mutant_cases()` in `fuzz/edge_tape.py`): two-digit printf precisions,
   strings at and around the 4,300-digit limit with leading zeros, strings `int()` refuses,
   `repr()` of lists holding control characters and spaces, infinities and NaN as
   strings, None as flags and units, `str.format` fields with indexes and conversions, and
   formats that are not strings. The port matched all of them without a change. Mutants
   again: 1,057 killed, 332 survived, a score of 76.1% (20 min 57 s).
5. **Hashes.** `shadow/verification.json` records each tape's SHA-256 and counts;
   `humanize/verification_test.go` fails `go test` when a tape no longer matches it, and
   `./verify.sh` runs every check.

## Release testing (v0.2.0, 2026-12-04)

`qa/run.sh` runs the 24 techniques of `pgchangeling qa` against humanize 4.17.0 on Python
3.12.3. The first full run failed only on mutation: 330 survivors had no classification.
A machine restart then stopped the work partway through.

1. **Survivors again, on the current tree.** The source had changed since the run that
   listed the 330, so the line numbers no longer matched. An early-stopping mutation run
   (every mutant, tapes smallest first, including `shadow/qa/hunt.jsonl` and
   `shadow/qa/killers.jsonl`) gave 1,545 mutants: 1,172 killed, 306 survived, 61
   unviable, 6 timed out. The port matched every call of both tapes (89,033 and 58).
2. **A binary per survivor.** Each of the 306 was built once, so a candidate call could be
   recorded on the original and replayed on all of them in seconds. Nine were killed this
   way: `\v` and `\f` around a number string, `repr()` of U+FFFF, `metric()` of large ints
   with 17 to 25 digits, a float precision that comes to one digit, and a format spec
   nested three deep (`{0:{0:{0}}}`). Their calls are in `shadow/qa/survivors.jsonl`
   (110 calls, `qa/survivor_tape.py`). The port matched all of them without a change.
3. **The other 297 were read one by one** and classified in `qa/spec.toml` (267 entries,
   by line and change): most are equivalent (bounds of exact fast paths, dead code after
   a raise, two branches raising the same exception type), the rest unreachable from a
   tape (printf's int and str branches, which only ever get a float; limits at 2\*\*30
   characters, whose results no tape can hold; inputs JSON cannot carry). Three in
   `limitDenominator` were also checked against `Fraction.limit_denominator` on 390,946
   floats, with no difference.
4. **Result.** `qa run --only regression,artifact,mutation -j 10`, then `qa check`: 1,545
   mutants, 1,177 killed, 297 survived (all classified), 61 unviable, 10 timed out, a
   score of 79.8%; regression and artifact 144,143 of 144,143 tape calls. The gate
   passes all 24 techniques. The white-box coverage techniques were not run again and
   still measure the tapes before `hunt.jsonl` (54,866 calls).
