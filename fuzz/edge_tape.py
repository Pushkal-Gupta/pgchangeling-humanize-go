"""Record a tape of hand-picked hard cases for the humanize port.

Systematic rather than random: format specifications for clamp() crossed with awkward
values (negative zero, subnormals, huge ints, booleans), printf-style formats for
intword() and naturalsize(), metric() and fractional() at rounding boundaries, and
str() of text full of characters repr() has to escape.

    python fuzz/edge_tape.py OUT.jsonl [--coverage]

humanize and the PGchangeling recorder (pgchangeling, or pgoblin.changeling) must be
importable.
"""

from __future__ import annotations

import itertools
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

VALUES = [0, 1, -1, 7, 255, -255, 1234567, -9876543210, 10**20, -(10**25) - 7, True, False,
          0.0, -0.0, 0.5, -0.5, 1.5, 2.5, 0.125, 1e-7, -1e-7, 5e-324, 2.2250738585072014e-308,
          123456.789, -123456.789, 1e16, 9.999999999999999e15, 1e22, 1.7976931348623157e308,
          0.1, 2 / 3, 99.995, 0.000123456]

FILLS = ["", "<", ">", "^", "=", "*<", "*>", "*^", "*=", "0<", "0=", "\u00e9^"]
SIGNS = ["", "+", "-", " "]
FLAGS = ["", "z", "#", "z#", "0", "#0", "z0"]
WIDTHS = ["", "1", "8", "15"]
GROUPS = ["", ",", "_"]
PRECS = ["", ".0", ".1", ".3", ".17"]
TYPES = ["", "e", "E", "f", "F", "g", "G", "n", "%", "d", "x", "X", "o", "b", "c", "s"]

PRINTF = ["%.1f", "%f", "%e", "%E", "%g", "%G", "%.0e", "%#.0f", "%#g", "%#.3g", "%+.2f",
          "% .2f", "%010.3f", "%-10.2f|", "%+010.1e", "%d", "%i", "%u", "%5d", "%-5d|", "%05d",
          "%.3d", "%+d", "%s", "%r", "%a", "%.3s", "%10s", "%-10r|", "%x", "%o", "%c", "%%",
          "%.1f%%", "%%%.1f", "%(a)s", "%*d", "%.*f", "%", "%5", "%.", "%q", "%.1f %.1f", "plain",
          "%ld", "%hf", "%Lf", "%.20g", "%.30f", "%#x", "%#o", "%#5.1f", "%-#8.0e|", "\u00e9%.2f"]


# U+0085, U+2028 and U+2029 are written raw into the JSON, and the tape loader splits
# lines with str.splitlines(), which breaks on them; such calls are dropped and counted.
SEPARATORS = ("\u0085", "\u2028", "\u2029")


def line_safe(calls):
    kept = [c for c in calls if not any(s in c.model_dump_json() for s in SEPARATORS)]
    return kept, len(calls) - len(kept)


