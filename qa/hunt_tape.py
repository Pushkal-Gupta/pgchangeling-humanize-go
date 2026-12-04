"""Record shadow/qa/hunt.jsonl: calls aimed at the code that surviving mutants changed.

Release testing (qa/spec.toml) left mutants of the port that no tape caught. This
generator records, on the original, many calls of the shapes those mutants touch: format
strings for str.format (fill, alignment, sign, '#', '0', width, grouping, precision,
every type letter, conversions, indexes, attributes, nesting), printf formats for
intword() and naturalsize() (every flag, width, precision and conversion), numeric
strings for int() and float() (signs, spaces, underscores, exponents, non-ASCII digits),
and lists whose repr() must escape characters. Run it with humanize 4.17.0 on Python
3.12.3 (qa/run.sh installs it into qa/work/orig):

    PYTHONPATH=qa/work/orig python qa/hunt_tape.py shadow/qa/hunt.jsonl [N] [SEED]

The tape is then replayed like every other tape; it is never edited by hand.
"""

from __future__ import annotations

import random
import sys

from pgchangeling import Recorder, save_tape

import humanize

N = int(sys.argv[2]) if len(sys.argv) > 2 else 4000
rng = random.Random(int(sys.argv[3]) if len(sys.argv) > 3 else 20261204)

NUMBERS = [0, 1, -1, 7, 42, -42, 255, 1000, -1234567, 10**20, -(10**20), 2**63, 0.0, -0.0,
           0.5, -0.5, 1.5, 2.5, 3.14159, -2.71828, 1e-5, 1e-4, 9.995, 123456.789, 1e16,
           1e22, -1e-300, 5e-324, 1.7976931348623157e308, True, False, 0x10ffff, 0x110000,
           65, 128, 1114112, -65, 10**400, 0.1, 1e-7, 99.5, 0.000123456]
TYPES = list("bcdeEfFgGnosxX%") + [""] * 4
FILLS = ["", "", "", "*", "0", " ", "é", "{", "}", "<"]


def spec() -> str:
    s = ""
    if rng.random() < 0.4:
        s += rng.choice(FILLS) + rng.choice("<>=^")
    elif rng.random() < 0.2:
        s += rng.choice("<>=^")
    if rng.random() < 0.3:
        s += rng.choice("+- ")
    if rng.random() < 0.1:
        s += "z"
    if rng.random() < 0.2:
        s += "#"
    if rng.random() < 0.2:
        s += "0"
    if rng.random() < 0.4:
        s += str(rng.choice([0, 1, 2, 5, 8, 12, 20, 33]))
    if rng.random() < 0.3:
        s += rng.choice([",", "_", ",_", "_,", ",,"])
    if rng.random() < 0.5:
        s += "." + str(rng.choice([0, 1, 2, 3, 6, 10, 17, 25]))
        if rng.random() < 0.1:
            s += rng.choice([",", "_"])
    if rng.random() < 0.7:
        s += rng.choice(TYPES)
    if rng.random() < 0.05:
        s += rng.choice(["{}", "{0}", "{:}", "x", "%", "١"])
    return s


def template() -> str:
    parts = []
    for _ in range(rng.randint(1, 3)):
        if rng.random() < 0.3:
            parts.append(rng.choice(["a", " ", "{{", "}}", "x=", "é", "%"]))
        name = rng.choice(["", "", "0", "0", "1", "٠", "0.real", "0.imag", "0[0]",
                           "0.numerator", "0.x", "[0]", "0[", "0.", "a"])
        conv = rng.choice(["", "", "", "!r", "!s", "!a", "!x", "!"])
        sp = ""
        if rng.random() < 0.85:
            sp = ":" + spec()
        if rng.random() < 0.05:
            sp = ":{" + rng.choice(["", "0", "1", ":{}"]) + "}"
        parts.append("{" + name + conv + sp + "}")
    return "".join(parts)


