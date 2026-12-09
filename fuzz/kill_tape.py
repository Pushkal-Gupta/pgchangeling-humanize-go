"""Record shadow/kill.jsonl: calls that kill mutants of the port the other shadow tapes miss.

A mutation run (`pgchangeling mutate`, every mutant of humanize/*.go but the tests and the
generated tables) on suite, random, edge and holdout left mutants alive. Each was built
on its own and replayed on candidate calls; the calls here are the ones that told a
mutant apart from the port. Every expected answer is recorded from the original, never
written by hand. The survivors no call can tell apart are listed in
shadow/verification.json with the reason.

- From the release-testing tapes (shadow/qa/): calls that kill a mutant none of the four
  shadow tapes kills, recorded again here so the shadow tapes alone carry the score.
- int() on a str: scientific() calls int(precision) with no float() first, so the
  underscore rules of int() are reached directly.
- MemoryError: CPython stores a string with 1, 2 or 4 bytes per character, as its widest
  character needs (the text already written ahead of a field counts, the text after it
  does not; a bool field is formatted on its own). A request of 2**47 bytes or more fails
  at once on the recording machine. Every call here was checked to fail at once before it
  was recorded: never add one that does not, as the original would start to fill
  terabytes.

Run it with humanize 4.17.0 on Python 3.12.3 (qa/run.sh installs it into qa/work/orig):

    PYTHONPATH=qa/work/orig python fuzz/kill_tape.py shadow/kill.jsonl

The tape is then replayed like every other tape; it is never edited by hand.
"""

from __future__ import annotations

import sys

try:
    from pgchangeling import Recorder, save_tape
except ImportError:  # the same recorder, as PGoblin ships it
    from pgoblin.changeling import Recorder, save_tape

import humanize

calls: list[tuple[str, list[object], dict[str, object]]] = [
    # From shadow/qa/: one call for each mutant only a release-testing tape kills.
    ('scientific', [0.3, 'x'], {}),
    ('intword', [1200000000, 5], {}),
    ('metric', [1500], {'precision': 18446744073709551616}),
    ('ordinal', [], {}),
    ('ordinal', [1], {'__bogus__': 1}),
    ('intcomma', [1234567, 9223372036854775808], {}),
    ('intcomma', [0, ''], {}),
    ('intword', [999950, '%.\u200bf'], {}),
    ('intword', ['-1000000', '%.129f'], {}),
    ('scientific', [1e+308, ''], {}),
    ('clamp', [-0.0, '{:}', 0.0, 1e+308, 'under ', ''], {}),
    ('clamp', [5e-324, '{{}Y', 6.1, -502196023.0622857, 'uder ', '\t\u0300cX;c90\u0130\uff21-c\xa0\u0300'], {}),
    ('clamp', [0.0001, '{:g\n}', 5.9, 0, 'unYder ', '0_\U0001d11e\u0130_0b\xa0\u0660\u0660.\xdf\uff21\U0001d11e;'], {}),
    ('clamp', [0.0, '{{', -0.0, 0, '', ''], {}),
    ('clamp', [0.5, '{{}}{{}}', -0.0, -5, "X'", ''], {}),
    ('metric', [0.0, {}, 0], {}),
    ('metric', [8.3, {'a': [1]}, -1], {}),
    ('metric', [-5.3, 1.5, 0], {}),
    ('naturalsize', [-1015276013849635127923, True, 0, '%.f'], {}),
    ('naturalsize', [-1, False, [], '%"3f'], {}),
    ('naturalsize', [0, False, [[]], '%:s'], {}),
    ('intcomma', ['\xa0+-nan\u2003'], {}),
    ('natural_list', [[['"\u0300\x00\xa0', '\xa0 \x80\x07a'], ["' ", '']]], {}),
    ('natural_list', [[3.14159, {'k': '"\'\U000e0001'}]], {}),
    ('intword', [999950000, ' %.3e999'], {}),
    ('natural_list', [[['"\u0300', '\U000e0001\U000e0001\x07\x9f'], ["\u200b\U000e0001'\ud7ff", '\\\x00\xad\\"']]], {}),
    ('intword', [1234567, '-0%0.1fe-999'], {}),
    ('intword', [10**101, '%+--.9a'], {}),
    ('scientific', [10**400, 15], {}),
    ('intword', [1234567, '-%.12lge999'], {}),
    ('clamp', [-1234567, '{}{0.real}a{0.x!r:#20.17c}'], {}),
    ('clamp', [-2.71828, '{0[:^00,x}{0!x:<1,.3}{[0]!a:#012.25n}'], {}),
    ('clamp', [1114111, '{:c}'], {}),
    ('ordinal', [-10**400], {}),
    ('naturalsize', [3000, 1.0], {}),
    ('natural_list', [[10**4299]], {}),
    ('clamp', [1.5, '{0..real}'], {}),
    ('intword', [1234567, '%.2147483647s'], {}),
    ('clamp', [1e-05], {'format': '~{:.2g}'}),
    ('clamp', [True], {'format': '{{{:<}', 'floor': 0.01, 'ceil': 0.99}),
    ('clamp', [-25], {'format': '{:c}', 'floor': 0, 'ceil': 1}),
    ('clamp', [55960333415823477], {'format': '<{:9c}}}', 'floor_token': ''}),
    ('scientific', ['-133_.09472847768916'], {}),
    ('naturalsize', ['-inf'], {'format': '%d'}),
    ('clamp', [2, '{0.imag:.2f}'], {}),
    ('clamp', [4, '{0.denominator}'], {}),
    ('clamp', [1.5, '{99999999999999999999}'], {}),
    ('clamp', [1.5, '{9223372036854775807}'], {}),
    ('clamp', [1.5, '{9223372036854775808}'], {}),
    ('clamp', [0.0, '{0[{}]}'], {}),
    ('clamp', [0.0, '{:'], {}),
    ('metric', [1500, '', 1e+300], {}),
    ('intword', [1953, 0.0], {}),
    ('clamp', [1.5, '{:9223372036854775807}'], {}),
    ('clamp', [1.5, '{:281474976710656}'], {}),
    ('intword', [1234567, '%9223372036854775807f'], {}),
    ('intword', [1234567, '%9223372036854775808f'], {}),
    ('intword', [1234567, '%.2147483648f'], {}),
    ('naturalsize', [3000, False, False, '%-281474976710656f'], {}),
    ('ordinal', ['\x0b5\x0b'], {}),
    ('natural_list', [[['\uffff']]], {}),
    ('metric', [474663379373325534508907132979236, '', 17], {}),
    ('metric', [15, '', 3.0], {}),
    ('clamp', [1.5, '{0:{0:{0}}}'], {}),
]