def mutant_cases():
    """Calls the first mutation check showed missing (see the README's "Proof"). They are
    recorded after all the others, so the earlier calls keep their order on the tape."""
    out = []
    add = out.append
    # printf precision of two digits that do not end in 0 (%.20g and %.30f do).
    for f in ["%.12f", "%.15e", "%.13g", "%.17f", "%.11e", "%13.12f", "%-21.19f|"]:
        add(("intword", [1234567, f], {}))
        add(("intword", [10**33, f], {}))
        add(("naturalsize", [3000, False, False, f], {}))
        add(("naturalsize", [10**9, True, False, f], {}))
    # Strings int() and float() refuse or accept differently: no digits, stray
    # underscores, and the 4,300-digit limit (leading zeros count, and float() of
    # such a string is finite, so int() is reached).
    for s in ["", "+", "-", " ", "_", "1_", "12_", "1__2", "_1", "+_1", " -", "\t+\t",
              "1" * 4300, "1" * 4301, "-" + "1" * 4300, "1_" * 2150 + "1",
              "0" * 4299 + "1", "0" * 4300 + "1", "-" + "0" * 4299 + "7", "0" * 4298 + "15"]:
        for fn in ["ordinal", "intcomma", "intword", "apnumber", "fractional", "scientific",
                   "metric"]:
            add((fn, [s], {}))
    # repr() of strings inside a list: control characters, the escapes \x7f and \x9f,
    # and a plain space.
    for t in ["\x7f", "\x01", "\x1b", "\x9f", "\xad", "\x8d", "a b", " ", "\x0b", "\x1f",
              "\xa0"]:
        add(("ordinal", [[t]], {}))
        add(("natural_list", [[[t]]], {}))
    # Infinities and NaN written as strings, as floor and ceil, and as the value.
    for s in ["nan", "-nan", "inf", "-inf", "+inf", "Infinity", "-Infinity", "NaN"]:
        for fn in ["ordinal", "intcomma", "intword", "apnumber", "fractional", "scientific",
                   "metric", "naturalsize", "clamp"]:
            add((fn, [s], {}))
        add(("clamp", [1.5], {"floor": s}))
        add(("clamp", [1.5], {"ceil": s}))
        add(("clamp", [s], {"floor": 1}))
        add(("clamp", [s], {"ceil": 1}))
    # None where a flag or a unit is expected.
    for args in [[3000, None, None], [3000, None, True], [3000, True, None], [3000, False, None],
                 [1, None, None], [-3000, None, None]]:
        add(("naturalsize", args, {}))
    add(("naturalsize", [3000], {"binary": None}))
    add(("naturalsize", [3000], {"gnu": None}))
    for args in [[5, None], [5, None, 2], [1500, None], [0.001, None], [5, ""], [5, 0]]:
        add(("metric", args, {}))
    # str.format fields with an index, a conversion and a spec after the brackets.
    for f in ["{0[a]:>5}", "{[0]!r}", "{0[a]!r}", "{!r}", "{0!s}", "{0!a}", "{0[a]}", "{0[]}",
              "{[]}", "{0[a]x}", "{0[a].real}", "{!r:>4}", "{0!r:}", "{!}", "{0!}", "{0[a]!}",
              "{0.real!r}", "{0[a][b]}", "{0[}", "{0]}"]:
        add(("clamp", [1], {"format": f}))
        add(("clamp", [2.5], {"format": f}))
    # A format that is not a string: ValueError.
    for f in [5, None, 1.5, ["{}"], True]:
        add(("clamp", [1], {"format": f}))
    return out


def finish(out: str) -> None:
    if PROBE:
        report = PROBE.report()
        write_report(coverage_path(out), report)
        print(f"coverage: lines {report['lines'][0]} of {report['lines'][1]}, branches "
              f"{report['branches'][0]} of {report['branches'][1]}", file=sys.stderr)