def printf() -> str:
    s = "%"
    if rng.random() < 0.05:
        s += "(x)"
    for _ in range(rng.randint(0, 3)):
        s += rng.choice("-+ #0")
    if rng.random() < 0.5:
        s += rng.choice(["1", "5", "10", "12", "*", "0", "9", "19", "29", "90"])
    if rng.random() < 0.5:
        s += "." + rng.choice(["", "0", "1", "2", "3", "7", "12", "*", "9", "19"])
    if rng.random() < 0.1:
        s += rng.choice("hlL")
    s += rng.choice(list("diouxXeEfFgGcrsa%") + ["", "q", "é"])
    pre = rng.choice(["", "", "~", "%%", "x%%y ", "-", "+", "-0", " "])
    post = rng.choice(["", "", "!", " %%", "%", "e999", "e-999", "e5", "_0", "0", "j",
                       "  ", "\u0660", "e", ".5"])
    return pre + s + post


DIGITS = "0123456789" * 4 + "١१５\U0001d7d9"


def numstr() -> str:
    s = rng.choice(["", "", " ", "\t", "　", " "])
    s += rng.choice(["", "", "+", "-", "--", "+-"])
    for i in range(rng.randint(0, 8)):
        s += rng.choice(DIGITS)
        if rng.random() < 0.15:
            s += "_"
    if rng.random() < 0.4:
        s += "." + "".join(rng.choice(DIGITS) for _ in range(rng.randint(0, 4)))
    if rng.random() < 0.2:
        s += rng.choice("eE") + rng.choice(["", "+", "-"]) + str(rng.randint(0, 400))
    if rng.random() < 0.1:
        s += rng.choice(["_", "__", ",", "x", "j", "inf", "nan"])
    s += rng.choice(["", "", " ", "\n", " "])
    return s


TEXT = "ab'\"\\\x00\x07\x7f\x80\x9f\xa0\xad \t\né̀​ ퟿\U0001f600\U000e0001"


def text() -> str:
    return "".join(rng.choice(TEXT) for _ in range(rng.randint(0, 5)))


def value() -> object:
    return rng.choice(NUMBERS + [rng.uniform(-1e6, 1e6), rng.randint(-10**30, 10**30)])


calls = []
for _ in range(N):
    calls.append(("clamp", [value(), template()], {}))
    calls.append(("clamp", [value(), "{:" + spec() + "}"], {}))
    calls.append(("intword", [rng.choice([1234567, 10**12 + 5, 999950000, 10**101, -2 * 10**9]),
                              printf()], {}))
    calls.append(("naturalsize", [rng.choice([3000, 1048576, -4096, 10**30, 999999, 1.5e9,
                                              123456 * 10**30, 999999 * 10**30, 1e40]),
                                  rng.random() < 0.5, rng.random() < 0.3, printf()], {}))
    f = rng.choice(["ordinal", "intcomma", "intword", "apnumber", "fractional", "scientific",
                    "naturalsize"])
    calls.append((f, [numstr()], {}))
    calls.append(("intcomma", [rng.choice([numstr(), value()]),
                               rng.choice([0, 1, 2, 3, 12])], {}))
    calls.append(("natural_list", [[text() if rng.random() < 0.5 else [text(), text()]
                                    for _ in range(rng.randint(0, 4))]], {}))
    calls.append(("metric", [rng.choice([value(), 10 ** rng.uniform(-35, 40) * rng.choice([1, -1])]),
                             rng.choice(["", "V", "°", "B"]), rng.randint(0, 8)], {}))
    calls.append(("scientific", [value(), rng.randint(0, 20)], {}))
    calls.append((rng.choice(["ordinal", "apnumber", "fractional", "intcomma"]),
                  [rng.choice([value(), "0" * rng.randint(0, 4400) + "7" * rng.randint(1, 3),
                               rng.uniform(-12, 12)])], {}))
    calls.append(("natural_list", [[rng.choice([value(), text(), None, [value()], {"k": text()}])
                                    for _ in range(rng.randint(0, 5))]], {}))

