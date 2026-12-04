"""Record a tape of random calls to humanize's number, file size and list functions.

The original functions are called directly, inside the PGchangeling recorder, so the
tape holds what humanize really answered (a result, or the type of the exception it
raised). Inputs are built from random parts: ints from 0 to 120 digits, floats across
the whole exponent range, numeric strings with signs, spaces, underscores, commas and
non-ASCII digits, malformed strings, None, booleans, lists and dicts, and random
printf-style and str.format format strings.

    python fuzz/gen_tape.py OUT.jsonl [N_PER_FUNCTION] [SEED] [--coverage]

humanize and the PGchangeling recorder (pgchangeling, or pgoblin.changeling) must be
importable.
"""

from __future__ import annotations

import math
import random
import sys
from contextlib import nullcontext

try:
    from pgchangeling import Recorder, save_tape
    from pgchangeling.cover import CoverageProbe, coverage_path, write_report
except ImportError:  # the same recorder, as PGoblin ships it
    from pgoblin.changeling import Recorder, save_tape
    from pgoblin.changeling.cover import CoverageProbe, coverage_path, write_report

# --coverage: branch coverage of the original, measured inside recorded calls and during
# its import, written to <OUT>.coverage.json. The tape is the same with or without it.
PROBE = None
if "--coverage" in sys.argv:
    sys.argv.remove("--coverage")
    PROBE = CoverageProbe(["humanize"])
with PROBE.during() if PROBE else nullcontext():
    import humanize

FUNCS = ["ordinal", "intcomma", "intword", "apnumber", "fractional", "scientific",
         "clamp", "metric", "naturalsize", "natural_list"]

ODD = ["\u00e9", "\u0663", "\uff11", "\U0001d7d8", "\u00a0", "\u2003", "\u3000", "\t",
       "\n", "'", '"', "\\", "\x00", "\x7f", "\u200b", "\u0085", "\U0001f600", "_", ","]


def rint(r: random.Random) -> int:
    k = r.random()
    if k < 0.25:
        n = r.randint(0, 20)
    elif k < 0.5:
        n = r.randint(0, 10**4)
    elif k < 0.8:
        n = r.randint(0, 10 ** r.randint(4, 36))
    elif k < 0.9:
        # just below or at a power of ten, where rounding carries
        n = 10 ** r.randint(1, 40) - r.choice([0, 1, 2, 5, 49, 50, 51, 500])
    else:
        n = r.randint(0, 10 ** r.randint(36, 120))
    return -n if r.random() < 0.25 else n


def rfloat(r: random.Random) -> float:
    k = r.random()
    if k < 0.3:
        x = r.uniform(-1000, 1000)
    elif k < 0.5:
        x = round(r.uniform(-100, 100), r.randint(0, 4))
    elif k < 0.75:
        x = r.uniform(1, 10) * 10.0 ** r.randint(-40, 40)
    elif k < 0.85:
        x = r.choice([0.0, -0.0, 0.5, 1.5, 2.5, 0.125, 1e16, 1e-5, 1e-4, 9.995, 0.9995,
                      999.95, 999999.0, 1e15, 123456789.0, 5e-324, 1.7976931348623157e308])
    elif k < 0.95:
        x = 10.0 ** r.randint(-35, 40) * r.choice([1, 0.9999, 0.99999999, 1.0000001, 9.9995])
    else:
        x = r.uniform(-1, 1) * 10.0 ** r.randint(-320, 308)
    if r.random() < 0.3:
        x = -x
    return x


def numstr(r: random.Random) -> str:
    k = r.random()
    if k < 0.35:
        s = str(rint(r))
    elif k < 0.6:
        s = repr(rfloat(r))
    elif k < 0.7:
        s = f"{r.randint(0, 10**9):,}"
    elif k < 0.78:
        s = r.choice(["inf", "-inf", "nan", "Infinity", "-NaN", "+inf", "iNF"])
    elif k < 0.86:
        n = str(r.randint(0, 10**8))
        s = "_".join(n[i:i + r.randint(1, 3)] for i in range(0, len(n), 3)) if n else n
    else:
        s = str(r.randint(0, 99999)) + r.choice(["", ".", ".5", "e3", "e", ".0e-2"])
    if r.random() < 0.15:
        s = r.choice([" ", "\t", "\u00a0", "\n"]) + s + r.choice(["", " ", "\u3000"])
    if r.random() < 0.08:
        i = r.randint(0, len(s))
        s = s[:i] + r.choice(ODD) + s[i:]
    if r.random() < 0.05:
        s = "".join(chr(0x0660 + int(c)) if c.isdigit() and r.random() < 0.5 else c
                    for c in s)
    return s


