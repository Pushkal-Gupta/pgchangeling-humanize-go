# pgchangeling-humanize-go

[![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue.svg)](LICENSE)

A Go port of the number, file size and list functions of the Python package
[humanize](https://pypi.org/project/humanize/) 4.17.0 (tag `4.17.0`, commit `a950045`),
proved by replaying 43,739 calls recorded from the Python original. It uses the Go
standard library only, plus cgo for three C math functions. It is a worked example of
[PGchangeling](https://github.com/Pushkal-Gupta/pgchangeling), the replay tool used by
[pgremlin](https://pgremlin.com): record what the old code really did, replay it on the
new code, fix the biggest group of differences, repeat. The sibling examples are
[pgchangeling-timeparse-go](https://github.com/Pushkal-Gupta/pgchangeling-timeparse-go)
(Python to Go),
[pgchangeling-semver-ts](https://github.com/Pushkal-Gupta/pgchangeling-semver-ts) (Python
to TypeScript) and
[pgchangeling-inflection](https://github.com/Pushkal-Gupta/pgchangeling-inflection)
(Python to Rust).

**The module moved at v0.2.0.** Its path is now
`github.com/Pushkal-Gupta/pgchangeling-humanize-go`; v0.1.0 was published as
`github.com/Pushkal-Gupta/shapeshift-humanize-go`. Update the import path when you upgrade;
the port's answers did not change. [CHANGELOG.md](CHANGELOG.md) has the details.

## Use it

You need Go 1.22 or later and a C compiler (the port uses cgo for three C math
functions, see below). Add the module to your project:

```sh
go get github.com/Pushkal-Gupta/pgchangeling-humanize-go@v0.2.2
```

```go
import "github.com/Pushkal-Gupta/pgchangeling-humanize-go/humanize"

s, _ := humanize.Intcomma(humanize.Int(1234567), nil)                  // "1,234,567"
s, _ = humanize.Intword(humanize.Int(1_200_000_000), "%.1f")           // "1.2 billion"
s, _ = humanize.Naturalsize(humanize.Int(3000), true, false, "%.1f")   // "2.9 KiB"
s, _ = humanize.Ordinal("103")                                         // "103rd"
s, _ = humanize.NaturalList([]humanize.Value{"one", "two", "three"})   // "one, two and three"
```

These lines are checked by `go test` (`humanize/example_test.go`). Each function takes
the same arguments as its Python original and returns the text or the error the original
would raise; `humanize.Call(name, args, kwargs)` calls any ported function by its Python
name; `clamp` has no typed Go function and is reached only that way. The port's page,
with its match rate and how to replay the tapes, is
<https://changeling.pgremlin.com/ports/humanize-go>.

## Quick start

To work on the port, you need Go 1.22 or later and a C compiler (for cgo).

```sh
git clone https://github.com/Pushkal-Gupta/pgchangeling-humanize-go
cd pgchangeling-humanize-go
./verify.sh
```

`./verify.sh` runs `gofmt` and `go vet`, builds the adapter, and runs `go test ./...`,
which runs the unit tests, replays every tape in `shadow/` and checks each tape's SHA-256
and call count against `shadow/verification.json`, with no other tool needed.

## What was ported

From `humanize.number`: `ordinal`, `intcomma`, `intword`, `apnumber`, `fractional`,
`scientific`, `clamp` and `metric`. From `humanize.filesize`: `naturalsize`. From
`humanize.lists`: `natural_list`. All in the default English locale.

Not ported: the `humanize.time` functions `naturaldelta`, `naturaltime`, `precisedelta`,
`naturalday` and `naturaldate`, and the locale functions `activate`, `deactivate`,
`decimal_separator` and `thousands_separator`. The adapter answers `unsupported` for each of
them. API coverage: 10 of 19 public callables of the original ported, 10 called by name on
a tape; not ported: activate, deactivate, decimal_separator, naturaldate, naturalday,
naturaldelta, naturaltime, precisedelta, thousands_separator.

These functions accept anything Python's `int()`, `float()` or `str()` accepts, answer
`str(value)` for the rest, and hand user-supplied format strings to Python's formatting
languages. So most of the port is Python itself, as these functions use it:

- `float()` and `int()` of strings: surrounding whitespace, signs, `_` between digits,
  non-ASCII decimal digits, `inf` and `nan` in any case, the 4,300-digit limit.
- integers of any size (`math/big`), with int and float compared exactly and int / int
  rounded correctly, as Python does.
- `repr()` of floats (shortest round trip, exponent from 1e16 and below 1e-4) and of
  strings (quotes and escapes).
- `format(value, spec)`: fill, alignment, sign, `z`, `#`, zero padding, width, `,` and
  `_` grouping (including inside zero padding), precision and every type that applies to
  int, float and str.
- `str.format` templates for `clamp()`, including `!r`, `!s`, `!a`, nested fields and
  the attributes numbers have (`{0.real}`).
- printf-style `%` formatting for the `format` arguments of `intword()` and
  `naturalsize()`: flags, width, precision, every conversion, and the exceptions Python
  raises for the rest.
- `Fraction.limit_denominator` and `round()` as Python 3.12 has them.

Why cgo: `metric()` takes `floor(log10(x))` and `naturalsize()` takes `int(log(x, base))`,
and Python gets these from the C library. Go's `math.Log10` is computed differently, and
near a power of ten a last-bit difference changes the answer, so the port calls the same
C functions. The results match Python on the same platform; on another C library they
may not.

## Proof

A tape is a file of calls recorded from the original Python library while it ran: each
line holds one call with its arguments and either its result or the name of the exception
it raised. Replaying a tape sends every call to the port, through a small adapter program,
and compares the answers. The tapes are the specification: when the port and the original
disagree, the original's recorded answer is the right one. Everything below is recorded in
[`shadow/verification.json`](shadow/verification.json), and one command checks it:

```sh
./verify.sh
```

`./verify.sh --pgchangeling` also replays every tape with PGchangeling
(`pip install pgchangeling`), which groups any calls that differ, and checks the manifest
with it.

### Known divergences

None on the tapes. The port and the original differ only where no tape can look; see
[What the tapes do not cover](#what-the-tapes-do-not-cover).

### Tapes

All seven tapes were recorded from humanize 4.17.0 on Python 3.12.3. Replayed with
`go test`, and again with `pgchangeling replay`:

| Tape | Calls | Where the calls came from | Match |
|---|---|---|---|
| `shadow/suite.jsonl` | 475 | humanize's own tests for these functions and the examples in their docstrings | 475 of 475 |
| `shadow/random.jsonl` | 4,000 | `fuzz/gen_tape.py`, seed 20261202: 400 calls per function, with huge ints, floats across the whole exponent range, numeric strings with signs, spaces, separators and non-ASCII digits, malformed strings, None, booleans, lists, dicts and random format strings | 4,000 of 4,000 |
| `shadow/edge.jsonl` | 18,858 | `fuzz/edge_tape.py`: 3,000 format specifications on `clamp()` crossed with awkward values, 54 printf formats on `intword()` and `naturalsize()`, `metric()` and `fractional()` at rounding boundaries, text that `repr()` must escape, and characters Unicode added after 15.0; then 353 calls added after the mutation check (below) | 18,858 of 18,858 |
| `shadow/holdout.jsonl` | 19,982 | the random generator, seed 7, 2,000 calls per function, recorded after the port matched the other tapes and never used to change anything | 19,982 of 19,982 |
| `shadow/kill.jsonl` | 183 | `fuzz/kill_tape.py`: calls that kill mutants the other tapes miss, found by replaying candidates on each surviving mutant (see Mutation testing) | 183 of 183 |
| `shadow/oracle.jsonl` | 219 | `fuzz/oracle_tape.py`: values JSON cannot carry, through the oracles in `qa/oracle/` (below): NaN and infinite floats as arguments, and ints of 4,300 to 5,000 digits | 219 of 219 |
| `shadow/slow/digest.jsonl` | 22 | `fuzz/oracle_tape.py --digest`: answers of 2\*\*29 characters to just over 10\*\*9 and 2\*\*30, recorded as their length and SHA-256 through `qa/oracle/digest.py`, at the port's limits of 2\*\*30 characters and at float()'s limit of 10\*\*9 digits; about three minutes to replay, so `go test -short` leaves it out | 22 of 22 |

In the original, 7,594 of the edge calls, 355 of the random calls and 1,765 of the holdout
calls end in an exception, mostly from bad format strings. The first 18,505 lines of the
edge tape are the edge tape of v0.1.0, byte for byte.

### Comparison rules

- Every ported function returns text, or None. `go test` and `pgchangeling replay` both
  compare the text exactly.
- An exception matches when the port raises the same Python exception type; the message
  is not compared.
- A call the port does not support answers `unsupported`, which never matches.

### Oracles for values a tape cannot carry

JSON has no NaN or infinity, the recorder cannot write an int of more than 4,300 digits
(Python's default limit on int-to-text conversion), and an answer of a gigabyte does not
belong on a tape line. Three release-testing oracles in `qa/oracle/` carry such values;
each changes only how a value crosses the tape, never what the original computes, and the
adapter and `go test` answer the same names in package `oracle` (`oracle/oracle.go`), then
call the port's own function. Like the adapter, that package is test plumbing and is not
mutated. They are used by `shadow/oracle.jsonl` and `shadow/slow/digest.jsonl` only.

- [`special_float.py`](qa/oracle/special_float.py), `special_float:<fn>(convert, *args,
  **kwargs)`: each argument named in `convert` (a position in `args`, from 0, or a
  keyword) is the text `"nan"`, `"inf"` or `"-inf"`, turned into `float(text)` before
  humanize's `<fn>` is called. The port reads the text with `strconv.ParseFloat`.
- [`big_int.py`](qa/oracle/big_int.py), `big_int:<fn>(convert, *args, **kwargs)`: each
  argument named in `convert` is an int in decimal text, turned into `int(text)` with the
  limit lifted for that conversion only; humanize's `<fn>` then runs under the default
  limit, on which its own answer depends. The port reads the text with `math/big`.
- [`digest.py`](qa/oracle/digest.py), `digest:<fn>(*args, **kwargs)`: calls humanize's
  `<fn>` unchanged and records a str answer as `"<length> <sha256>"`, its length in
  characters and the SHA-256 of its UTF-8 bytes in hex; None and exceptions pass through.
  The port computes the same over its own answer.

Recording needs the oracles on the path: `PYTHONPATH=qa/oracle:qa/work/orig python
fuzz/oracle_tape.py shadow/oracle.jsonl`, and with `--digest shadow/slow/digest.jsonl` for
the digest calls. Those build answers of about 1 GiB: the original takes one to two
seconds for each, the port one to about fifteen.

### Coverage of the original

Each tape was recorded again with `--coverage` (branch coverage with coverage.py 7.18.0,
measured only inside recorded calls and during the import) into a scratch directory, and
each re-recorded tape was byte for byte the committed one. `fuzz/coverage_scope.py` keeps
the three modules the port reproduces, `humanize/number.py`, `filesize.py` and `lists.py`,
and leaves out the time functions, the locale machinery and the version file.

| Tape | Lines | Branches |
|---|---|---|
| suite | 206 of 210 | 79 of 82 |
| random | 200 of 210 | 73 of 82 |
| edge | 196 of 210 | 70 of 82 |
| holdout | 201 of 210 | 74 of 82 |
| all four | 208 of 210 | 80 of 82 |

Branches run: 80 of 82 in the measured modules of the original, 80 of 82 in ported code.
Nothing in the measured modules is declared not ported, so the two figures are the same.
The manifest lists each of the 2 branches of ported code that no tape takes
(`coverage.ported.missed`) with a verdict and its reason: all unreachable through the
adapter.

The two lines none of the four tapes runs are in `number.py` (`shadow/oracle.jsonl`, which
runs the first of them, was not measured): the last `return ""` of
`_format_not_finite`, which its callers only reach with NaN or an infinity, and the
translation of `intcomma()`'s separators for a locale other than English. The reports are
`shadow/*.coverage.json`.

### Mutation testing

`pgchangeling mutate` changed the port's source one place at a time (`humanize/*.go`
except the tests and the generated `unicode_tables.go`: 1,460 mutants), rebuilt the
adapter and replayed every tape. A mutant is killed when a call that matched now differs.

| | Killed | Survived | Timed out | Unviable | Score |
|---|---|---|---|---|---|
| Before (edge tape of 18,505 calls) | 1,033 | 356 | 9 | 62 | 74.4% |
| After (edge tape of 18,858 calls) | 1,057 | 332 | 9 | 62 | 76.1% |

With the kill tape and the MemoryError fix (1,548 mutants, `--artifact adapter`, `-j 4`,
1 h 9 min): 1,189 killed, 275 survived, 8 timed out, 69 unviable, 7 equivalent by
identical build output; reviewed score 96.4%, with 45 survivors that need a value no JSON
tape can carry.

With the oracle tapes and the float() fix (1,585 mutants, the same options, `--timeout 30`,
52 min): 1,212 killed, 290 survived, 7 timed out, 69 unviable, 7 equivalent by identical
build output; the tool's score is 80.7%. Every survivor was then reviewed and carries its
reason in `shadow/verification.json`:

| Survivors | Count | Reason |
|---|---|---|
| Equivalent | 233 | no call of the original can tell them apart |
| Killed by `go test` | 6 | first judged equivalent; the blind review below refuted that: 2 fail unit tests (`call.go` lines 112 and 157, reachable only from Go) and 4 turn `a \|\| b` into an always false `a && b`, which the vet checks `go test` runs refuse to build (`printf.go` lines 190 and 269) |
| Detected by `shadow/slow/digest.jsonl` | 33 | each mutant built and replayed on that tape on its own, which the run leaves out (about three minutes a mutant): 9 at the port's 2\*\*30 limits on a result, a precision and a width, 24 in float()'s limit of 10\*\*9 digits |
| Open | 18 | 10 move a limit above which the unchanged port answers unsupported, so no tape it passes can show them; 6 differ only where the original would fill terabytes before MemoryError; 2 need an int argument of over 300 million digits |

All 7 timeouts hang on, or first fail, a tape call the original answers in microseconds.
Reviewed score: (1,212 + 7 + 33) / (1,585 - 69 - 7 - 233) = 98.1%; without the slow tape,
95.5%. The 18 open survivors and the 6 that only `go test` kills keep it below 100%.

A blind review (`pgchangeling review`, 10 December, all 290 survivors) built each mutant,
probed it with generated calls and other JSON spellings and ran `go test -short`, before
reading the reasons: 266 came out equivalent and 24 killed by `go test` (the 6 above and
18 of the 33 the slow tape detects). No probe or spelling told any survivor apart. Every
reason in `shadow/verification.json` agrees with it.

With `-j 12` on an Apple M5 Max that other jobs were also using, the runs took 26 min
47 s and 20 min 57 s; an earlier run on a quieter machine took 12 min 23 s, with the same
counts as the first row.

A sample of 40 of the 356 survivors of the first run (`random.Random(1)`) was classified
by hand:

- **Missed (9).** Calls the tapes lacked: a two-digit printf precision that does not end
  in 0 (`%.12f`), a number string with exactly 4,300 digits (reachable only with leading
  zeros; two mutants, one of them first read as equivalent), None as `naturalsize()`'s
  `binary` or `gnu` flag, a list holding a string with `\x7f` or a space (so `repr()`
  escapes it), and `str.format` fields with an index in brackets (`{0[a]}`, `{0[a]:>5}`)
  or with a conversion and nothing after it (`{!r}`).
- **Equivalent (30).** The change cannot alter any answer. Examples: Go's int64 to
  float64 conversion rounds like Python's, so the bounds of a fast path do not matter;
  `naturalsize()`'s suffix index is always in range; a check whose two branches raise
  the same exception type with different messages.
- **Need a call the recorder cannot write (1).** It changes only how an int of more than
  4,300 digits is formatted, and no such int fits on a tape.

For the missed ones, 353 calls were recorded from the original and added at the end of the
edge tape (`mutant_cases()` in `fuzz/edge_tape.py`); the port matched all of them without
a change. They kill all 9 sampled misses and 24 survivors in all. The other survivors
are not reviewed one by one; in the sample, 30 of 40 were equivalent.
`shadow/verification.json` lists every survivor, with the reason for those in the sample.

### Faults put in on purpose

Five one-line faults were put into the port and every tape replayed, then the faults were
taken out. Calls that differ, of each tape's total (the edge tape then had 18,470 calls):

| Fault | Suite (475) | Random (4,000) | Edge (18,470) | Holdout (19,982) |
|---|---|---|---|---|
| `repr()` switches to an exponent at 1e15 instead of 1e16 | 0 | 2 | 16 | 15 |
| `,` groups digits in fours instead of threes | 34 | 146 | 481 | 700 |
| `Fraction.limit_denominator` breaks a tie toward the other bound | 0 | 0 | 0 | 0 |
| `naturalsize` steps up a suffix only above `base`, not at it | 12 | 0 | 8 | 2 |
| a signed `"-nan"` string is refused | 6 | 16 | 0 | 64 |

The tie fault changes nothing on any tape, and a search found no float input where it
would. [LOG.md](LOG.md) has each iteration of the replay loop and the fault check.

### What the tapes do not cover

- The `humanize.time` functions, which were not ported. Most of their arguments are
  `datetime`, `date` and `timedelta` objects, which the recorder cannot write as JSON, but
  not all: `naturaldelta`, `naturaltime` and `precisedelta` also take a number of seconds
  (`naturaldelta(3600)` is `'an hour'` in humanize 4.17.0 on Python 3.12.3), and
  `naturalday` and `naturaldate` give `str(value)` for a value that is not a date.
- Other locales. The port has the default English locale only, and `ordinal()`'s
  `gender` has no effect there.
- A function as `clamp()`'s `format`: JSON cannot carry one, and the port takes format
  strings only. A number as the `format` of `intword()` or `naturalsize()` follows
  Python's float modulo (release testing found the port answering unsupported there,
  and it now matches).
- A precision between 2\*\*30 and 2\*\*31 - 1 digits for `metric()`: Python builds a
  string of gigabytes, and the port answers unsupported rather than build it. Above
  that, both raise `ValueError`.
- NaN and infinity as float arguments, and ints of more than 4,300 digits, which JSON
  cannot carry, are on `shadow/oracle.jsonl` only, through the oracles above, for
  `clamp()`, `intcomma()` and the other number functions. The strings `"nan"` and
  `"inf"` are on the other tapes.
- Other platforms: the tapes were recorded and replayed on one arm64 machine under macOS;
  the C `log`, `log10` and `pow` of another C library may round differently.
- Unicode versions: the character tables are those of Python 3.12 (Unicode 15.0).
  Regenerate them with `python fuzz/gen_unicode.py > humanize/unicode_tables.go` under a
  newer Python to follow it.
- Strings containing U+0085, U+2028 or U+2029: the tape loader splits lines on them, so
  the generators drop such calls (9 from the edge tape, 18 from the holdout tape).
- A clean replay is evidence, not a guarantee. In release testing 297 of 1,545 mutants
  still pass every tape; each was read and classified in `qa/spec.toml` as equivalent
  or unreachable from a tape, with the reason.

### Recording a tape

The suite tape was recorded with the PGchangeling recorder while humanize's tests ran,
from a checkout of humanize at tag 4.17.0:

```
python -m pgchangeling --tape suite.jsonl --target humanize:intcomma \
    --target humanize.number:intcomma ... [--coverage] -- -q tests/test_number.py \
    tests/test_filesize.py tests/test_lists.py --doctest-modules src/humanize/number.py \
    src/humanize/filesize.py src/humanize/lists.py
```

with a `humanize:NAME` and a `humanize.MODULE:NAME` target for each ported function. The
others come from `python fuzz/gen_tape.py OUT N SEED [--coverage]` and
`python fuzz/edge_tape.py OUT [--coverage]` with humanize 4.17.0 installed. The generators
import the recorder from `pgchangeling`, or from `pgoblin.changeling`, the same recorder
as PGoblin ships it. With `--coverage` they also write `OUT.coverage.json`;
`python fuzz/coverage_scope.py shadow/*.coverage.json` keeps the ported modules.

To measure everything again and rewrite the manifest (fields a person wrote are kept):

```sh
go build -o adapter ./cmd/adapter
pgchangeling mutate --src 'humanize/*.go' --exclude 'humanize/*_test.go' \
    --exclude humanize/unicode_tables.go --build "go build -o adapter ./cmd/adapter" \
    -j 12 --timeout 30 --out mutation.json -- ./adapter
pgchangeling manifest write --port humanize-go --coverage --mutation mutation.json \
    -- ./adapter
```

The adapter reads one JSON request per line, `{"fn", "args", "kwargs"}`, and answers one
line: `{"result": ...}`, `{"error": "<Python exception type>"}`, or
`{"unsupported": true}`.

## Speed

100,000 calls each on the same 1,000 integers (`bench/inputs.json`, cycled), best of five
runs, run three times on one arm64 machine under macOS:

| Function | Python 3.12.3, humanize 4.17.0 | Go 1.27.1, this port |
|---|---|---|
| `intcomma` | 52.4 to 54.8 ms | 21.3 to 21.4 ms |
| `intword` | 74.9 to 83.5 ms | 58.1 to 63.9 ms |
| `naturalsize` | 72.8 to 76.2 ms | 44.3 to 46.1 ms |

The port was written to match, not for speed: it keeps every integer in `math/big` and
parses each format string on every call. To reproduce, run `python bench/bench.py` with
humanize 4.17.0 installed and `go run ./bench`, both from the repository root.

## Project layout

```
humanize/number.go         the humanize.number functions
humanize/filesize.go       naturalsize and natural_list
humanize/py.go             float(), int(), str(), repr(), comparisons and division
humanize/format.go         format(value, spec) and float to text
humanize/strformat.go      str.format templates
humanize/printf.go         printf-style % formatting
humanize/libm.go           C log, log10 and pow through cgo
humanize/unicode_tables.go digits, whitespace and printable characters, Unicode 15.0
humanize/call.go           Call(fn, args, kwargs) and the typed Go functions
humanize/tape_test.go      replays every tape in shadow/
humanize/verification_test.go checks the tapes against shadow/verification.json
humanize/example_test.go   the examples in "Use it"
cmd/adapter/               the JSON-lines program the replay talks to
shadow/                    the tapes, their coverage reports, verification.json
fuzz/                      the random and edge generators, the coverage filter
bench/                     the speed comparison
verify.sh                  build, replay every tape, check hashes
LOG.md                     each iteration of the replay loop
CHANGELOG.md               what changed in each version
```

## Contributing

Fixes, new recorded cases and clearer documentation are all welcome.
[CONTRIBUTING.md](CONTRIBUTING.md) has the setup, the checks and the counts a change must
keep. In short: pick an issue (the
[good first issues](https://github.com/Pushkal-Gupta/pgchangeling-humanize-go/issues?q=is%3Aopen+label%3A%22good+first+issue%22)
are the place to start), comment on it to say you are taking it, write a test that fails
on `main`, fix the port, run `./verify.sh`, and open a pull request that says
`Closes #N`. Never edit a tape to make it match. Everyone taking part follows the
[code of conduct](CODE_OF_CONDUCT.md).

**AI policy:** AI-assisted contributions are welcome with disclosure in the pull request;
see [AGENTS.md](AGENTS.md).

## Using pgremlin with this repository

pgremlin, the PGoblin bot, reads an issue, writes a test that fails, fixes the code, and
stops with a bundle for you to review. Once you approve it, your own bot opens the pull
request as a draft in your fork, never here. Fork this repository, clone your fork under
`~/Desktop` with an `upstream` remote pointing here, then:

```sh
curl -fsSL https://pgremlin.com/install.sh | sh
goblin init
goblin app-create
goblin learn Pushkal-Gupta/pgchangeling-humanize-go
goblin fix Pushkal-Gupta/pgchangeling-humanize-go#N
```

`goblin init` writes `goblin.toml` and finds your clone (pass `--scan <folder>` if it is
not under `~/Desktop`). `goblin app-create` makes your own bot, which can write only to
your forks. `goblin learn` drafts the policy pack that tells PGoblin how to build and test
this repository; read the draft before the first run. pgremlin leaves claimed issues
alone, so claim the issue in a comment first. If you then want the change merged here,
open the pull request yourself and disclose the AI use.

## Security

Please report a vulnerability privately, as [SECURITY.md](SECURITY.md) describes, not in a
public issue.

## Licence

MIT. humanize is distributed under the MIT licence; its notice is kept in
[LICENSE](LICENSE), and this port is distributed under the same terms.

## About pgremlin

pgremlin is the bot of PGoblin, made by Pushkal Gupta. Its PGchangeling records what old
code does and replays it on a port, as this repository shows. Install it and read more at
[pgremlin.com](https://pgremlin.com).