def main() -> int:
    out = sys.argv[1]
    specs = set()
    for fill, sign, flag, width, group, prec, typ in itertools.product(
            FILLS, SIGNS, FLAGS, WIDTHS, GROUPS, PRECS, TYPES):
        specs.add(fill + sign + flag + width + group + prec + typ)
    # Keep the tape a few thousand calls: a fixed sample of the specs, each on one value,
    # and every ninth of those on all values.
    specs_sorted = random.Random(1).sample(sorted(specs), 3000)
    calls = []
    for i, s in enumerate(specs_sorted):
        calls.append(("clamp", [VALUES[i % len(VALUES)]], {"format": "{:" + s + "}"}))
        if i % 9 == 0:
            for v in VALUES:
                calls.append(("clamp", [v], {"format": "{:" + s + "}"}))
    for f in PRINTF:
        for v in [1234, 999_950, 1_000_000_000, 10**33, 10**100 * 7, 999_999_999_999]:
            calls.append(("intword", [v, f], {}))
        for v in [0, 1, -1, 999, 1000, 3000, 999_999, 10**9, 10**40, -(2**60), 1.5, 1e300]:
            calls.append(("naturalsize", [v, False, False, f], {}))
            calls.append(("naturalsize", [v, True, True, f], {}))
    for v in VALUES:
        for p in [0, 1, 2, 3, 4, 6, 10]:
            calls.append(("metric", [v, "U", p], {}))
            calls.append(("scientific", [v, p], {}))
        calls.append(("fractional", [v], {}))
        calls.append(("intcomma", [v], {}))
        for nd in [0, 1, 2, 7, 20]:
            calls.append(("intcomma", [v, nd], {}))
    for base in [1, 9.9995, 9.995, 999.5, 999.95, 1.0005, 4.9999999]:
        for e in range(-33, 34, 1):
            for p in [1, 2, 3, 5]:
                calls.append(("metric", [base * 10.0**e, "", p], {}))
    for x in [1 / 3, 2 / 3, 0.999, 0.9995, 0.0005, 0.0004999, 1e-10, 3.14159265, -2.7182818,
              1000000.001, 123.999999, 0.001, 0.0015, -0.75, 1e15 + 0.5, 4503599627370495.5]:
        calls.append(("fractional", [x], {}))
        calls.append(("fractional", [repr(x)], {}))
    texts = ["it's", 'say "hi"', "both ' and \"", "tab\there", "nul\x00", "del\x7f",
             "\x80\x9f", "\u00a0nbsp", "\u00ad", "\u200b", "\u2028", "\ud7ff", "\ue000",
             "\U0001f600", "\U000e0001", "\U0010ffff", "\u0378", "a\u0301", "\\", "\u3000",
             "\u061c", "\ufeff", "\U0001fae8", "\u0890", "\U00011f00", "\u1e9e"]
    for t in texts:
        calls.append(("natural_list", [[t, t + "!"]], {}))
        calls.append(("ordinal", [t], {}))
        calls.append(("clamp", [1], {"format": "{!r:}" + t}))
    for s in ["\u0661\u0662\u0663", "\U0001d7d9\U0001d7da", "\u0ae7\u0ae8", "\uff11\uff12",
              "\u1811\u1812", "\U0001e951", "\U00016ac1", "\U0001e4f1", "\u00b2", "\u2460",
              "\u0f20\u0f21", "\U000104a1", "\U0001fbf1", "1\u202f000", "\u20001", "1\u2007",
              "\x1c1", "1\x1f", "\u00851\u0085"]:
        for fn in ["ordinal", "intcomma", "intword", "apnumber", "fractional", "scientific"]:
            calls.append((fn, [s], {}))
    # repr() switches to an exponent at 1e16 and below 1e-4: values either side of both.
    for x in [1e15, 1.5e15, 9.999999999999998e15, 1e16, 1.0000000000000002e16, 1e-4,
              9.999999999999999e-05, 0.00011, 123456789012345.6, -1e15, 2e16 + 8]:
        calls.append(("intcomma", [x], {}))
        calls.append(("natural_list", [[x, -x]], {}))
        calls.append(("clamp", [x], {}))
        calls.append(("ordinal", [[x]], {}))
    # Characters Unicode added after 15.0 (the version Python 3.12 knows): Garay and
    # outlined digits (16.0), and new letters, which Python 3.12 still treats as
    # unassigned, so int() refuses them and repr() escapes them.
    for t in ["\U00010d41\U00010d42", "\U0001ccf1", "\U00016d70", "\U0001e5d1",
              "\U000105c0", "\u1c89", "\U00011bc0"]:
        for fn in ["ordinal", "intcomma", "apnumber"]:
            calls.append((fn, [t], {}))
        calls.append(("natural_list", [[t]], {}))
        calls.append(("ordinal", [[t]], {}))
    calls.extend(mutant_cases())
    with Recorder([f"humanize:{fn}" for fn in {c[0] for c in calls}],
                  around=PROBE.during if PROBE else None) as rec:
        for fn, args, kwargs in calls:
            try:
                getattr(humanize, fn)(*args, **kwargs)
            except Exception:
                pass
    kept, dropped = line_safe(rec.calls)
    save_tape(out, kept)
    finish(out)
    print(f"recorded {len(kept)} call(s), skipped {rec.skipped}, dropped {dropped} with a "
          f"line separator in them", file=sys.stderr)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