def junk(r: random.Random):
    return r.choice([None, True, False, "", "abc", "ten", [1, 2, 3], [], {"a": 1},
                     ["x", 1.5, None], "1.2.3", "--5", "0x10", "1e", "\u00e9t\u00e9"])


def value(r: random.Random):
    k = r.random()
    if k < 0.35:
        return rint(r)
    if k < 0.65:
        return rfloat(r)
    if k < 0.9:
        return numstr(r)
    return junk(r)


def printf_fmt(r: random.Random) -> str:
    if r.random() < 0.6:
        return r.choice(["%.1f", "%.2f", "%.3f", "%0.3f", "%.0f", "%d", "%.1f"])
    flags = "".join(r.choice("-+ #0") for _ in range(r.randint(0, 2)))
    width = str(r.randint(1, 12)) if r.random() < 0.4 else ""
    prec = "." + str(r.randint(0, 8)) if r.random() < 0.7 else ""
    conv = r.choice("fFeEgGdis" + "fffgge" + "rax%c")
    pre = r.choice(["", "", "~", "%%", "a "])
    post = r.choice(["", "", "!", "%%", " x", "%"])
    return pre + "%" + flags + width + prec + conv + post


def spec(r: random.Random) -> str:
    out = ""
    if r.random() < 0.3:
        out += r.choice(["", "*", "0", "x", "\u00e9"]) + r.choice("<>=^")
    if r.random() < 0.3:
        out += r.choice("+- ")
    if r.random() < 0.1:
        out += "z"
    if r.random() < 0.2:
        out += "#"
    if r.random() < 0.2:
        out += "0"
    if r.random() < 0.4:
        out += str(r.randint(1, 20))
    if r.random() < 0.3:
        out += r.choice([",", "_"])
    if r.random() < 0.6:
        out += "." + str(r.randint(0, 12))
    if r.random() < 0.8:
        out += r.choice("eEfFgGn%dxXobcs" + "fffgg%" + "q")
    return out


def brace_fmt(r: random.Random) -> str:
    k = r.random()
    if k < 0.3:
        return r.choice(["{:}", "{:.0%}", "{:.2f}", "{:,}", "{:.3}", "{}", "{0}", "{:e}",
                         "{:.1f} kg", "~{:.2g}"])
    if k < 0.85:
        conv = r.choice(["", "", "", "!r", "!s", "!a"])
        idx = r.choice(["", "", "", "0"])
        body = "{" + idx + conv + ":" + spec(r) + "}"
        return r.choice(["", "", "<", "{{", "x"]) + body + r.choice(["", "", "}}", " u"])
    return r.choice(["{", "}", "{0}{1}", "{x}", "{:{}}", "{!z}", "{0!}", "{0.real}",
                     "{:d}", "no field", "{}{}", "{0}{}", "{:%}{{}}"])


