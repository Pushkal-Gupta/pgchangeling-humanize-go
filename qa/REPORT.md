# Release testing: pgchangeling-humanize-go 0.2.0

Port of humanize 4.17.0 to go. Verdict: **pass**, 2026-12-04.

| Technique | Family | Result | Cases | Passed | Measure |
|---|---|---|---:|---:|---|
| ep | black | ok | 349 | 349 | cases matching the original: 349 of 349 |
| bva | black | ok | 163 | 163 | cases matching the original: 163 of 163 |
| decision | black | ok | 44 | 44 | cases matching the original: 44 of 44 |
| state | black | not applicable | 0 | 0 |  |
| usecase | black | ok | 24 | 24 | cases matching the original: 24 of 24 |
| errorguess | black | ok | 192 | 192 | cases matching the original: 192 of 192 |
| pairwise | black | ok | 245 | 245 | value pairs covered by the rows: 435 of 435 |
| fuzz | black | ok | 10000 | 10000 | cases matching the original: 10000 of 10000 |
| statement | white | ok | 54866 | 54866 | lines of the ported functions run on the original: 162 of 167 |
| branch | white | ok | 54866 | 54866 | branches of the ported functions taken on the original: 71 of 76 |
| path | white | ok | 54866 | 54866 | basis paths taken (V = cyclomatic complexity per function): 51 of 54 |
| condition | white | ok | 54866 | 54866 | condition outcomes seen (each atomic condition true and false): 104 of 110 |
| mcc | white | ok | 54866 | 54866 | condition combinations seen (short-circuit vectors, decisions with at most 4 conditions): 93 of 100 |
| mcdc | white | ok | 54866 | 54866 | conditions shown to independently affect their decision: 49 of 55 |
| loop | white | ok | 54866 | 54866 | loop iteration classes reached (0, 1, 2, many): 0 of 0 |
| dataflow | white | ok | 54866 | 54866 | def-use pairs exercised (all-uses: c-uses, and p-uses per branch): 290 of 315 |
| mutation | white | ok | 1545 | 1177 | mutants killed: 1177 of 1474 |
| static | white | ok | 2 | 2 | open findings (of all findings): 0 of 0 |
| matrix | gray | ok | 10 | 10 | functions at the depth their risk requires: 10 of 10 |
| regression | gray | ok | 144143 | 144143 | calls matching on every tape: 144143 of 144143 |
| pattern | gray | ok | 537 | 537 | cases matching the original: 537 of 537 |
| oat | gray | ok | 72 | 72 | cases matching the original: 72 of 72 |
| artifact | gray | ok | 144144 | 144144 | tape calls and examples passing on the installed artifact: 144144 of 144144 |
| security | gray | ok | 76 | 76 | security checks passed: 4 of 4 |

## Details

### ep

Bar: every generated case runs on the original, meets any outcome the spec states, and the port gives the same answer.
Tape: `shadow/qa/ep.jsonl`. Side: both.


### bva

Bar: every generated case runs on the original, meets any outcome the spec states, and the port gives the same answer.
Tape: `shadow/qa/bva.jsonl`. Side: both.


### decision

Bar: every generated case runs on the original, meets any outcome the spec states, and the port gives the same answer.
Tape: `shadow/qa/decision.jsonl`. Side: both.


### state

Not applicable: The ported functions keep no state between calls: each answer depends only on its arguments. The one piece of state in the original, the active locale set by humanize.i18n.activate(), was not ported, so there are no states or transitions to walk.

### usecase

Bar: every generated case runs on the original, meets any outcome the spec states, and the port gives the same answer.
Tape: `shadow/qa/usecase.jsonl`. Side: both.


### errorguess

Bar: every generated case runs on the original, meets any outcome the spec states, and the port gives the same answer.
Tape: `shadow/qa/errorguess.jsonl`. Side: both.


### pairwise

Bar: every generated case runs on the original, meets any outcome the spec states, and the port gives the same answer.
Tape: `shadow/qa/pairwise.jsonl`. Side: both.

- the rows cover 435 of 435 value pairs

### fuzz

Bar: every generated case runs on the original, meets any outcome the spec states, and the port gives the same answer.
Tape: `shadow/qa/fuzz.jsonl`. Side: both.

- seed 0, 1000 case(s) per function

### statement

Bar: Every reachable line of each ported function runs on the original under the tapes, or is listed with a reason; the port's unreached lines are listed.
Tape: `shadow/qa/*.jsonl`. Side: both.

- 162 of 167 lines of the ported functions run on the original. Unreached, 0 without a reason: qa/work/orig/humanize/number.py:193, qa/work/orig/humanize/number.py:203, qa/work/orig/humanize/number.py:515, qa/work/orig/humanize/number.py:530, qa/work/orig/humanize/number.py:586. On the port (go version go1.27.1 darwin/arm64 test -coverprofile): 1424 of 1582 statements
- 134 unreached block(s) listed in the detail. Detail: qa/white/statement.json.

### branch

Bar: Every branch of each ported function is taken on the original, or listed with a reason; the port's branch coverage is reported where its tool has it.
Tape: `shadow/qa/*.jsonl`. Side: both.

- 71 of 76 branches of the ported functions taken on the original. Unreached, 0 without a reason: qa/work/orig/humanize/number.py:192->193, qa/work/orig/humanize/number.py:202->203, qa/work/orig/humanize/number.py:514->515, qa/work/orig/humanize/number.py:529->530, qa/work/orig/humanize/number.py:585->586. On the port (go version go1.27.1 darwin/arm64 test -coverprofile): 1424 of 1582 statements
- 134 unreached block(s) listed in the detail. Detail: qa/white/branch.json.

### path

Bar: Each ported function's basis set (V linearly independent paths, McCabe) is taken, or each path not taken is listed with a reason. Full path coverage is infinite once a loop can repeat, so the basis set is the measure.
Tape: `shadow/qa/*.jsonl`. Side: original.

- 51 of 54 basis paths taken (V = cyclomatic complexity per function). Unreached, 0 without a reason: humanize:clamp#P6, humanize:clamp#P7, humanize:metric#P7. 12242 call(s) left through an exception or a finally block and are not counted as paths. Detail: qa/white/path.json.

### condition

Bar: Every atomic condition in the ported functions is seen both true and false on the original, or listed with a reason.
Tape: `shadow/qa/*.jsonl`. Side: original.

- 104 of 110 condition outcomes seen (each atomic condition true and false). Unreached, 0 without a reason: humanize:intcomma@L192d4c0:false, humanize:intcomma@L202d6c0:true, humanize:intcomma@L202d6c1:true, humanize:clamp@L514d1c0:false, humanize:clamp@L529d5c0:true, humanize:metric@L585d0c0:false. Detail: qa/white/condition.json.

### mcc

