# shapeshift-humanize-go

A Go port of the number, file size and list functions of
[humanize](https://github.com/python-humanize/humanize) 4.17.0 (tag `4.17.0`, commit
`a950045`), checked by replaying calls recorded from the Python original. It uses the Go
standard library only, plus cgo for three C math functions (see below).

This repository is a worked example of the Shapeshifter replay in
[PGoblin](https://pgremlin.com): record what the old code really did, replay it on the new
code, fix the biggest group of differences, repeat. The earlier examples are
[shapeshift-inflection](https://github.com/Pushkal-Gupta/shapeshift-inflection) (Python to
Rust) and [shapeshift-semver-ts](https://github.com/Pushkal-Gupta/shapeshift-semver-ts)
(Python to TypeScript).

## What was ported

From `humanize.number`: `ordinal`, `intcomma`, `intword`, `apnumber`, `fractional`,
`scientific`, `clamp` and `metric`. From `humanize.filesize`: `naturalsize`. From
`humanize.lists`: `natural_list`. All in the default English locale.

These functions accept anything Python's `int()`, `float()` or `str()` accepts and answer
`str(value)` for the rest, and they hand user-supplied format strings to Python's two
formatting languages. So most of the port is Python itself, as these functions use it:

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
cmd/adapter/               the JSON-lines program the replay talks to
shadow/                    the recorded tapes
fuzz/                      the generators that recorded the random and edge tapes
bench/                     the speed comparison
LOG.md                     each iteration of the replay loop
```

Test with `go test ./...`; it replays every tape in `shadow/` without needing PGoblin.

Why cgo: `metric()` takes `floor(log10(x))` and `naturalsize()` takes `int(log(x, base))`,
and Python gets these from the C library. Go's `math.Log10` is computed differently, and
near a power of ten a last-bit difference changes the answer, so the port calls the same
C functions. The results match Python on the same platform; on another C library they
may not.

## How it was proved

Four tapes, each recorded from humanize 4.17.0 on Python 3.12.3, each line one call with
its arguments and either its result or the name of the exception it raised.

| Tape | Calls | Where the calls came from | Match |
|---|---|---|---|
| `shadow/suite.jsonl` | 475 | humanize's own tests for these functions and the examples in their docstrings (341 passed while recording) | 475 of 475 |
| `shadow/random.jsonl` | 4,000 | `fuzz/gen_tape.py`, seed 20261202: 400 calls per function, with ints up to 120 digits, floats across the whole exponent range, numeric strings with signs, spaces, `_` and `,` separators and non-ASCII digits, malformed strings, None, booleans, lists, dicts, and random format strings | 4,000 of 4,000 |
| `shadow/edge.jsonl` | 18,505 | `fuzz/edge_tape.py`: a fixed sample of 3,000 format specifications on `clamp()` crossed with awkward values (negative zero, subnormals, huge ints, booleans), 54 printf formats on `intword()` and `naturalsize()`, `metric()` and `fractional()` at rounding boundaries, text that `repr()` must escape, and characters Unicode added after 15.0 | 18,505 of 18,505 |
| `shadow/holdout.jsonl` | 19,982 | the random generator, seed 7, 2,000 calls per function, recorded after the port matched the other tapes and not used to change anything | 19,982 of 19,982 |

The suite tape names some functions as `humanize.number:<fn>`, because the docstring
examples call them through their module; the adapter accepts either form.

In the original, 7,486 of the 18,505 edge calls, 355 of the 4,000 random calls and 1,765
of the 19,982 holdout calls end in an exception (`ValueError`, `TypeError`, `IndexError`
or `KeyError`, mostly from bad format strings); those count only when the port raises the
same exception type.

The tapes in their final form match in full. On the way there, the random tape found two
gaps (attribute fields in `clamp`'s format, and the string `"-NaN"`), and the edge tape
found that Go and Python 3.12 disagree on which characters are digits and which are
printable, because they follow different Unicode versions. `LOG.md` has each iteration.

A replay that always passes proves little, so five one-line faults were put into the port
and replayed (details in `LOG.md`). Four were caught, some by only a few calls: moving
`repr()`'s switch to an exponent from 1e16 to 1e15 changed 2 of the 4,000 random calls
and 15 of the 19,982 holdout calls. The fifth, breaking ties in
`Fraction.limit_denominator` the other way, changed nothing on any tape, and a search
found no float input where it would.

## What the tapes do not cover

- The `humanize.time` functions (`naturaldelta`, `naturaltime`, `precisedelta` and the
  rest): their arguments are `datetime` and `timedelta` objects, which the recorder
  cannot write as JSON, so they were not ported.
- Other locales. `humanize.activate()` changes translations and the thousands and decimal
  separators through a thread-local setting the tapes do not record; the port has the
  default English locale only, and `ordinal()`'s `gender` has no effect there.
- A function as `clamp()`'s `format` (the docstring's `format=intword`): it cannot be
  recorded, and the port takes format strings only.
- A number as the `format` of `intword()` or `naturalsize()`. Python takes `%` as float
  modulo and fails later with `AttributeError` or `TypeError`; the port answers
  unsupported.
- NaN and infinity as float arguments, which JSON cannot carry. The strings `"nan"` and
  `"inf"` are on the tapes.
- Platforms: the tapes were recorded and replayed on one Apple M5 Max under macOS; the
  C `log`, `log10` and `pow` of another C library may round differently.
- Unicode versions: the character tables are those of Python 3.12 (Unicode 15.0). Python
  3.13 and later know newer versions; regenerate the tables with
  `python fuzz/gen_unicode.py > humanize/unicode_tables.go` under that Python.
- Strings containing U+0085, U+2028 or U+2029: the tape loader splits lines on them, so
  the generators drop such calls (9 from the edge tape, 18 from the holdout tape) and
  they are not proved.

## Speed

100,000 calls each on the same 1,000 integers (`bench/inputs.json`, cycled), best of five
runs, on one Apple M5 Max, run three times:

| Function | Python 3.12.3, humanize 4.17.0 | Go 1.27.1, this port |
|---|---|---|
| `intcomma` | 53.7 to 61.8 ms | 20.5 to 22.3 ms |
| `intword` | 81.5 to 84.7 ms | 57.2 to 62.8 ms |
| `naturalsize` | 77.5 to 79.3 ms | 43.3 to 46.3 ms |

The port was written to match, not for speed: it keeps every integer in `math/big`,
parses each format string on every call and goes through Python-style values, and a
profile shows most of its time in allocation and garbage collection. To reproduce, run
`python bench/bench.py` with humanize installed and `go run ./bench`, both from the
repository root.

## Recording and replaying

The suite tape was recorded with PGoblin's recorder while humanize's tests ran, for
example:

```
python -m pgoblin.shapeshift --tape suite.jsonl --target humanize:intcomma \
    --target humanize.number:intcomma ... -- -q tests/test_number.py \
    tests/test_filesize.py tests/test_lists.py --doctest-modules src/humanize/number.py \
    src/humanize/filesize.py src/humanize/lists.py
```

and the others with `python fuzz/gen_tape.py OUT N SEED` and `python fuzz/edge_tape.py OUT`.
Replay with `goblin shapeshift replay <tape> -- ./adapter` after
`go build -o adapter ./cmd/adapter`. The adapter reads one JSON request per line,
`{"fn", "args", "kwargs"}`, and answers one line: `{"result": ...}`,
`{"error": "<Python exception type>"}`, or `{"unsupported": true}`.

## Contributing

[CONTRIBUTING.md](CONTRIBUTING.md) has the setup, the replay and the counts a change must
keep, [AGENTS.md](AGENTS.md) the instructions and AI policy for coding agents,
[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) the code of conduct, and
[SECURITY.md](SECURITY.md) how to report a vulnerability.

## Licence

humanize is distributed under the MIT licence, copyright (c) 2010-2020 Jason Moiron and
contributors; its notice is kept in `LICENSE`, and this port is distributed under the same
terms.
