"""Record shadow/qa/survivors.jsonl: calls that kill mutants the other tapes let survive.

After shadow/qa/hunt.jsonl, 306 mutants of the port still survived every tape. Each was
read; most are equivalent or unreachable and are classified in qa/spec.toml with the
reason. These calls kill the ones that were not, each found by building the mutant and
replaying candidate calls on it:

- py.go asciiSpace: '\\v' and '\\f' around a number string are whitespace to int().
- py.go writeEscape: U+FFFF is not printable, so repr() writes it as \\uffff, not \\U0000ffff.
- py.go asBigInt: metric() divides an int by 10**k exactly (int / int), not as floats.
- number.go metricDigits: a float precision whose digits come to exactly 1.
- strformat.go: "{0:{0:{0}}}" nests specs three deep, which str.format refuses.

Run it with humanize 4.17.0 on Python 3.12.3 (qa/run.sh installs it into qa/work/orig):

    PYTHONPATH=qa/work/orig python qa/survivor_tape.py shadow/qa/survivors.jsonl

The tape is then replayed like every other tape; it is never edited by hand.
"""

from __future__ import annotations

import sys

from pgchangeling import Recorder, save_tape

import humanize

calls: list[tuple[str, list[object], dict[str, object]]] = []

# Whitespace int() and float() strip (Py_ISSPACE), one character at a time.
for ws in ["\v", "\f", "\r", "\n", "\t", " "]:
    for f in ("ordinal", "apnumber", "intcomma"):
        calls.append((f, [ws + "5" + ws], {}))
        calls.append((f, ["5" + ws], {}))
        calls.append((f, [ws + "5"], {}))

# repr() of a str at the escape boundaries: \xff, ￿, \U00010000.
for s in ["￿", "￾", "\U0010ffff", "ÿ", "Ā", "\U00010000", "\x7f", "\x80"]:
    calls.append(("natural_list", [[[s]]], {}))

# metric() of ints that a float division would round differently.
for n in [474663379373325534508907132979236, 12345678901234567891, 987654321987654321987,
          2**64 + 3, 10**20 + 1]:
    for p in (17, 20, 25):
        calls.append(("metric", [n, "", p], {}))
        calls.append(("metric", [-n, "V", p], {}))

# A float precision: int(max(0, precision - exponent % 3 - 1)) of exactly 1, 0 and 2.
for v, p in [(15, 3.0), (15, 2.0), (150, 4.0), (1500, 2.0), (15, 2.5), (15, 3.5)]:
    calls.append(("metric", [v, "", p], {}))

# str.format refuses a format spec nested more than two deep.
for t in ["{0:{0:{0}}}", "{0:{0:{0:{0}}}}", "{0:>{0:{0}}}", "{0:{0}}"]:
    for v in (1.5, 5, 3):
        calls.append(("clamp", [v, t], {}))

with Recorder([f"humanize:{n}" for n in {c[0] for c in calls}]) as r:
    for name, args, kwargs in calls:
        try:
            getattr(humanize, name)(*args, **kwargs)
        except Exception:
            pass
    kept = r.calls
save_tape(sys.argv[1], kept)
print(f"recorded {len(kept)} call(s) of {len(calls)}")
