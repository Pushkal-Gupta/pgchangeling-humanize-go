# shapeshift-humanize-go

[![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue.svg)](LICENSE)

A Go port of the number, file size and list functions of the Python package
[humanize](https://pypi.org/project/humanize/) 4.17.0 (tag `4.17.0`, commit `a950045`),
proved by replaying 42,962 calls recorded from the Python original. It uses the Go
standard library only, plus cgo for three C math functions. It is a worked example of the
Shapeshifter replay in PGoblin ([pgremlin.com](https://pgremlin.com)): record what the old
code really did, replay it on the new code, fix the biggest group of differences, repeat.
The sibling examples are
[shapeshift-semver-ts](https://github.com/Pushkal-Gupta/shapeshift-semver-ts) (Python to
TypeScript) and [shapeshift-inflection](https://github.com/Pushkal-Gupta/shapeshift-inflection)
(Python to Rust).

## Use it

You need Go 1.22 or later and a C compiler (the port uses cgo for three C math
functions, see below). Add the module to your project:

```sh
go get github.com/Pushkal-Gupta/shapeshift-humanize-go@v0.1.0
```

```go
import "github.com/Pushkal-Gupta/shapeshift-humanize-go/humanize"

s, _ := humanize.Intcomma(humanize.Int(1234567), nil)                  // "1,234,567"
s, _ = humanize.Intword(humanize.Int(1_200_000_000), "%.1f")           // "1.2 billion"
s, _ = humanize.Naturalsize(humanize.Int(3000), true, false, "%.1f")   // "2.9 KiB"
s, _ = humanize.Ordinal("103")                                         // "103rd"
s, _ = humanize.NaturalList([]humanize.Value{"one", "two", "three"})   // "one, two and three"
```

These lines are checked by `go test` (`humanize/example_test.go`). Each function takes
the same arguments as its Python original and returns the text or the error the original
would raise; `humanize.Call(name, args, kwargs)` calls any ported function by its Python
name. The port's page on the Shapeshift site, with its match rate and how to replay the
tapes, is <https://shapeshift.pgremlin.com/ports/humanize-go>.

## Quick start

To work on the port, you need Go 1.22 or later and a C compiler (for cgo).

```sh
git clone https://github.com/Pushkal-Gupta/shapeshift-humanize-go
cd shapeshift-humanize-go
go test ./...
```

`go test ./...` runs the unit tests and replays every tape in `shadow/`, with no other
tool needed. Add `-v` to see the count for each tape. `gofmt -l .` prints nothing and
`go vet ./...` passes on `main`.

## What was ported

From `humanize.number`: `ordinal`, `intcomma`, `intword`, `apnumber`, `fractional`,
`scientific`, `clamp` and `metric`. From `humanize.filesize`: `naturalsize`. From
`humanize.lists`: `natural_list`. All in the default English locale.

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

## How the port is proved

A tape is a file of calls recorded from the original Python library while it ran: each
line holds one call with its arguments and either its result or the name of the exception
it raised. Replaying a tape sends every call to the port, through a small adapter program,
and compares the answers. A call matches when the port gives the same result, or raises
the same exception type. The tapes are the specification: when the port and the original
disagree, the original's recorded answer is the right one.

All four tapes were recorded from humanize 4.17.0 on Python 3.12.3. Replayed today:

| Tape | Calls | Where the calls came from | Match |
|---|---|---|---|
| `shadow/suite.jsonl` | 475 | humanize's own tests for these functions and the examples in their docstrings | 475 of 475 |
| `shadow/random.jsonl` | 4,000 | `fuzz/gen_tape.py`, seed 20261202: 400 calls per function, with huge ints, floats across the whole exponent range, numeric strings with signs, spaces, separators and non-ASCII digits, malformed strings, None, booleans, lists, dicts and random format strings | 4,000 of 4,000 |
| `shadow/edge.jsonl` | 18,505 | `fuzz/edge_tape.py`: 3,000 format specifications on `clamp()` crossed with awkward values, 54 printf formats on `intword()` and `naturalsize()`, `metric()` and `fractional()` at rounding boundaries, text that `repr()` must escape, and characters Unicode added after 15.0 | 18,505 of 18,505 |
| `shadow/holdout.jsonl` | 19,982 | the random generator, seed 7, 2,000 calls per function, recorded after the port matched the other tapes and never used to change anything | 19,982 of 19,982 |

In the original, 7,486 of the edge calls, 355 of the random calls and 1,765 of the holdout
calls end in an exception, mostly from bad format strings; those count only when the port
raises the same exception type.

To rerun the replay, `go test ./...` is enough. PGoblin's replay gives the same counts and
also groups the calls that differ:

```sh
curl -fsSL https://pgremlin.com/install.sh | sh
go build -o adapter ./cmd/adapter
goblin shapeshift replay shadow/suite.jsonl -- ./adapter
goblin shapeshift replay shadow/random.jsonl -- ./adapter
goblin shapeshift replay shadow/edge.jsonl -- ./adapter
goblin shapeshift replay shadow/holdout.jsonl -- ./adapter
```

Add `--out report.json` for the full list of calls that differ. The adapter reads one JSON
request per line, `{"fn", "args", "kwargs"}`, and answers one line: `{"result": ...}`,
`{"error": "<Python exception type>"}`, or `{"unsupported": true}`.

A replay that always passes proves little, so five one-line faults were put into the port
and replayed. Four were caught, some by only a few calls; the fifth, breaking ties in
`Fraction.limit_denominator` the other way, changed nothing on any tape, and a search
found no float input where it would. A clean replay is evidence, not a guarantee.
[LOG.md](LOG.md) has each iteration of the replay loop and the fault check.

### What the tapes do not cover

- The `humanize.time` functions: their arguments are `datetime` and `timedelta` objects,
  which the recorder cannot write as JSON, so they were not ported.
- Other locales. The port has the default English locale only, and `ordinal()`'s
  `gender` has no effect there.
- A function as `clamp()`'s `format`, or a number as the `format` of `intword()` or
  `naturalsize()`; the port takes format strings only and answers unsupported.
- NaN and infinity as float arguments, which JSON cannot carry. The strings `"nan"` and
  `"inf"` are on the tapes.
- Other platforms: the tapes were recorded and replayed on one arm64 machine under macOS;
  the C `log`, `log10` and `pow` of another C library may round differently.
- Unicode versions: the character tables are those of Python 3.12 (Unicode 15.0).
  Regenerate them with `python fuzz/gen_unicode.py > humanize/unicode_tables.go` under a
  newer Python to follow it.
- Strings containing U+0085, U+2028 or U+2029: the tape loader splits lines on them, so
  the generators drop such calls (9 from the edge tape, 18 from the holdout tape).

### Recording a tape

The suite tape was recorded with PGoblin's recorder while humanize's tests ran, for
example:

```
python -m pgoblin.shapeshift --tape suite.jsonl --target humanize:intcomma \
    --target humanize.number:intcomma ... -- -q tests/test_number.py \
    tests/test_filesize.py tests/test_lists.py --doctest-modules src/humanize/number.py \
    src/humanize/filesize.py src/humanize/lists.py
```

and the others with `python fuzz/gen_tape.py OUT N SEED` and `python fuzz/edge_tape.py OUT`
with humanize 4.17.0 installed.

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
humanize/example_test.go   the examples in "Use it"
cmd/adapter/               the JSON-lines program the replay talks to
shadow/                    the recorded tapes
fuzz/                      the generators that recorded the random and edge tapes
bench/                     the speed comparison
LOG.md                     each iteration of the replay loop
```

## Contributing

Fixes, new recorded cases and clearer documentation are all welcome.
[CONTRIBUTING.md](CONTRIBUTING.md) has the setup, the checks and the counts a change must
keep. In short: pick an issue (the
[good first issues](https://github.com/Pushkal-Gupta/shapeshift-humanize-go/issues?q=is%3Aopen+label%3A%22good+first+issue%22)
are the place to start), comment on it to say you are taking it, write a test that fails
on `main`, fix the port, run `go test ./...`, and open a pull request that says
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
goblin learn Pushkal-Gupta/shapeshift-humanize-go
goblin fix Pushkal-Gupta/shapeshift-humanize-go#N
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

pgremlin is the bot of PGoblin, made by Pushkal Gupta. Its Shapeshifter records what old
code does and replays it on a port, as this repository shows. Install it and read more at
[pgremlin.com](https://pgremlin.com).