# int() on a str precision: underscores, signs, whitespace and digits of other scripts.
PRECISIONS = ["_1", "1_", "1__2", "1_2", "+_1", "-_1", " 1_2 ", "1_ 2", "1_a", "_", "1_2_3",
              "\t1_0\n", "\u0661_\u0662", "1_\u0662", "1e2", " ", "", "+", "-", "+-1", "01",
              "0_1", "1 2", "\u20031\u2003", "\x7f1", "1\x7f", "~1", "1~", "2_", "_2_", "3__",
              "1_2_", "+1_2", "-0_0", "\v2\f", "\x1c3\x1f", "\x852", "\u30004", "1.5", "1_.5",
              "\u0663", "\uff11\uff12", "4_\u0663", "\u0663_4", "1+", "1-", "1 _2", "1_\t",
              "\t_1", "12_34_5"]
for p in PRECISIONS:
    calls.append(("scientific", [1.5, p], {}))
    calls.append(("scientific", [-12345.678, p], {}))

# MemoryError: width times bytes per character reaches 2**47.
A47, A46, A45 = 2**47, 2**46, 2**45
calls += [
    ("clamp", [1, "{:>%d}" % A47], {}),
    ("clamp", [1, "{:\u0100>%d}" % A46], {}),
    ("clamp", [1, "{:\U0001F600>%d}" % A45], {}),
    ("clamp", [0x1F600, "{:>%dc}" % A45], {}),
    ("clamp", [0x10000, "{:>%dc}" % A45], {}),
    ("clamp", [0xFFFF, "{:>%dc}" % A46], {}),
    ("clamp", [0x100, "{:>%dc}" % A46], {}),
    ("clamp", [1, "{!s:\u0100>%d}" % A46], {}),
    ("clamp", [1, "{!r:\uffff<%d}" % A46], {}),
    ("clamp", [1, "{!s:\U00010000<%d}" % A45], {}),
    ("clamp", [1, "\u0100{:>%d}" % A46], {}),
    ("clamp", [1.5, "\u0100{:>%d}" % A46], {}),
    ("clamp", [1, "\U0001F600{:>%d}" % A45], {}),
    ("clamp", [True, "\u0100{0.real:>%d}" % A46], {}),
    ("clamp", [1, "\u0100{!s:>%d}" % A46], {}),
    ("intword", [1234567, "%%-%df" % A47], {}),
    ("intword", [1234567, "\u0100%%-%df" % A46], {}),
    ("intword", [1234567, "\U0001F600%%%df" % A45], {}),
    ("naturalsize", [3000], {"format": "\u0100%%-%df" % A46}),
]

with Recorder([f"humanize:{n}" for n in sorted({c[0] for c in calls})]) as r:
    for name, args, kwargs in calls:
        try:
            getattr(humanize, name)(*args, **kwargs)
        except Exception:
            pass
    kept = r.calls
save_tape(sys.argv[1], kept)
print(f"recorded {len(kept)} call(s) of {len(calls)}")
