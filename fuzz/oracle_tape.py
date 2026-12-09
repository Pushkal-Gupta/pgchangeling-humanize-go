"""Record shadow/oracle.jsonl and shadow/slow/digest.jsonl: calls whose values a JSON tape
cannot carry as they are.

Every expected answer is recorded from the original, humanize 4.17.0, never written by
hand. The calls go through the release-testing oracles in qa/oracle/, which change only
how a value crosses the tape, never what the original computes:

- `special_float:<fn>`: a NaN or infinite float argument, given as the text "nan", "inf"
  or "-inf" (JSON has no such number). For pyCompare's unordered and infinite cases
  (humanize/py.go, through clamp()'s floor and ceil) and intcomma()'s non-finite branch.
- `big_int:<fn>`: an int of more than 4,300 digits, given as decimal text (the recorder
  cannot write it as a number). For str.format's base-10 digits of a long int, which
  CPython refuses past 4,300 digits.
- `digest:<fn>`: an answer of 2**29 characters or more, recorded as its length and SHA-256.
  For the port's limit of 2**30 characters on a result, a width or a precision
  (humanize/strformat.go, format.go, printf.go, number.go): each call is at 2**30 or just
  above 2**29. The original builds each answer of about 1 GiB in about a second. Also
  for float()'s limit of 10**9 digits (humanize/py.go dtoaDigitsOK), met by naturalsize().

The digest calls go to their own tape, shadow/slow/digest.jsonl: the port takes from one
to about fifteen seconds on each (about three minutes for the tape), too slow to replay on
every mutant of a mutation run, so the run replays shadow/*.jsonl and the mutants this tape
is for are replayed on it one at a time (shadow/verification.json, "mutation").

Run it with humanize 4.17.0 on Python 3.12.3 (qa/run.sh installs it into qa/work/orig):

    PYTHONPATH=qa/oracle:qa/work/orig python fuzz/oracle_tape.py shadow/oracle.jsonl
    PYTHONPATH=qa/oracle:qa/work/orig python fuzz/oracle_tape.py --digest shadow/slow/digest.jsonl

The tape is then replayed like every other tape; it is never edited by hand.
"""

from __future__ import annotations

import importlib
import sys

try:
    from pgchangeling import Recorder, save_tape
except ImportError:  # the same recorder, as PGoblin ships it
    from pgoblin.changeling import Recorder, save_tape

SPECIAL = ["nan", "inf", "-inf"]
calls: list[tuple[str, list[object], dict[str, object]]] = []

# NaN and infinities as the value of every number function, and as clamp()'s value,
# floor and ceil against ordered values of each kind.
for name in ["apnumber", "clamp", "fractional", "intcomma", "intword", "metric",
             "naturalsize", "ordinal", "scientific"]:
    for text in SPECIAL:
        calls.append((f"special_float:{name}", [[0], text], {}))
for text in SPECIAL:
    calls.append(("special_float:intcomma", [[0], text, 2], {}))
ordered: list[object] = [0, 1, -1, 1.5, -1.5, True, 10**20]
for bound in ["floor", "ceil"]:
    for text in SPECIAL:
        for value in ordered:
            calls.append(("special_float:clamp", [[bound], value], {bound: text}))
            calls.append(("special_float:clamp", [[0], text], {bound: value}))
        for other in SPECIAL:
            calls.append(("special_float:clamp", [[0, bound], text], {bound: other}))
for floor in SPECIAL:
    for ceil in SPECIAL:
        calls.append(("special_float:clamp", [["floor", "ceil"], 1], {"floor": floor, "ceil": ceil}))

# Ints of 4,300 digits and more, formatted in base 10 and in other bases.
for digits in [4300, 4301, 5000]:
    for sign in ["", "-"]:
        text = sign + "9" * digits
        for spec in ["{}", "{:d}", "{:n}", "{:,}", "{:_}", "{:>5000}", "{:x}", "{:o}", "{:b}"]:
            calls.append(("big_int:clamp", [[0], text], {"format": spec}))
        for name in ["intcomma", "intword", "apnumber", "ordinal"]:
            calls.append((f"big_int:{name}", [[0], text], {}))

# Answers of 2**30 characters, and of just over 2**29.
for n in [2**30, 2**29 + 1]:
    calls.append(("digest:metric", [1], {"precision": n + 1}))
    calls.append(("digest:clamp", [1.5], {"format": "{:.%df}" % n}))
    calls.append(("digest:clamp", [1], {"format": "{:>%d}" % n}))
    calls.append(("digest:naturalsize", [3000], {"format": "%%.%df" % n}))
calls.append(("digest:naturalsize", [3000], {"format": "%%%d.%df" % (2**30 + 2, 2**30)}))

# float() refuses more than 10**9 digits, leading zeros not counted, or more than 10**9
# digits after the point (CPython's dtoa.c, MAX_DIGITS); naturalsize() calls float() on
# its own printf output. Each pair is on either side of the limit: a sign, leading zeros,
# a first digit 9, three digits before the point, and zeros after the point before the
# first other digit ("0.%0Nd" writes 3 as N digits).
for value, fmt in [(3000, "%.{}f"), (9999, "%.{}f"), (3000, "%+.{}f"),
                   (3000, "%01000000003.{}f"), (300000, "%.{}f")]:
    shift = 2 if value == 300000 else 0
    for n in [10**9 - 1 - shift, 10**9 - shift]:
        calls.append(("digest:naturalsize", [value], {"format": fmt.format(n)}))
for n in [10**9, 10**9 + 1]:
    calls.append(("digest:naturalsize", [3000], {"format": "0.%%0%dd" % n}))
# Exponent digits are not counted, even after a point with no digit before it.
calls.append(("digest:naturalsize", [3000], {"format": "0.5e+%01000000001d"}))

digest = sys.argv[1] == "--digest"
calls = [c for c in calls if c[0].startswith("digest:") == digest]
names = sorted({c[0] for c in calls})
for module in {n.split(":")[0] for n in names}:
    importlib.import_module(module)
with Recorder(names) as r:
    for name, args, kwargs in calls:
        module, fn = name.split(":")
        try:
            getattr(sys.modules[module], fn)(*args, **kwargs)
        except Exception:
            pass
    kept = r.calls
save_tape(sys.argv[-1], kept)
print(f"recorded {len(kept)} of {len(calls)}", file=sys.stderr)