# Shapes that surviving mutants of the port needed (qa/spec.toml classifies the rest; qa/survivor_tape.py records the later killers).
for v in (-(10**400), 10**400, -(2**1100), 2**1100):
    for f in ("ordinal", "fractional", "scientific", "naturalsize", "apnumber", "intword"):
        calls.append((f, [v], {}))
    calls.append(("metric", [v], {}))
for flag in (1.0, 0.0, 0.5, -0.0, 2, "", "x", [], [0], {}, None):
    calls.append(("naturalsize", [3000, flag], {}))
    calls.append(("naturalsize", [3000, False, flag], {}))
    calls.append(("naturalsize", [1, False, flag], {}))
    calls.append(("metric", [1500, flag], {}))
    calls.append(("metric", [0, flag], {}))
for n in (10**4299, -(10**4299), 10**4300 - 1, 10**4300):
    calls.append(("natural_list", [[n]], {}))
    calls.append(("intcomma", [n], {}))
    calls.append(("clamp", [1, "{}", n], {}))
calls.append(("natural_list", [["0" * 4300 + "1"]], {}))
for f in ["{:<}", "{:>}", "{:^}", "{:=}", "{:x<05}", "{:<05}", "{:>05}", "{:^07}", "{:*=08}",
          "{:_}", "{:_d}", "{:_x}", "{:,}", "{:_,}", "{:,_}", "{:c}", "{:5c}", "{:<3c}",
          "{:900000000000000000}", "{:.900000000000000000}", "{9000000000000000000}",
          "{922337203685477580}", "{:922337203685477580}", "{!s:>5}", "{!r:^9}", "{!a:5}",
          "{:0}", "{:00}", "{:01}", "{:z}", "{:z.1f}", "{:#}", "{:#x}", "{:#o}", "{:#b}",
          "{:n}", "{:,n}", "{:_n}", "{:%}", "{:.0%}", "{:,.2%}", "{:e}", "{:#.0e}", "{:#.0f}",
          "{:#g}", "{:#.3g}", "{:.3g}", "{:g}", "{:G}", "{:E}", "{:F}",
          "{:{:{}}}", "{:{:{:{}}}}", "{a", "{0!r", "{:", "{0[", "{0[:]}", "{0[!]}", "{0[}]}",
          "{}{0}", "{0}{}", "{}{}", "{0..real}", "{0.[0]}", "{0.real.imag}", "{0.real[0]}",
          "{0[0].real}", "{0[0]x}", "{0.}", "{0[]}", "{0!s:}", "{0!r:>5}", "{0!a:}"]:
    for v in (1.5, 0x10ffff, 0x110000, -1, 0, 7, 1234567, -0.0, 1e-5, 123456.0, 1e16, True):
        calls.append(("clamp", [v, f], {}))

# Widths and precisions at the limits CPython checks while parsing or allocating.
for f in ["{:9223372036854775807}", "{:9223372036854775808}", "{:281474976710656}",
          "{:0=281474976710656}", "{!s:281474976710656}", "{:281474976710656d}",
          "{:.2147483648f}", "{:.2147483648}", "{:.9223372036854775808}", "{:,.2147483648f}"]:
    for v in (1.5, 7, -3):
        calls.append(("clamp", [v, f], {}))
for f in ["%9223372036854775807f", "%9223372036854775808f", "%99999999999999999999f",
          "%.2147483648f", "%.2147483647s", "%.99999999999999999999s", "%281474976710656s",
          "%-281474976710656f", "%0281474976710656d", "%.281474976710656d", "%.2147483648d"]:
    calls.append(("intword", [1234567, f], {}))
    calls.append(("naturalsize", [3000, False, False, f], {}))

kept = []
with Recorder([f"humanize:{n}" for n in {c[0] for c in calls}]) as r:
    for name, args, kwargs in calls:
        try:
            getattr(humanize, name)(*args, **kwargs)
        except Exception:
            pass
    kept = r.calls
save_tape(sys.argv[1], kept)
print(f"recorded {len(kept)} call(s) of {len(calls)}")