def call(r: random.Random, fn: str) -> None:
    f = getattr(humanize, fn)
    args: list = []
    kwargs: dict = {}
    if fn == "ordinal":
        args = [value(r)]
        if r.random() < 0.3:
            kwargs["gender"] = r.choice(["male", "female", "x", None])
    elif fn == "intcomma":
        args = [value(r)]
        if r.random() < 0.5:
            args.append(r.choice([None, 0, 1, 2, 3, 5, 10, -1, "2", True, 1.5]))
    elif fn in ("intword",):
        args = [value(r)]
        if r.random() < 0.5:
            args.append(printf_fmt(r))
    elif fn in ("apnumber", "fractional"):
        args = [value(r)]
        if fn == "apnumber" and r.random() < 0.3:
            args = [r.randint(-3, 12)]
    elif fn == "scientific":
        args = [value(r)]
        if r.random() < 0.6:
            args.append(r.choice([0, 1, 2, 3, 5, 10, 17, -1, "3", 2.7, None]))
    elif fn == "clamp":
        v = r.choice([rint(r), rfloat(r), rfloat(r), r.randint(-100, 100), None, True])
        if isinstance(v, int) and not isinstance(v, bool) and abs(v) > 10**300:
            v = r.randint(-10**6, 10**6)
        args = [v]
        kwargs["format"] = brace_fmt(r)
        if r.random() < 0.5:
            kwargs["floor"] = r.choice([rfloat(r), r.randint(-100, 100), 0, 0.01])
        if r.random() < 0.5:
            kwargs["ceil"] = r.choice([rfloat(r), r.randint(-100, 100), 1, 0.99])
        if r.random() < 0.3:
            kwargs["floor_token"] = r.choice(["under ", "", "\u2264"])
        if r.random() < 0.3:
            kwargs["ceil_token"] = r.choice(["over ", "", "\u2265"])
        if r.random() < 0.02:
            kwargs["floor"] = "x"
    elif fn == "metric":
        v = r.choice([rfloat(r), rfloat(r), rint(r), r.randint(-10**6, 10**6)])
        if r.random() < 0.03:
            v = junk(r)
        args = [v]
        if r.random() < 0.6:
            args.append(r.choice(["", "V", "W", "F", "Hz", "\u00b0", "\u2032", "\u2033",
                                  "m", "B"]))
        if r.random() < 0.5:
            if len(args) == 1:
                kwargs["precision"] = r.choice([1, 2, 3, 4, 5, 8])
            else:
                args.append(r.choice([1, 2, 3, 4, 5, 8, 0, 2.5]))
    elif fn == "naturalsize":
        k = r.random()
        if k < 0.5:
            v = r.randint(0, 10 ** r.randint(0, 36))
        elif k < 0.8:
            v = rfloat(r)
        else:
            v = numstr(r)
        if r.random() < 0.2:
            v = -v if isinstance(v, (int, float)) else v
        args = [v]
        if r.random() < 0.5:
            args.append(r.random() < 0.5)
        if r.random() < 0.4:
            kwargs["gnu"] = r.random() < 0.5
        if r.random() < 0.4:
            kwargs["format"] = printf_fmt(r)
    elif fn == "natural_list":
        k = r.random()
        n = r.randint(0, 6)
        items = [r.choice([numstr(r), rint(r), rfloat(r), junk(r), "it's", 'say "hi"'])
                 for _ in range(n)]
        args = [items if k < 0.85 else r.choice(["abc", "", {"a": 1, "b": 2}, None, 5])]
    try:
        f(*args, **kwargs)
    except Exception:
        pass


# U+0085, U+2028 and U+2029 are written raw into the JSON, and the tape loader splits
# lines with str.splitlines(), which breaks on them; such calls are dropped and counted.
SEPARATORS = ("\u0085", "\u2028", "\u2029")


def line_safe(calls):
    kept = [c for c in calls if not any(s in c.model_dump_json() for s in SEPARATORS)]
    return kept, len(calls) - len(kept)


def finish(out: str) -> None:
    if PROBE:
        report = PROBE.report()
        write_report(coverage_path(out), report)
        print(f"coverage: lines {report['lines'][0]} of {report['lines'][1]}, branches "
              f"{report['branches'][0]} of {report['branches'][1]}", file=sys.stderr)


def main() -> int:
    out = sys.argv[1]
    per = int(sys.argv[2]) if len(sys.argv) > 2 else 400
    seed = int(sys.argv[3]) if len(sys.argv) > 3 else 20261202
    r = random.Random(seed)
    with Recorder([f"humanize:{fn}" for fn in FUNCS],
                  around=PROBE.during if PROBE else None) as rec:
        for _ in range(per):
            for fn in FUNCS:
                call(r, fn)
    kept, dropped = line_safe(rec.calls)
    save_tape(out, kept)
    finish(out)
    print(f"recorded {len(kept)} call(s), skipped {rec.skipped}, dropped {dropped} with a "
          f"line separator in them", file=sys.stderr)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