Bar: Every feasible combination of condition values (as Python's short-circuit evaluation can produce them) is seen for each decision with at most 4 conditions, or listed with a reason; larger decisions are reported.
Tape: `shadow/qa/*.jsonl`. Side: original.

- 93 of 100 condition combinations seen (short-circuit vectors, decisions with at most 4 conditions). Unreached, 0 without a reason: humanize:intcomma@L192d4:F, humanize:intcomma@L202d6:FT, humanize:intcomma@L202d6:T-, humanize:clamp@L514d1:F, humanize:clamp@L529d5:T, humanize:metric@L585d0:F, humanize:metric@L609d6:FTT. A vector shows T, F or - (not evaluated) per condition. Detail: qa/white/mcc.json.

### mcdc

Bar: Each atomic condition has an independence pair on the original: unique-cause MC/DC (other conditions equal, short-circuited ones as don't-care), else masking MC/DC; or it is listed with a reason. Measured on the original only.
Tape: `shadow/qa/*.jsonl`. Side: original.

- 49 of 55 conditions shown to independently affect their decision. Unreached, 0 without a reason: humanize:intcomma@L192d4c0:mcdc, humanize:intcomma@L202d6c0:mcdc, humanize:intcomma@L202d6c1:mcdc, humanize:clamp@L514d1c0:mcdc, humanize:clamp@L529d5c0:mcdc, humanize:metric@L585d0c0:mcdc. 49 unique-cause, 0 masking. Measured on the original only: no MC/DC tool for the port's language is wired in. Detail: qa/white/mcdc.json.

### loop

Bar: Each for and while loop in the ported functions runs 0, 1, 2 and many (3 or more) times on the original where feasible; an infeasible class is listed with a reason. Comprehensions are not counted as loops.
Tape: `shadow/qa/*.jsonl`. Side: original.

- 0 of 0 loop iteration classes reached (0, 1, 2, many). The ported functions have none, so the bar holds with nothing to measure. Most iterations seen in one entry: 0. Detail: qa/white/loop.json.

### dataflow

Bar: All-uses: every def-use pair of a local variable in the ported functions is exercised on the original, or listed with a reason (all-defs follows).
Tape: `shadow/qa/*.jsonl`. Side: original.

- 290 of 315 def-use pairs exercised (all-uses: c-uses, and p-uses per branch). Unreached, 0 without a reason: humanize:intcomma:decimal_sep@L181->L202->L203, humanize:intcomma:decimal_sep@L181->L203, humanize:intcomma:math@L178->L192->L193, humanize:intcomma:result@L203->L204, humanize:intcomma:result@L199->L203, humanize:intcomma:result@L201->L203, humanize:intcomma:thousands_sep@L180->L202->L203, humanize:intcomma:thousands_sep@L180->L203, and 17 more. All-defs: 103 of 104 definitions reach a use. Detail: qa/white/dataflow.json.

### mutation

Bar: the mutation score is reported and every surviving mutant is classified as equivalent or unreachable with a reason.
Tape: `shadow/qa/*.jsonl`. Side: port.

- 1545 mutant(s): 1177 killed, 297 survived, 61 unviable, 10 timed out; score 79.8%
- classified survivor cmd/adapter/main.go:17 '1' -> '2': equivalent, The size of stdin's read buffer: ReadBytes returns a whole line whatever the buffer size (bufio grows past it, and a size below 16 is raised to 16), so the answers are the same.
- classified survivor cmd/adapter/main.go:17 '1' -> '0': equivalent, The size of stdin's read buffer: ReadBytes returns a whole line whatever the buffer size (bufio grows past it, and a size below 16 is raised to 16), so the answers are the same.
- classified survivor cmd/adapter/main.go:17 '20' -> '21': equivalent, The size of stdin's read buffer: ReadBytes returns a whole line whatever the buffer size (bufio grows past it, and a size below 16 is raised to 16), so the answers are the same.
- classified survivor cmd/adapter/main.go:17 '20' -> '19': equivalent, The size of stdin's read buffer: ReadBytes returns a whole line whatever the buffer size (bufio grows past it, and a size below 16 is raised to 16), so the answers are the same.
- classified survivor cmd/adapter/main.go:20 'false' -> 'true': equivalent, HTML escaping writes <, > and & as \u003c, \u003e and \u0026 inside JSON strings, which decode to the same characters; the replay compares decoded values.
- classified survivor cmd/adapter/main.go:23 '>' -> '>=': equivalent, The replay sends one JSON object per line and never a blank or one-byte line, so answering a blank line, or skipping lines of one byte, changes nothing it reads.
- classified survivor cmd/adapter/main.go:23 '0' -> '1': equivalent, The replay sends one JSON object per line and never a blank or one-byte line, so answering a blank line, or skipping lines of one byte, changes nothing it reads.
- classified survivor cmd/adapter/main.go:36 '||' -> '&&': unreachable, Every line the replay sends is a valid JSON object, so the request is never refused here; the line only guards malformed input.
- classified survivor cmd/adapter/main.go:37 'true' -> 'false': unreachable, Every line the replay sends is a valid JSON object, so this answer for a malformed request is never given.
- classified survivor cmd/adapter/main.go:58 'true' -> 'false': unreachable, Only an unsupported answer changes; a tape call the port answers unsupported never matches on the unchanged port, so no tape call can tell this mutant apart.
- classified survivor humanize/call.go:24 '1' -> '0': equivalent, ordinal's gender argument is ignored by the English suffixes, so passing the value in its place changes nothing.
- classified survivor humanize/call.go:89 '>=' -> '>': equivalent, The recorder always writes the function as 'module:name', so the ':' is never at index 0 and both conditions agree.
- classified survivor humanize/call.go:89 '0' -> '1': equivalent, The recorder always writes the function as 'module:name', so the ':' is never at index 0 and both conditions agree.
- classified survivor humanize/call.go:112 '!=' -> '==': equivalent, The recorder always writes a kwargs object, so kwargs is never nil from the adapter, and normalize is the identity on values decoded from JSON: skipping it changes nothing.
- classified survivor humanize/call.go:157 '!=' -> '==': unreachable, str1 serves only the typed Go entry points (Ordinal, Intcomma, ...); the adapter calls Call directly, so no tape reaches it. TestTypedAPI covers it in go test.
- classified survivor humanize/filesize.go:19 '||' -> '&&': equivalent, mLog receives abs(bytes) or the base, never -inf; C log(nan) is nan and log(+inf) is +inf, so returning x early or calling log gives the same value.
- classified survivor humanize/filesize.go:19 '1' -> '2': equivalent, mLog receives abs(bytes) or the base, never -inf; C log(nan) is nan and log(+inf) is +inf, so returning x early or calling log gives the same value.
- classified survivor humanize/filesize.go:19 '1' -> '0': equivalent, mLog receives abs(bytes) or the base, never -inf; C log(nan) is nan and log(+inf) is +inf, so returning x early or calling log gives the same value.
- classified survivor humanize/filesize.go:22 '<=' -> '<': unreachable, mLog is called only with abs(bytes) >= base (1000 or 1024), NaN or +inf, and the base itself, so x is never at or below 1.
- classified survivor humanize/filesize.go:22 '0' -> '1': unreachable, mLog is called only with abs(bytes) >= base (1000 or 1024), NaN or +inf, and the base itself, so x is never at or below 1.
- classified survivor humanize/filesize.go:55 '<' -> '<=': equivalent, When lg equals len(suffix) exactly, assigning it to itself changes nothing.
- classified survivor humanize/filesize.go:86 '||' -> '&&': unreachable, exp is at least 1 (abs >= base) and at most len(suffix) (min() then one carry, only when exp < len(suffix)), so exp-1 is always a valid index and this IndexError branch is never taken.
- classified survivor humanize/filesize.go:86 '>=' -> '>': unreachable, exp is at least 1 (abs >= base) and at most len(suffix) (min() then one carry, only when exp < len(suffix)), so exp-1 is always a valid index and this IndexError branch is never taken.
- classified survivor humanize/format.go:38 '1' -> '2': equivalent, Any negative precision makes strconv.FormatFloat give the shortest representation, so -2 behaves as -1.
- classified survivor humanize/format.go:45 '1' -> '2': equivalent, The mantissa of an 'e' format holds at most one '.', so replacing up to two is the same as one.
- classified survivor humanize/format.go:73 '<' -> '<=': equivalent, x is an infinity here, never 0 or between 0 and 1, so the sign test is the same.
- classified survivor humanize/format.go:73 '0' -> '1': equivalent, x is an infinity here, never 0 or between 0 and 1, so the sign test is the same.
- classified survivor humanize/format.go:78 '0' -> '1': equivalent, Every code that reaches formatFloatShort (e, f, g, r after lower-casing) assigns mode in the switch below, so the initial value is never used.
- classified survivor humanize/format.go:91 '0' -> '1': equivalent, dtoa treats any mode other than 2 and 3 as the shortest representation, so mode 1 is mode 0.
- classified survivor humanize/format.go:92 '0' -> '1': equivalent, For 'r' the precision is not read again: dtoa ignores it in shortest mode and the 'r' branches use the digits only.
- classified survivor humanize/format.go:124 '0' -> '1': equivalent, exp is read only when useExp is set, and then it is assigned first.
- classified survivor humanize/format.go:130 '0' -> '1': equivalent, With decpt == 1 the mutant sets vStart = decpt - 1 = 0, the value it already has.
- classified survivor humanize/format.go:137 '<' -> '<=': equivalent, When vEnd equals decpt, assigning decpt to it changes nothing.
- classified survivor humanize/format.go:227 '1' -> '2': equivalent, The width default (column 55): every use compares the width with a non-negative length or subtracts it into padding that is only applied when positive, and minWidth for '=' only when the width was given, so -2, 0 and -1 all mean no width.
- classified survivor humanize/format.go:227 '1' -> '0': equivalent, The width default (column 55): every use compares the width with a non-negative length or subtracts it into padding that is only applied when positive, and minWidth for '=' only when the width was given, so -2, 0 and -1 all mean no width.
- classified survivor humanize/format.go:230 '-' -> '+': equivalent, pos is 0 here, so len(rs)+pos equals len(rs)-pos.
- classified survivor humanize/format.go:232 'true' -> 'false': equivalent, alignSet (column 29) is read only inside the '0' branch, which requires fillSet false; when this line runs fillSet is true, so alignSet is never read.
- classified survivor humanize/format.go:234 '-' -> '+': equivalent, pos is 0 here, and parseSpec never receives an empty spec (pyFormat returns early for ''), so len(rs) >= 1 always holds and both changes keep the same test.
- classified survivor humanize/format.go:234 '1' -> '0': equivalent, pos is 0 here, and parseSpec never receives an empty spec (pyFormat returns early for ''), so len(rs) >= 1 always holds and both changes keep the same test.
- classified survivor humanize/format.go:259 '>' -> '>=': equivalent, With no digits consumed the width becomes 0 instead of -1, and as for the default width both mean no padding.
- classified survivor humanize/format.go:273 '==' -> '!=': equivalent, Every spec where the mutant raises or stops raising here is refused later with ValueError anyway (a ',' left over becomes an invalid type or 'Cannot specify' error); only the message differs, and the tapes compare the exception type.
- classified survivor humanize/format.go:300 '>' -> '>=': equivalent, Both branches raise ValueError; the condition only chooses how the type character is written in the message, which the tapes do not compare.
- classified survivor humanize/format.go:300 '32' -> '33': equivalent, Both branches raise ValueError; the condition only chooses how the type character is written in the message, which the tapes do not compare.
- classified survivor humanize/format.go:300 '32' -> '31': equivalent, Both branches raise ValueError; the condition only chooses how the type character is written in the message, which the tapes do not compare.
- classified survivor humanize/format.go:300 '&&' -> '||': equivalent, Both branches raise ValueError; the condition only chooses how the type character is written in the message, which the tapes do not compare.
- classified survivor humanize/format.go:300 '<' -> '<=': equivalent, Both branches raise ValueError; the condition only chooses how the type character is written in the message, which the tapes do not compare.
- classified survivor humanize/format.go:300 '128' -> '129': equivalent, Both branches raise ValueError; the condition only chooses how the type character is written in the message, which the tapes do not compare.
- classified survivor humanize/format.go:300 '128' -> '127': equivalent, Both branches raise ValueError; the condition only chooses how the type character is written in the message, which the tapes do not compare.
- classified survivor humanize/format.go:330 '0' -> '1': equivalent, group is 0, 3 or 4, so group > 1 is group > 0.
- classified survivor humanize/format.go:344 '1' -> '0': equivalent, This path runs only with group 0, where remaining is len(digits) >= 1 (groupDigits is called only for non-empty digits), so the max is never decided by the third argument.
- classified survivor humanize/format.go:357 '0' -> '1': equivalent, With no thousands separator the mutant groups digits one at a time with an empty separator; the zero padding to minWidth and the digits come out the same.
- classified survivor humanize/format.go:392 '>' -> '>=': equivalent, The condition only decides whether checkLength(f.width) runs, and checkLength acts only above 2**30; a number whose digits fill 2**30 characters cannot be on a tape, so the result is the same.
- classified survivor humanize/format.go:392 '+' -> '-': equivalent, The condition only decides whether checkLength(f.width) runs, and checkLength acts only above 2**30; a number whose digits fill 2**30 characters cannot be on a tape, so the result is the same.
- classified survivor humanize/format.go:395 '0' -> '1': equivalent, minWidth 1 instead of 0 when not zero-padding: digits are never empty here, so max(remaining, minWidth, 1) is unchanged.
- classified survivor humanize/format.go:405 '>' -> '>=': equivalent, With padding 0 every pad is 0, the same as skipping the switch.
- classified survivor humanize/format.go:454 '0' -> '1': equivalent, For 'c' a sign in the spec has already raised, so the sign character (1 or 0) is never printed; and a thousands separator with 'c' has already raised, so the locale flag (column 59) has no grouping to turn off.
- classified survivor humanize/format.go:454 'false' -> 'true': equivalent, For 'c' a sign in the spec has already raised, so the sign character (1 or 0) is never printed; and a thousands separator with 'c' has already raised, so the locale flag (column 59) has no grouping to turn off.
- classified survivor humanize/format.go:472 '10' -> '11': equivalent, abs.Text(10) and intStr give the same digits; they differ only above 4,300 digits, and no int that large can be written to a tape (the recorder's JSON encoder refuses it) or produced inside the port.
- classified survivor humanize/format.go:472 '10' -> '9': equivalent, abs.Text(10) and intStr give the same digits; they differ only above 4,300 digits, and no int that large can be written to a tape (the recorder's JSON encoder refuses it) or produced inside the port.
- classified survivor humanize/format.go:495 '0' -> '1': equivalent, With no type the code becomes 'r', and the 'r' path ignores the precision.
- classified survivor humanize/format.go:506 '>' -> '>=': unreachable, Differs only for a precision of exactly 2**31-1, where the port answers unsupported (above 2**30) and the original builds a 2 GiB string; neither answer can be on a tape that matches.
- classified survivor humanize/format.go:511 '>' -> '>=': unreachable, Moves the 2**30 limit where the port stops building digits; a call on either side of it needs a result of about 2**29 to 2**31 characters, which no tape can hold.
- classified survivor humanize/format.go:511 '1' -> '2': unreachable, Moves the 2**30 limit where the port stops building digits; a call on either side of it needs a result of about 2**29 to 2**31 characters, which no tape can hold.
- classified survivor humanize/format.go:511 '30' -> '31': unreachable, Moves the 2**30 limit where the port stops building digits; a call on either side of it needs a result of about 2**29 to 2**31 characters, which no tape can hold.
- classified survivor humanize/format.go:511 '30' -> '29': unreachable, Moves the 2**30 limit where the port stops building digits; a call on either side of it needs a result of about 2**29 to 2**31 characters, which no tape can hold.
- classified survivor humanize/format.go:557 '>' -> '>=': equivalent, Truncating a string to its own length changes nothing.
- classified survivor humanize/format.go:562 '>' -> '>=': equivalent, Only decides whether checkLength(f.width) runs, and checkLength acts only above 2**30 characters, which no tape can hold.
- classified survivor humanize/format.go:562 '0' -> '1': equivalent, Only decides whether checkLength(f.width) runs, and checkLength acts only above 2**30 characters, which no tape can hold.
- classified survivor humanize/format.go:566 '>' -> '>=': equivalent, With pad 0 both pads are 0, the same as skipping the switch.
- classified survivor humanize/format.go:613 '==' -> '!=': unreachable, pyFormat is called only with numbers and strings (clamp's value, a converted field, intcomma's value, metric's float), which return above; this fallback for other types is never reached.
- classified survivor humanize/number.go:18 '10' -> '11': equivalent, An eleventh empty entry is never indexed: the index is n % 10.
- classified survivor humanize/number.go:20 '10' -> '11': equivalent, An eleventh empty entry is never indexed: apnumber indexes only 0 to 9.
- classified survivor humanize/number.go:26 '1' -> '2': equivalent, math.IsInf only looks at the sign of its second argument, so -2 is -1.
- classified survivor humanize/number.go:28 '1' -> '2': equivalent, Only +Inf is left once NaN and -Inf are handled, so IsInf(f, 0) and IsInf(f, 2) are IsInf(f, 1).
- classified survivor humanize/number.go:28 '1' -> '0': equivalent, Only +Inf is left once NaN and -Inf are handled, so IsInf(f, 0) and IsInf(f, 2) are IsInf(f, 1).
- classified survivor humanize/number.go:100 removed '!': unreachable, This branch takes floats and other non-str, non-int values; a float from JSON is always finite, and the strings 'inf' and 'nan' take the str branch, so the not-finite answer is never produced here (other types raise in float()).
- classified survivor humanize/number.go:153 '0' -> '1': equivalent, n >= 1000 here, so powers[0] <= n and the search passes index 0 either way.
- classified survivor humanize/number.go:225 '<=' -> '<': equivalent, The rational is a float's exact value, so its denominator is a power of two and never exactly 1000.
- classified survivor humanize/number.go:233 '>' -> '>=': equivalent, When a convergent's denominator is exactly 1000 the mutant stops one step early, and the bound chosen is that same convergent. Checked against Fraction.limit_denominator on 390,946 floats (every k/2**n sampled up to n = 20 and 350,000 random values, both signs): no difference.
- classified survivor humanize/number.go:245 '<=' -> '<': equivalent, A tie needs the float exactly halfway between two neighbouring fractions with denominators up to 1000; that midpoint's denominator is 2*q1*q2, so both would be powers of two and coprime, which the two bounds here never are. The same 390,946-float check found no difference.
- classified survivor humanize/number.go:253 '0' -> '1': equivalent, floorDivBig is called with a positive divisor (a denominator or q1 >= 1) and adjusts only when the remainder is negative; with b > 0 and m != 0, m.Sign() != 1, m.Sign() < 1, b.Sign() <= 0 and b.Sign() < 1 give the same answers as the original tests.
- classified survivor humanize/number.go:253 '<' -> '<=': equivalent, floorDivBig is called with a positive divisor (a denominator or q1 >= 1) and adjusts only when the remainder is negative; with b > 0 and m != 0, m.Sign() != 1, m.Sign() < 1, b.Sign() <= 0 and b.Sign() < 1 give the same answers as the original tests.
- classified survivor humanize/number.go:253 '0' -> '1': equivalent, floorDivBig is called with a positive divisor (a denominator or q1 >= 1) and adjusts only when the remainder is negative; with b > 0 and m != 0, m.Sign() != 1, m.Sign() < 1, b.Sign() <= 0 and b.Sign() < 1 give the same answers as the original tests.
- classified survivor humanize/number.go:253 '<' -> '<=': equivalent, floorDivBig is called with a positive divisor (a denominator or q1 >= 1) and adjusts only when the remainder is negative; with b > 0 and m != 0, m.Sign() != 1, m.Sign() < 1, b.Sign() <= 0 and b.Sign() < 1 give the same answers as the original tests.
- classified survivor humanize/number.go:253 '0' -> '1': equivalent, floorDivBig is called with a positive divisor (a denominator or q1 >= 1) and adjusts only when the remainder is negative; with b > 0 and m != 0, m.Sign() != 1, m.Sign() < 1, b.Sign() <= 0 and b.Sign() < 1 give the same answers as the original tests.
- classified survivor humanize/number.go:254 '1' -> '2': equivalent, Only the first partial quotient of a negative fraction is one lower; the next one is then 0, and [a-1; 0, b, ...] is the same continued fraction as [a; b, ...], so the same bounds are reached. The 390,946-float check found no difference.
- classified survivor humanize/number.go:364 '>=' -> '>': equivalent, For n = 0 the mutant divides by the float 1.0 instead of the int 1; the dividend is then an int below 1000 in absolute value (or a float already), and int/int and float/1.0 give the same float.
- classified survivor humanize/number.go:364 '0' -> '1': equivalent, For n = 0 the mutant divides by the float 1.0 instead of the int 1; the dividend is then an int below 1000 in absolute value (or a float already), and int/int and float/1.0 give the same float.
- classified survivor humanize/number.go:435 '<' -> '<=': equivalent, For d = 0 both branches return 0.
- classified survivor humanize/number.go:435 '0' -> '1': equivalent, For d = 0 both branches return 0.
- classified survivor humanize/number.go:439 '1' -> '2': equivalent, Callers only test for a negative value (metricPrecision raises ValueError, roundDigits uses 331), so -2 is -1.
- classified survivor humanize/number.go:444 '>' -> '>=': equivalent, For d = 0 both branches return 0.
- classified survivor humanize/number.go:447 '>=' -> '>': equivalent, At exactly 2**63 the conversion saturates to 2**63-1, which metricPrecision refuses with ValueError as it refuses -1, and roundDigits maps both to 331.
- classified survivor humanize/number.go:448 '1' -> '2': equivalent, Callers only test for a negative value, so -2 is -1.
- classified survivor humanize/number.go:453 '0' -> '1': equivalent, Dead code after raise(), which panics.
- classified survivor humanize/number.go:464 '>' -> '>=': unreachable, Differs only for exactly 2**31-1 digits, where the port answers unsupported and the original builds a 2 GiB string; no tape can hold either.
- classified survivor humanize/number.go:466 '>' -> '>=': unreachable, Moves the 2**30-digit limit; a call near it needs a result of about 2**29 to 2**31 characters, which no tape can hold.
- classified survivor humanize/number.go:466 '1' -> '2': unreachable, Moves the 2**30-digit limit; a call near it needs a result of about 2**29 to 2**31 characters, which no tape can hold.
- classified survivor humanize/number.go:466 '30' -> '31': unreachable, Moves the 2**30-digit limit; a call near it needs a result of about 2**29 to 2**31 characters, which no tape can hold.
- classified survivor humanize/number.go:466 '30' -> '29': unreachable, Moves the 2**30-digit limit; a call near it needs a result of about 2**29 to 2**31 characters, which no tape can hold.
- classified survivor humanize/number.go:474 '||' -> '&&': equivalent, v is between about 0.1 and 1000 here, and every such double is exact with 60 decimals, so round(x, n) is x for any n from about 60 up, for -1 (shortest round trip) and for the 'leave it' value; the cut at 330 or 331 or 332 never changes the result.
- classified survivor humanize/number.go:474 '>' -> '>=': equivalent, v is between about 0.1 and 1000 here, and every such double is exact with 60 decimals, so round(x, n) is x for any n from about 60 up, for -1 (shortest round trip) and for the 'leave it' value; the cut at 330 or 331 or 332 never changes the result.
- classified survivor humanize/number.go:474 '331' -> '332': equivalent, v is between about 0.1 and 1000 here, and every such double is exact with 60 decimals, so round(x, n) is x for any n from about 60 up, for -1 (shortest round trip) and for the 'leave it' value; the cut at 330 or 331 or 332 never changes the result.
- classified survivor humanize/number.go:474 '331' -> '330': equivalent, v is between about 0.1 and 1000 here, and every such double is exact with 60 decimals, so round(x, n) is x for any n from about 60 up, for -1 (shortest round trip) and for the 'leave it' value; the cut at 330 or 331 or 332 never changes the result.
- classified survivor humanize/number.go:475 '331' -> '332': equivalent, Any ndigits from about 60 up leaves v unchanged (v is between about 0.1 and 1000), so 330, 331 and 332 give the same value.
- classified survivor humanize/number.go:475 '331' -> '330': equivalent, Any ndigits from about 60 up leaves v unchanged (v is between about 0.1 and 1000), so 330, 331 and 332 give the same value.
- classified survivor humanize/number.go:482 '>' -> '>=': equivalent, pyRound gets v between about 0.1 and 1000, exact with 60 decimals, so formatting with 329 to 331 decimals and parsing back returns v, as returning v does.
- classified survivor humanize/number.go:482 '330' -> '331': equivalent, pyRound gets v between about 0.1 and 1000, exact with 60 decimals, so formatting with 329 to 331 decimals and parsing back returns v, as returning v does.
- classified survivor humanize/number.go:482 '330' -> '329': equivalent, pyRound gets v between about 0.1 and 1000, exact with 60 decimals, so formatting with 329 to 331 decimals and parsing back returns v, as returning v does.
- classified survivor humanize/number.go:485 '64' -> '65': equivalent, strconv.ParseFloat treats every bitSize other than 32 as 64 (column 65 is ParseFloat's).
- classified survivor humanize/number.go:485 '64' -> '63': equivalent, strconv.ParseFloat treats every bitSize other than 32 as 64 (column 65 is ParseFloat's).
- classified survivor humanize/printf.go:13 '1' -> '2': equivalent, The flags stay distinct bits (2, 4, 8, 16, 32) and are only tested by name.
- classified survivor humanize/printf.go:70 '1' -> '2': equivalent, width (column 19) is only compared with the body length, which is at least 0, and prec (column 23) only tested as negative, so -2, 0 and -1 behave alike where the mutant survives.
- classified survivor humanize/printf.go:70 '1' -> '0': equivalent, width (column 19) is only compared with the body length, which is at least 0, and prec (column 23) only tested as negative, so -2, 0 and -1 behave alike where the mutant survives.
- classified survivor humanize/printf.go:70 '1' -> '2': equivalent, width (column 19) is only compared with the body length, which is at least 0, and prec (column 23) only tested as negative, so -2, 0 and -1 behave alike where the mutant survives.
- classified survivor humanize/printf.go:79 removed '!': equivalent, Both branches raise TypeError ('* wants int' or 'not enough arguments'); the tapes compare the exception type only.
- classified survivor humanize/printf.go:83 '>=' -> '>': equivalent, A '0' here has already been taken as a flag by the loop above, so ch is never '0'.
- classified survivor humanize/printf.go:100 removed '!': equivalent, Both branches raise TypeError ('* wants int' or 'not enough arguments'); the tapes compare the exception type only.
- classified survivor humanize/printf.go:136 '>' -> '>=': equivalent, Truncating a string to its own length changes nothing.
- classified survivor humanize/printf.go:149 '>' -> '>=': unreachable, Moves the 2**30 precision limit; a call near it needs a result of about 2**29 to 2**31 characters, which no tape can hold.
- classified survivor humanize/printf.go:149 '1' -> '2': unreachable, Moves the 2**30 precision limit; a call near it needs a result of about 2**29 to 2**31 characters, which no tape can hold.
- classified survivor humanize/printf.go:149 '30' -> '31': unreachable, Moves the 2**30 precision limit; a call near it needs a result of about 2**29 to 2**31 characters, which no tape can hold.
- classified survivor humanize/printf.go:149 '30' -> '29': unreachable, Moves the 2**30 precision limit; a call near it needs a result of about 2**29 to 2**31 characters, which no tape can hold.
- classified survivor humanize/printf.go:156 removed '!': unreachable, percentFormat gets a user format only with a float argument (intword's chopped and rounded values, naturalsize's scaled bytes); the int argument comes only with the fixed '%d Byte(s)' formats. So %c never sees an int, and this branch is never taken.
- classified survivor humanize/printf.go:156 '||' -> '&&': unreachable, percentFormat gets a user format only with a float argument (intword's chopped and rounded values, naturalsize's scaled bytes); the int argument comes only with the fixed '%d Byte(s)' formats. So %c never sees an int, and this branch is never taken.
- classified survivor humanize/printf.go:156 '<' -> '<=': unreachable, percentFormat gets a user format only with a float argument (intword's chopped and rounded values, naturalsize's scaled bytes); the int argument comes only with the fixed '%d Byte(s)' formats. So %c never sees an int, and this branch is never taken.
- classified survivor humanize/printf.go:156 '0' -> '1': unreachable, percentFormat gets a user format only with a float argument (intword's chopped and rounded values, naturalsize's scaled bytes); the int argument comes only with the fixed '%d Byte(s)' formats. So %c never sees an int, and this branch is never taken.
- classified survivor humanize/printf.go:156 '||' -> '&&': unreachable, percentFormat gets a user format only with a float argument (intword's chopped and rounded values, naturalsize's scaled bytes); the int argument comes only with the fixed '%d Byte(s)' formats. So %c never sees an int, and this branch is never taken.
- classified survivor humanize/printf.go:156 '>' -> '>=': unreachable, percentFormat gets a user format only with a float argument (intword's chopped and rounded values, naturalsize's scaled bytes); the int argument comes only with the fixed '%d Byte(s)' formats. So %c never sees an int, and this branch is never taken.
- classified survivor humanize/printf.go:161 '!=' -> '==': unreachable, percentFormat gets a user format only with a float argument (intword's chopped and rounded values, naturalsize's scaled bytes); the int argument comes only with the fixed '%d Byte(s)' formats. So %c never sees a str, and this branch is never taken.
- classified survivor humanize/printf.go:161 '1' -> '2': unreachable, percentFormat gets a user format only with a float argument (intword's chopped and rounded values, naturalsize's scaled bytes); the int argument comes only with the fixed '%d Byte(s)' formats. So %c never sees a str, and this branch is never taken.
- classified survivor humanize/printf.go:161 '1' -> '0': unreachable, percentFormat gets a user format only with a float argument (intword's chopped and rounded values, naturalsize's scaled bytes); the int argument comes only with the fixed '%d Byte(s)' formats. So %c never sees a str, and this branch is never taken.
- classified survivor humanize/printf.go:169 '-' -> '+': equivalent, Only the index in the ValueError message changes; the tapes compare the exception type.
- classified survivor humanize/printf.go:169 '1' -> '2': equivalent, Only the index in the ValueError message changes; the tapes compare the exception type.
- classified survivor humanize/printf.go:169 '1' -> '0': equivalent, Only the index in the ValueError message changes; the tapes compare the exception type.
- classified survivor humanize/printf.go:190 '==' -> '!=': equivalent, Both branches raise TypeError; only the message differs.
- classified survivor humanize/printf.go:190 '||' -> '&&': equivalent, Both branches raise TypeError; only the message differs.
- classified survivor humanize/printf.go:190 '==' -> '!=': equivalent, Both branches raise TypeError; only the message differs.
- classified survivor humanize/printf.go:190 '||' -> '&&': equivalent, Both branches raise TypeError; only the message differs.
- classified survivor humanize/printf.go:190 '==' -> '!=': equivalent, Both branches raise TypeError; only the message differs.
- classified survivor humanize/printf.go:198 '8' -> '9': unreachable, percentFormat gets a user format only with a float argument (intword's chopped and rounded values, naturalsize's scaled bytes); the int argument comes only with the fixed '%d Byte(s)' formats. A float with %o raises TypeError before the base is used, so base 8 is never used.
- classified survivor humanize/printf.go:198 '8' -> '7': unreachable, percentFormat gets a user format only with a float argument (intword's chopped and rounded values, naturalsize's scaled bytes); the int argument comes only with the fixed '%d Byte(s)' formats. A float with %o raises TypeError before the base is used, so base 8 is never used.
- classified survivor humanize/printf.go:200 '16' -> '17': unreachable, percentFormat gets a user format only with a float argument (intword's chopped and rounded values, naturalsize's scaled bytes); the int argument comes only with the fixed '%d Byte(s)' formats. A float with %x or %X raises TypeError before the base is used, so base 16 is never used.
- classified survivor humanize/printf.go:200 '16' -> '15': unreachable, percentFormat gets a user format only with a float argument (intword's chopped and rounded values, naturalsize's scaled bytes); the int argument comes only with the fixed '%d Byte(s)' formats. A float with %x or %X raises TypeError before the base is used, so base 16 is never used.
- classified survivor humanize/printf.go:204 '==' -> '!=': equivalent, Only base 10 is ever reached (see printf.go:198), and abs.Text(10) and intStr differ only above 4,300 digits, while a float converts to at most 309.
- classified survivor humanize/printf.go:204 '10' -> '11': equivalent, Only base 10 is ever reached (see printf.go:198), and abs.Text(10) and intStr differ only above 4,300 digits, while a float converts to at most 309.
- classified survivor humanize/printf.go:204 '10' -> '9': equivalent, Only base 10 is ever reached (see printf.go:198), and abs.Text(10) and intStr differ only above 4,300 digits, while a float converts to at most 309.
- classified survivor humanize/printf.go:209 '==' -> '!=': equivalent, Only decimal digits reach here (base 16 is unreachable), and upper-casing digits changes nothing.
- classified survivor humanize/printf.go:212 '>' -> '>=': equivalent, Padding with zero zeros changes nothing.
- classified survivor humanize/printf.go:216 '!=' -> '==': equivalent, Only the o, x and X cases add a prefix, and they are never reached (see printf.go:198); for d, i and u the switch does nothing either way.
- classified survivor humanize/printf.go:216 '0' -> '1': equivalent, Only the o, x and X cases add a prefix, and they are never reached (see printf.go:198); for d, i and u the switch does nothing either way.
- classified survivor humanize/printf.go:241 '>' -> '>=': equivalent, A numeric body is never empty and a one-character body is a digit, so neither change alters which bodies start with a sign.
- classified survivor humanize/printf.go:241 '0' -> '1': equivalent, A numeric body is never empty and a one-character body is a digit, so neither change alters which bodies start with a sign.
- classified survivor humanize/printf.go:253 '<' -> '<=': equivalent, Assigning length to width when they are equal changes nothing.
- classified survivor humanize/printf.go:255 '>' -> '>=': equivalent, Only decides whether checkLength(width) runs, which acts only above 2**30 characters; no tape holds such a result.
- classified survivor humanize/printf.go:263 '>' -> '>=': equivalent, When width equals length, decrementing it leaves width < length, and every later use pads only when width > length, so nothing is added either way.
- classified survivor humanize/printf.go:268 '!=' -> '==': equivalent, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). ch is never x, X or o here, so the mutated condition is false as the original is.
- classified survivor humanize/printf.go:268 '0' -> '1': equivalent, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). ch is never x, X or o here, so the mutated condition is false as the original is.
- classified survivor humanize/printf.go:268 '||' -> '&&': equivalent, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). ch is never x, X or o here, so the mutated condition is false as the original is.
- classified survivor humanize/printf.go:268 '||' -> '&&': equivalent, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). ch is never x, X or o here, so the mutated condition is false as the original is.
- classified survivor humanize/printf.go:269 '2' -> '3': unreachable, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). So this line never runs (or prefixLen is 0).
- classified survivor humanize/printf.go:269 '2' -> '1': unreachable, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). So this line never runs (or prefixLen is 0).
- classified survivor humanize/printf.go:270 '!=' -> '==': unreachable, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). So this line never runs (or prefixLen is 0).
- classified survivor humanize/printf.go:271 '2' -> '3': unreachable, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). So this line never runs (or prefixLen is 0).
- classified survivor humanize/printf.go:271 '2' -> '1': unreachable, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). So this line never runs (or prefixLen is 0).
- classified survivor humanize/printf.go:273 '2' -> '3': unreachable, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). So this line never runs (or prefixLen is 0).
- classified survivor humanize/printf.go:273 '2' -> '1': unreachable, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). So this line never runs (or prefixLen is 0).
- classified survivor humanize/printf.go:274 '<' -> '<=': unreachable, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). So this line never runs (or prefixLen is 0).
- classified survivor humanize/printf.go:274 '0' -> '1': unreachable, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). So this line never runs (or prefixLen is 0).
- classified survivor humanize/printf.go:275 '0' -> '1': unreachable, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). So this line never runs (or prefixLen is 0).
- classified survivor humanize/printf.go:277 '2' -> '3': unreachable, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). So this line never runs (or prefixLen is 0).
- classified survivor humanize/printf.go:277 '2' -> '1': unreachable, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). So this line never runs (or prefixLen is 0).
- classified survivor humanize/printf.go:279 '>' -> '>=': equivalent, When width equals length the padding is empty.
- classified survivor humanize/printf.go:287 '0' -> '1': unreachable, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). So this line never runs (or prefixLen is 0).
- classified survivor humanize/printf.go:288 '2' -> '3': unreachable, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). So this line never runs (or prefixLen is 0).
- classified survivor humanize/printf.go:288 '2' -> '1': unreachable, The '#' prefix block is for o, x and X, which never reach printfOutput (a float with them raises TypeError first; see printf.go:198). So this line never runs (or prefixLen is 0).
- classified survivor humanize/printf.go:292 '>' -> '>=': equivalent, When width equals length the padding is empty.
- classified survivor humanize/py.go:53 '0' -> '1': equivalent, Callers ignore the index when the second result is false.
- classified survivor humanize/py.go:58 '<' -> '<=': equivalent, pyIsSpace is called only from toASCIIDigits for r >= 127; at 0x80 the table and the ASCII test both say not a space.
- classified survivor humanize/py.go:59 '>=' -> '>': equivalent, pyIsSpace is called only from toASCIIDigits, for characters from 127 up, so of this ASCII test only r = 127 is ever evaluated, which no change makes a space.
- classified survivor humanize/py.go:59 '<=' -> '<': equivalent, pyIsSpace is called only from toASCIIDigits, for characters from 127 up, so of this ASCII test only r = 127 is ever evaluated, which no change makes a space.
- classified survivor humanize/py.go:59 '||' -> '&&': equivalent, pyIsSpace is called only from toASCIIDigits, for characters from 127 up, so of this ASCII test only r = 127 is ever evaluated, which no change makes a space.
- classified survivor humanize/py.go:59 '>=' -> '>': equivalent, pyIsSpace is called only from toASCIIDigits, for characters from 127 up, so of this ASCII test only r = 127 is ever evaluated, which no change makes a space.
- classified survivor humanize/py.go:59 '<=' -> '<': equivalent, pyIsSpace is called only from toASCIIDigits, for characters from 127 up, so of this ASCII test only r = 127 is ever evaluated, which no change makes a space.
- classified survivor humanize/py.go:59 '||' -> '&&': equivalent, pyIsSpace is called only from toASCIIDigits, for characters from 127 up, so of this ASCII test only r = 127 is ever evaluated, which no change makes a space.
- classified survivor humanize/py.go:77 '<' -> '<=': equivalent, U+0080 is not a decimal digit, so the table gives -1 as the early return does.
- classified survivor humanize/py.go:78 '1' -> '2': equivalent, Callers only test d < 0.
- classified survivor humanize/py.go:83 '1' -> '2': equivalent, Callers only test d < 0.
- classified survivor humanize/py.go:89 'true' -> 'false': equivalent, The slow path keeps characters below 127 as they are and turns DEL into '?'; both DEL and '?' are invalid in int() and float(), so the parse gives the same answer.
- classified survivor humanize/py.go:90 '0' -> '1': equivalent, Strings from JSON are valid UTF-8: a non-ASCII character at byte 0 has a continuation byte (>= 0x80) at byte 1, so the scan still finds it.
- classified survivor humanize/py.go:91 '>=' -> '>': equivalent, A 0x80 byte is a continuation byte, always after a lead byte of 0xc2 or more, which the scan finds first.
- classified survivor humanize/py.go:102 '<' -> '<=': equivalent, Only DEL (127) or '~' (126) move between the branches, becoming '?' or staying as they are; all of them are invalid in int() and float(), so the parse answers the same.
- classified survivor humanize/py.go:102 '127' -> '128': equivalent, Only DEL (127) or '~' (126) move between the branches, becoming '?' or staying as they are; all of them are invalid in int() and float(), so the parse answers the same.
- classified survivor humanize/py.go:102 '127' -> '126': equivalent, Only DEL (127) or '~' (126) move between the branches, becoming '?' or staying as they are; all of them are invalid in int() and float(), so the parse answers the same.
- classified survivor humanize/py.go:122 '>' -> '>=': equivalent, The fast path float64(int64) and big.Float's Float64 both round to nearest, ties to even, so moving the 2**53 bounds (or taking every int64) gives the same float.
- classified survivor humanize/py.go:122 '1' -> '2': equivalent, The fast path float64(int64) and big.Float's Float64 both round to nearest, ties to even, so moving the 2**53 bounds (or taking every int64) gives the same float.
- classified survivor humanize/py.go:122 '1' -> '0': equivalent, The fast path float64(int64) and big.Float's Float64 both round to nearest, ties to even, so moving the 2**53 bounds (or taking every int64) gives the same float.
- classified survivor humanize/py.go:122 '53' -> '54': equivalent, The fast path float64(int64) and big.Float's Float64 both round to nearest, ties to even, so moving the 2**53 bounds (or taking every int64) gives the same float.
- classified survivor humanize/py.go:122 '53' -> '52': equivalent, The fast path float64(int64) and big.Float's Float64 both round to nearest, ties to even, so moving the 2**53 bounds (or taking every int64) gives the same float.
- classified survivor humanize/py.go:122 '&&' -> '||': equivalent, The fast path float64(int64) and big.Float's Float64 both round to nearest, ties to even, so moving the 2**53 bounds (or taking every int64) gives the same float.
- classified survivor humanize/py.go:122 '<' -> '<=': equivalent, The fast path float64(int64) and big.Float's Float64 both round to nearest, ties to even, so moving the 2**53 bounds (or taking every int64) gives the same float.
- classified survivor humanize/py.go:122 '1' -> '2': equivalent, The fast path float64(int64) and big.Float's Float64 both round to nearest, ties to even, so moving the 2**53 bounds (or taking every int64) gives the same float.
- classified survivor humanize/py.go:122 '1' -> '0': equivalent, The fast path float64(int64) and big.Float's Float64 both round to nearest, ties to even, so moving the 2**53 bounds (or taking every int64) gives the same float.
- classified survivor humanize/py.go:122 '53' -> '54': equivalent, The fast path float64(int64) and big.Float's Float64 both round to nearest, ties to even, so moving the 2**53 bounds (or taking every int64) gives the same float.
- classified survivor humanize/py.go:122 '53' -> '52': equivalent, The fast path float64(int64) and big.Float's Float64 both round to nearest, ties to even, so moving the 2**53 bounds (or taking every int64) gives the same float.
- classified survivor humanize/py.go:153 '0' -> '1': equivalent, Dead code after raise(), which panics.
- classified survivor humanize/py.go:164 '0' -> '1': equivalent, Dead code after raise(), which panics.
- classified survivor humanize/py.go:179 'false' -> 'true': equivalent, On a misplaced underscore the mutant returns an empty string as valid; validFloatSyntax refuses the empty string, so float() still fails.
- classified survivor humanize/py.go:184 'false' -> 'true': equivalent, On a misplaced underscore the mutant returns an empty string as valid; validFloatSyntax refuses the empty string, so float() still fails.
- classified survivor humanize/py.go:190 'false' -> 'true': equivalent, On a trailing underscore the mutant returns an empty string as valid; validFloatSyntax refuses the empty string, so float() still fails.
- classified survivor humanize/py.go:198 '0' -> '1': equivalent, The value is ignored when the second result is false.
- classified survivor humanize/py.go:209 '0' -> '1': equivalent, The value is ignored when the second result is false.
- classified survivor humanize/py.go:214 '64' -> '65': equivalent, strconv.ParseFloat treats every bitSize other than 32 as 64.
- classified survivor humanize/py.go:214 '64' -> '63': equivalent, strconv.ParseFloat treats every bitSize other than 32 as 64.
- classified survivor humanize/py.go:216 '&&' -> '||': equivalent, err is always a *strconv.NumError, so ok is true and the condition is the same; and after validFloatSyntax ParseFloat fails only with ErrRange.
- classified survivor humanize/py.go:219 '0' -> '1': unreachable, validFloatSyntax admits only strings strconv.ParseFloat accepts, so ParseFloat never fails here except for range, handled above.
- classified survivor humanize/py.go:219 'false' -> 'true': unreachable, validFloatSyntax admits only strings strconv.ParseFloat accepts, so ParseFloat never fails here except for range, handled above.
- classified survivor humanize/py.go:235 '0' -> '1': equivalent, The mutant lets strings with no digits (such as '', '.', '+', 'e5') past the syntax check, but strconv.ParseFloat refuses every one of them, so float() still fails.
- classified survivor humanize/py.go:255 '0' -> '1': equivalent, The mutant lets an exponent with no digits ('1e', '1e+') past the syntax check, but strconv.ParseFloat refuses it, so float() still fails.
- classified survivor humanize/py.go:261 'false' -> 'true': equivalent, The mutant lets an exponent with no digits past the syntax check, but strconv.ParseFloat refuses it, so float() still fails.
- classified survivor humanize/py.go:280 'false' -> 'true': equivalent, parseIntString runs only on strings float() has accepted (toIntOrStr and intcomma call float() first), and float() accepts an underscore only between two digits; so every '_' seen here has a digit before and after it and is not last, and none of these checks can come out differently.
- classified survivor humanize/py.go:289 '||' -> '&&': equivalent, parseIntString runs only on strings float() has accepted (toIntOrStr and intcomma call float() first), and float() accepts an underscore only between two digits; so every '_' seen here has a digit before and after it and is not last, and none of these checks can come out differently. (The '1' -> '0' at column 58 is killed by the tapes; columns 23 and 42 only test i < len or the '_' itself against '0'.)
- classified survivor humanize/py.go:289 '+' -> '-': equivalent, parseIntString runs only on strings float() has accepted (toIntOrStr and intcomma call float() first), and float() accepts an underscore only between two digits; so every '_' seen here has a digit before and after it and is not last, and none of these checks can come out differently. (The '1' -> '0' at column 58 is killed by the tapes; columns 23 and 42 only test i < len or the '_' itself against '0'.)
- classified survivor humanize/py.go:289 '1' -> '0': equivalent, parseIntString runs only on strings float() has accepted (toIntOrStr and intcomma call float() first), and float() accepts an underscore only between two digits; so every '_' seen here has a digit before and after it and is not last, and none of these checks can come out differently. (The '1' -> '0' at column 58 is killed by the tapes; columns 23 and 42 only test i < len or the '_' itself against '0'.)
- classified survivor humanize/py.go:289 '>=' -> '>': equivalent, parseIntString runs only on strings float() has accepted (toIntOrStr and intcomma call float() first), and float() accepts an underscore only between two digits; so every '_' seen here has a digit before and after it and is not last, and none of these checks can come out differently. (The '1' -> '0' at column 58 is killed by the tapes; columns 23 and 42 only test i < len or the '_' itself against '0'.)
- classified survivor humanize/py.go:289 '||' -> '&&': equivalent, parseIntString runs only on strings float() has accepted (toIntOrStr and intcomma call float() first), and float() accepts an underscore only between two digits; so every '_' seen here has a digit before and after it and is not last, and none of these checks can come out differently. (The '1' -> '0' at column 58 is killed by the tapes; columns 23 and 42 only test i < len or the '_' itself against '0'.)
- classified survivor humanize/py.go:289 '+' -> '-': equivalent, parseIntString runs only on strings float() has accepted (toIntOrStr and intcomma call float() first), and float() accepts an underscore only between two digits; so every '_' seen here has a digit before and after it and is not last, and none of these checks can come out differently. (The '1' -> '0' at column 58 is killed by the tapes; columns 23 and 42 only test i < len or the '_' itself against '0'.)
- classified survivor humanize/py.go:289 '1' -> '0': equivalent, parseIntString runs only on strings float() has accepted (toIntOrStr and intcomma call float() first), and float() accepts an underscore only between two digits; so every '_' seen here has a digit before and after it and is not last, and none of these checks can come out differently. (The '1' -> '0' at column 58 is killed by the tapes; columns 23 and 42 only test i < len or the '_' itself against '0'.)
- classified survivor humanize/py.go:289 '||' -> '&&': equivalent, parseIntString runs only on strings float() has accepted (toIntOrStr and intcomma call float() first), and float() accepts an underscore only between two digits; so every '_' seen here has a digit before and after it and is not last, and none of these checks can come out differently. (The '1' -> '0' at column 58 is killed by the tapes; columns 23 and 42 only test i < len or the '_' itself against '0'.)
- classified survivor humanize/py.go:289 '+' -> '-': equivalent, parseIntString runs only on strings float() has accepted (toIntOrStr and intcomma call float() first), and float() accepts an underscore only between two digits; so every '_' seen here has a digit before and after it and is not last, and none of these checks can come out differently. (The '1' -> '0' at column 58 is killed by the tapes; columns 23 and 42 only test i < len or the '_' itself against '0'.)
- classified survivor humanize/py.go:290 'false' -> 'true': equivalent, parseIntString runs only on strings float() has accepted (toIntOrStr and intcomma call float() first), and float() accepts an underscore only between two digits; so every '_' seen here has a digit before and after it and is not last, and none of these checks can come out differently.
- classified survivor humanize/py.go:292 'false' -> 'true': equivalent, parseIntString runs only on strings float() has accepted (toIntOrStr and intcomma call float() first), and float() accepts an underscore only between two digits; so every '_' seen here has a digit before and after it and is not last, and none of these checks can come out differently.
- classified survivor humanize/py.go:324 '>' -> '>=': equivalent, int64(f) is exact for every float below 2**63 in absolute value, and the slow path (Trunc, then big.Float.Int) is exact for all, so moving the fast-path bounds anywhere up to 2**63 gives the same int.
- classified survivor humanize/py.go:324 '1' -> '2': equivalent, int64(f) is exact for every float below 2**63 in absolute value, and the slow path (Trunc, then big.Float.Int) is exact for all, so moving the fast-path bounds anywhere up to 2**63 gives the same int.
- classified survivor humanize/py.go:324 '1' -> '0': equivalent, int64(f) is exact for every float below 2**63 in absolute value, and the slow path (Trunc, then big.Float.Int) is exact for all, so moving the fast-path bounds anywhere up to 2**63 gives the same int.
- classified survivor humanize/py.go:324 '62' -> '63': equivalent, int64(f) is exact for every float below 2**63 in absolute value, and the slow path (Trunc, then big.Float.Int) is exact for all, so moving the fast-path bounds anywhere up to 2**63 gives the same int.
- classified survivor humanize/py.go:324 '62' -> '61': equivalent, int64(f) is exact for every float below 2**63 in absolute value, and the slow path (Trunc, then big.Float.Int) is exact for all, so moving the fast-path bounds anywhere up to 2**63 gives the same int.
- classified survivor humanize/py.go:324 '<' -> '<=': equivalent, int64(f) is exact for every float below 2**63 in absolute value, and the slow path (Trunc, then big.Float.Int) is exact for all, so moving the fast-path bounds anywhere up to 2**63 gives the same int.
- classified survivor humanize/py.go:324 '1' -> '2': equivalent, int64(f) is exact for every float below 2**63 in absolute value, and the slow path (Trunc, then big.Float.Int) is exact for all, so moving the fast-path bounds anywhere up to 2**63 gives the same int.
- classified survivor humanize/py.go:324 '1' -> '0': equivalent, int64(f) is exact for every float below 2**63 in absolute value, and the slow path (Trunc, then big.Float.Int) is exact for all, so moving the fast-path bounds anywhere up to 2**63 gives the same int.
- classified survivor humanize/py.go:324 '62' -> '63': equivalent, int64(f) is exact for every float below 2**63 in absolute value, and the slow path (Trunc, then big.Float.Int) is exact for all, so moving the fast-path bounds anywhere up to 2**63 gives the same int.
- classified survivor humanize/py.go:324 '62' -> '61': equivalent, int64(f) is exact for every float below 2**63 in absolute value, and the slow path (Trunc, then big.Float.Int) is exact for all, so moving the fast-path bounds anywhere up to 2**63 gives the same int.
- classified survivor humanize/py.go:380 'true' -> 'false': unreachable, Every Value is one of the types listed above, so the default return is never reached.
- classified survivor humanize/py.go:391 '<' -> '<=': unreachable, Differs only for an int of exactly 4,301 digits (or zero, which is int64 and returns above); no such int can be on a tape (the recorder's JSON encoder refuses ints over 4,300 digits) or arise in the port.
- classified survivor humanize/py.go:391 '0' -> '1': unreachable, Differs only for an int of exactly 4,301 digits (or zero, which is int64 and returns above); no such int can be on a tape (the recorder's JSON encoder refuses ints over 4,300 digits) or arise in the port.
- classified survivor humanize/py.go:402 '0' -> '1': equivalent, For 'r' formatFloatShort sets the precision to 0 itself.
- classified survivor humanize/py.go:450 '<' -> '<=': equivalent, pyASCII receives only repr() of numbers (clamp's value, a printf float), which is ASCII, so 0x80 never occurs.
- classified survivor humanize/py.go:469 '<=' -> '<': equivalent, Only U+00FF moves to the \u branch; repr() of a str prints U+00FF as it is (printable), and pyASCII sees only ASCII reprs of numbers, so it is never escaped.
- classified survivor humanize/py.go:507 '<' -> '<=': equivalent, 0x7f is caught by the case above, so it never reaches this one.
- classified survivor humanize/py.go:554 '==' -> '!=': equivalent, With two equal floats the mutant returns 2 instead of 0; the only callers with two floats are less and greater (clamp), which test for -1 and 1, so neither result counts.
- classified survivor humanize/py.go:557 '2' -> '3': unreachable, Needs two floats with one NaN; only clamp compares two floats, and both come from JSON, which carries no NaN.
- classified survivor humanize/py.go:557 '2' -> '1': unreachable, Needs two floats with one NaN; only clamp compares two floats, and both come from JSON, which carries no NaN.
- classified survivor humanize/py.go:561 '2' -> '3': equivalent, Callers pass a float from JSON (always finite) or an int as b, and a only a float from JSON or intword's rounded value; a NaN a here comes only from intword (a format such as 'nan%.0s'), whose caller tests == 0, which 1, 2 and 3 all fail.
- classified survivor humanize/py.go:561 '2' -> '1': equivalent, Callers pass a float from JSON (always finite) or an int as b, and a only a float from JSON or intword's rounded value; a NaN a here comes only from intword (a format such as 'nan%.0s'), whose caller tests == 0, which 1, 2 and 3 all fail.
- classified survivor humanize/py.go:563 '>' -> '>=': equivalent, Callers pass a float from JSON (always finite) or an int as b, and a only a float from JSON or intword's rounded value; an infinite a comes only from intword, whose caller tests == 0; +1 and -1 both fail it.
- classified survivor humanize/py.go:563 '0' -> '1': equivalent, Callers pass a float from JSON (always finite) or an int as b, and a only a float from JSON or intword's rounded value; an infinite a comes only from intword, whose caller tests == 0; +1 and -1 both fail it.
- classified survivor humanize/py.go:564 '1' -> '2': equivalent, Callers pass a float from JSON (always finite) or an int as b, and a only a float from JSON or intword's rounded value; an infinite a comes only from intword, whose caller tests == 0; 1 and 2 both fail it.
- classified survivor humanize/py.go:566 '-' -> '+': equivalent, Callers pass a float from JSON (always finite) or an int as b, and a only a float from JSON or intword's rounded value; an infinite a comes only from intword, whose caller tests == 0; -1, 1 and -2 all fail it.
- classified survivor humanize/py.go:566 '1' -> '2': equivalent, Callers pass a float from JSON (always finite) or an int as b, and a only a float from JSON or intword's rounded value; an infinite a comes only from intword, whose caller tests == 0; -1, 1 and -2 all fail it.
- classified survivor humanize/py.go:568 '||' -> '&&': equivalent, Callers pass a float from JSON (always finite) or an int as b, and a only a float from JSON or intword's rounded value; b is never NaN or infinite, so this test is false either way.
- classified survivor humanize/py.go:568 '0' -> '1': equivalent, Callers pass a float from JSON (always finite) or an int as b, and a only a float from JSON or intword's rounded value; b is never NaN or infinite, so this test is false either way.
- classified survivor humanize/py.go:570 '2' -> '3': unreachable, Callers pass a float from JSON (always finite) or an int as b, and a only a float from JSON or intword's rounded value; b is never NaN or infinite, so this branch never runs.
- classified survivor humanize/py.go:570 '2' -> '1': unreachable, Callers pass a float from JSON (always finite) or an int as b, and a only a float from JSON or intword's rounded value; b is never NaN or infinite, so this branch never runs.
- classified survivor humanize/py.go:572 '>' -> '>=': unreachable, Callers pass a float from JSON (always finite) or an int as b, and a only a float from JSON or intword's rounded value; b is never NaN or infinite, so this branch never runs.
- classified survivor humanize/py.go:572 '0' -> '1': unreachable, Callers pass a float from JSON (always finite) or an int as b, and a only a float from JSON or intword's rounded value; b is never NaN or infinite, so this branch never runs.
- classified survivor humanize/py.go:573 '-' -> '+': unreachable, Callers pass a float from JSON (always finite) or an int as b, and a only a float from JSON or intword's rounded value; b is never NaN or infinite, so this branch never runs.
- classified survivor humanize/py.go:573 '1' -> '2': unreachable, Callers pass a float from JSON (always finite) or an int as b, and a only a float from JSON or intword's rounded value; b is never NaN or infinite, so this branch never runs.
- classified survivor humanize/py.go:573 '1' -> '0': unreachable, Callers pass a float from JSON (always finite) or an int as b, and a only a float from JSON or intword's rounded value; b is never NaN or infinite, so this branch never runs.
- classified survivor humanize/py.go:575 '1' -> '2': unreachable, Callers pass a float from JSON (always finite) or an int as b, and a only a float from JSON or intword's rounded value; b is never NaN or infinite, so this branch never runs.
- classified survivor humanize/py.go:575 '1' -> '0': unreachable, Callers pass a float from JSON (always finite) or an int as b, and a only a float from JSON or intword's rounded value; b is never NaN or infinite, so this branch never runs.
- classified survivor humanize/py.go:589 '0' -> '1': equivalent, intTrueDiv never overflows to -inf: intword divides a positive n below 2**1024 by at least 1000, and metric divides an int below 10**33 by a power of ten, so testing only +inf is the same.
- classified survivor humanize/py.go:613 'true' -> 'false': equivalent, Only trueDiv reads the flag; for True it then divides float(True) = 1.0 by 1.0 (metric's bucket for a bool is 0), the same as the int division.
- classified survivor humanize/py.go:615 'true' -> 'false': equivalent, Only trueDiv reads the flag; metric(False) has exponent 0 and divides 0.0 by 1.0, the same as the int division.
- classified survivor humanize/py.go:631 '<' -> '<=': equivalent, floorDiv is called only with b = 3 and when a % b != 0, so a != 0; for such a, a < 1 and a <= 0 equal a < 0, and for b = 3 all three tests are false.
- classified survivor humanize/py.go:631 '0' -> '1': equivalent, floorDiv is called only with b = 3 and when a % b != 0, so a != 0; for such a, a < 1 and a <= 0 equal a < 0, and for b = 3 all three tests are false.
- classified survivor humanize/py.go:631 '<' -> '<=': equivalent, floorDiv is called only with b = 3 and when a % b != 0, so a != 0; for such a, a < 1 and a <= 0 equal a < 0, and for b = 3 all three tests are false.
- classified survivor humanize/py.go:631 '0' -> '1': equivalent, floorDiv is called only with b = 3 and when a % b != 0, so a != 0; for such a, a < 1 and a <= 0 equal a < 0, and for b = 3 all three tests are false.
- classified survivor humanize/py.go:639 '0' -> '1': equivalent, floorMod is called only with b = 3: m != 1 differs from m != 0 only for m in {0, 1}, where the sign test is false anyway; m < 1 and m <= 0 equal m < 0 for m != 0; and b < 1, b <= 0 are false like b < 0.
- classified survivor humanize/py.go:639 '<' -> '<=': equivalent, floorMod is called only with b = 3: m != 1 differs from m != 0 only for m in {0, 1}, where the sign test is false anyway; m < 1 and m <= 0 equal m < 0 for m != 0; and b < 1, b <= 0 are false like b < 0.
- classified survivor humanize/py.go:639 '0' -> '1': equivalent, floorMod is called only with b = 3: m != 1 differs from m != 0 only for m in {0, 1}, where the sign test is false anyway; m < 1 and m <= 0 equal m < 0 for m != 0; and b < 1, b <= 0 are false like b < 0.
- classified survivor humanize/py.go:639 '<' -> '<=': equivalent, floorMod is called only with b = 3: m != 1 differs from m != 0 only for m in {0, 1}, where the sign test is false anyway; m < 1 and m <= 0 equal m < 0 for m != 0; and b < 1, b <= 0 are false like b < 0.
- classified survivor humanize/py.go:639 '0' -> '1': equivalent, floorMod is called only with b = 3: m != 1 differs from m != 0 only for m in {0, 1}, where the sign test is false anyway; m < 1 and m <= 0 equal m < 0 for m != 0; and b < 1, b <= 0 are false like b < 0.
- classified survivor humanize/strformat.go:23 '48' -> '47': unreachable, Differs only for lengths from 2**47 to 2**48, where the port answers unsupported; a tape call the port answers unsupported never matches on the unchanged port, so no tape can tell.
- classified survivor humanize/strformat.go:26 '>' -> '>=': unreachable, Moves the 2**30-character limit; a call near it needs a result of about 2**29 to 2**31 characters, which no tape can hold.
- classified survivor humanize/strformat.go:26 '1' -> '2': unreachable, Moves the 2**30-character limit; a call near it needs a result of about 2**29 to 2**31 characters, which no tape can hold.
- classified survivor humanize/strformat.go:26 '30' -> '31': unreachable, Moves the 2**30-character limit; a call near it needs a result of about 2**29 to 2**31 characters, which no tape can hold.
- classified survivor humanize/strformat.go:26 '30' -> '29': unreachable, Moves the 2**30-character limit; a call near it needs a result of about 2**29 to 2**31 characters, which no tape can hold.
- classified survivor humanize/strformat.go:86 '>=' -> '>': equivalent, With '{' at the end the mutant falls into the loop, which raises ValueError ('expected }') at once, as the original raises ValueError here.
- classified survivor humanize/strformat.go:117 '>=' -> '>': equivalent, With '!' at the end the next check (i >= n after i++) raises ValueError, as the original does here.
- classified survivor humanize/strformat.go:157 'false' -> 'true': equivalent, A field name holding '[' always raises at the '[' in fieldAccess (TypeError: numbers are not subscriptable, or ValueError for an empty key) before the rest is read, so where the name ends after ']' changes nothing.
- classified survivor humanize/strformat.go:168 '+' -> '-': unreachable, fieldEnd has already refused a '!' with no conversion character after it, so k+1 < len(field) always holds here.
- classified survivor humanize/strformat.go:168 '1' -> '0': unreachable, fieldEnd has already refused a '!' with no conversion character after it, so k+1 < len(field) always holds here.
- classified survivor humanize/strformat.go:168 '>=' -> '>': unreachable, fieldEnd has already refused a '!' with no conversion character after it, so k+1 < len(field) always holds here.
- classified survivor humanize/strformat.go:172 '2' -> '3': equivalent, When k+2 is the last index the character there is ':' (fieldEnd checked it) and field[k+3:] is empty, the spec both versions end with.
- classified survivor humanize/strformat.go:238 '0' -> '1': equivalent, The number is ignored when the second result is false.
- classified survivor humanize/strformat.go:266 '<' -> '<=': equivalent, rest starts with '[', so a ']' is found at index 1 or later, never 0.
- classified survivor humanize/strformat.go:266 '0' -> '1': equivalent, rest starts with '[', so a ']' is found at index 1 or later, never 0.
- timed-out mutants count as neither killed nor survived

### static

Bar: Zero findings at the strict setting on the port, or each one suppressed with a reason; every tool ran.

- 0 open finding(s) of 0. Tools: go vet go version go1.27.1 darwin/arm64, staticcheck staticcheck 2026.2.2 (0.8.2). Detail: qa/white/static.json.

### matrix

Bar: each function has at least the cases its risk level requires (low 5, medium 20, high 50), and every one of them matches.

- humanize:ordinal risk 2x2=4 medium: needs 20, has 3725, 3725 match
- humanize:intcomma risk 3x3=9 high: needs 50, has 3854, 3854 match
- humanize:intword risk 3x3=9 high: needs 50, has 4057, 4057 match
- humanize:apnumber risk 1x2=2 low: needs 5, has 3513, 3513 match
- humanize:fractional risk 3x2=6 high: needs 50, has 3605, 3605 match
- humanize:scientific risk 2x2=4 medium: needs 20, has 3820, 3820 match
- humanize:clamp risk 3x2=6 high: needs 50, has 17918, 17918 match
- humanize:metric risk 3x3=9 high: needs 50, has 5810, 5810 match
- humanize:naturalsize risk 3x3=9 high: needs 50, has 5058, 5058 match
- humanize:natural_list risk 1x2=2 low: needs 5, has 3506, 3506 match

### regression

Bar: the impacted functions' calls replay first, then every tape replays, and every call matches.
Tape: `shadow/qa/*.jsonl`. Side: both.

- since v0.1.0: 61 file(s) changed
- impacted: humanize:ordinal, humanize:intcomma, humanize:intword, humanize:apnumber, humanize:fractional, humanize:scientific, humanize:clamp, humanize:metric, humanize:naturalsize, humanize:natural_list
- impacted first: 144076 of 144076 call(s) match
- then everything: 144143 of 144143 call(s) on 17 tape(s) match

### pattern

Bar: every generated case runs on the original and the port gives the same answer.
Tape: `shadow/qa/pattern.jsonl`. Side: both.

- float from LOG.md: "fix anything). The counts below are exact; the replay's headline rounds to one decimal"
- unicode from LOG.md: '| 4 | 475 of 475 | 4,000 of 4,000 | 18,489 of 18,505 | 16 calls with characters Unicode added after 15.0 (Garay and outl'

### oat

Bar: every generated case runs on the original, meets any outcome the spec states, and the port gives the same answer.
Tape: `shadow/qa/oat.jsonl`. Side: both.

- humanize:ordinal: L9, 9 runs for levels [3, 3]
- humanize:intcomma: L9, 9 runs for levels [3, 3]
- humanize:intword: L9, 9 runs for levels [3, 3]
- humanize:apnumber: no standard array fits 1 factor(s) with levels [3] (needs 2 to 15 factors of at most 3 levels)
- humanize:fractional: no standard array fits 1 factor(s) with levels [3] (needs 2 to 15 factors of at most 3 levels)
- humanize:scientific: L9, 9 runs for levels [3, 3]
- humanize:clamp: L18, 18 runs for levels [3, 3, 3, 2, 1, 1]
- humanize:metric: L9, 9 runs for levels [3, 3, 3]
- humanize:naturalsize: L9, 9 runs for levels [3, 3, 3, 3]
- humanize:natural_list: no standard array fits 1 factor(s) with levels [3] (needs 2 to 15 factors of at most 3 levels)

### artifact

Bar: the release artifact builds, installs in a fresh environment, and the installed copy passes every tape and README example.
Tape: `shadow/qa/*.jsonl`. Side: artifact.

- build: Go module zip from the files git tracks
- prepare: go build -o adapter ./cmd/adapter -> exit 0
- tapes on the installed copy: 144143 of 144143 call(s) match
- go test -run ^Example in the module zip -> exit 0
- README examples: 1 of 1 pass

### security

Bar: no known vulnerable dependency, no input taking over 1 s on a 100 KB adversarial string, no crash or hang on a 10 MB input within the time and memory limits, no secret or stray file in the package.

- govulncheck ./... -> exit 0
- humanize:ordinal value at about 10 MB: answered in 0.0s, peak 5 MiB
- humanize:ordinal gender at about 10 MB: answered in 0.4s, peak 57 MiB
- humanize:intcomma value at about 10 MB: answered in 0.0s, peak 5 MiB
- humanize:intcomma ndigits at about 10 MB: answered in 0.0s, peak 5 MiB
- humanize:intword value at about 10 MB: answered in 0.0s, peak 5 MiB
- humanize:intword format at about 10 MB: answered in 1.3s, peak 106 MiB
- humanize:apnumber value at about 10 MB: answered in 0.0s, peak 5 MiB
- humanize:scientific precision at about 10 MB: answered in 0.0s, peak 5 MiB
- humanize:clamp format at about 10 MB: answered in 0.7s, peak 98 MiB
- humanize:clamp floor_token at about 10 MB: answered in 0.4s, peak 53 MiB
- humanize:clamp ceil_token at about 10 MB: answered in 0.4s, peak 61 MiB
- humanize:metric unit at about 10 MB: answered in 0.6s, peak 72 MiB
- humanize:metric precision at about 10 MB: answered in 0.0s, peak 5 MiB
- humanize:naturalsize value at about 10 MB: answered in 0.0s, peak 5 MiB
- humanize:naturalsize format at about 10 MB: answered in 0.7s, peak 105 MiB
- humanize:natural_list items at about 10 MB: answered in 7.7s, peak 421 MiB
- backtracking probe: 56 of 56 adversarial 100 KB input(s) answered within 1s
- scanned github.com_Pushkal-Gupta_pgchangeling-humanize-go@v0.0.0-qa.zip: no secrets or stray files

## Tools

- coverage: 7.18.0
- coverage.py: 7.18.0
- git: git version 2.50.1 (Apple Git-155)
- go: go version go1.27.1 darwin/arm64
- go vet: go version go1.27.1 darwin/arm64
- govulncheck: Go: go1.27.1
- pgchangeling: 0.3.0
- pydantic: 2.14.4
- python: 3.12.3
- staticcheck: staticcheck 2026.2.2 (0.8.2)
- uv: uv 0.13.6 (329bf9448 2026-10-26 aarch64-apple-darwin)
