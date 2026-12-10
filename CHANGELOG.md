# Changelog

## v0.2.2

No change to the port's code or answers; documentation and survivor reasons only.

- **README.** The call total counted 43,315 calls; the seven tapes hold 43,739. The
  functions not ported (the `humanize.time` functions and the locale functions) are now
  named, with the API coverage line, and the reason given for leaving out the time
  functions is corrected: `naturaldelta`, `naturaltime` and `precisedelta` also take a
  number of seconds, which a tape could carry.
- **Survivor reasons.** A blind review of all 290 mutation survivors
  (`pgchangeling review`) refuted 6 equivalence claims: `go test` fails on each. Two fail
  unit tests (`humanize/call.go` lines 112 and 157) and four are refused by the vet checks
  `go test` runs (`humanize/printf.go` lines 190 and 269). Their reasons in
  `shadow/verification.json` now say so, and the reviewed score is 98.1% (95.5% without
  the slow tape), down from 98.6%.

## v0.2.1

- **MemoryError by bytes, not characters.** CPython stores a string with 1, 2 or 4 bytes
  per character, as its widest character needs (the text already written ahead of a
  field counts; a bool field is formatted on its own), and a request of 2\*\*47 bytes or
  more fails at once on the recording machine. The port raised MemoryError only from
  2\*\*48 characters and answered unsupported below, so a width of 2\*\*47 with a
  one-byte fill, 2\*\*46 with a two-byte fill or 2\*\*45 with a four-byte one did not
  match. Found by mutation testing; cases in `humanize/qa_test.go`.
- **float() of more than 10\*\*9 digits.** CPython's float() refuses a string with more
  than 10\*\*9 significant digits, or more than 10\*\*9 digits after the point, with
  ValueError; the port parsed it. `naturalsize()` meets it when its printf format asks
  for 2\*\*30 decimals. Found with the oracle tape below; a case in `humanize/qa_test.go`.
- `shadow/oracle.jsonl` (219 calls) and `shadow/slow/digest.jsonl` (22 calls), both from
  `fuzz/oracle_tape.py`: calls through the release-testing oracles in `qa/oracle/`, which
  carry NaN and infinite floats, ints of more than 4,300 digits and answers of 2\*\*29
  characters or more across a tape. Package `oracle` answers the oracles' names for the
  adapter and `go test`. `go test -short` skips the slow tape.
- `shadow/kill.jsonl` (183 calls, `fuzz/kill_tape.py`): calls recorded from the original
  that kill mutants the other shadow tapes miss. Every surviving mutant is listed in
  `shadow/verification.json` with the reason no tape can tell it apart.

## v0.2.0

- **The module moved.** Its path is now `github.com/Pushkal-Gupta/pgchangeling-humanize-go`;
  up to v0.1.0 it was `github.com/Pushkal-Gupta/shapeshift-humanize-go`. Change the import
  to `github.com/Pushkal-Gupta/pgchangeling-humanize-go/humanize` and run
  `go get github.com/Pushkal-Gupta/pgchangeling-humanize-go@v0.2.0`. The old path stays at
  v0.1.0 and gets no new versions.
- Release testing (`qa/run.sh`, all 24 techniques of `pgchangeling qa`; report in
  `qa/REPORT.md`) found calls where the port differed from humanize 4.17.0, now fixed, each
  with a case in `humanize/qa_test.go`: a number as `intword()`'s or `naturalsize()`'s
  `format` (Python's float modulo; the port answered unsupported); precisions above
  INT_MAX and widths above 2\*\*63-1 (ValueError; the port hung or overflowed); widths of
  2\*\*48 and more (MemoryError; the adapter crashed); `str.format` field numbers in any
  Unicode digits and above 2\*\*63-1, and a `{` inside a field name or brackets; and
  `natural_list()` of millions of items, which took quadratic time.
- Proof: `shadow/verification.json` records each tape's hash and counts, branch coverage of
  the original, the mutation score with the survivors reviewed, and the faults put in on
  purpose. `./verify.sh` builds the port, replays every tape and checks the hashes, and
  `go test` now fails when a tape no longer matches its recorded hash.
- The edge tape has 353 more calls (18,858 in all), recorded from the original after the
  mutation check showed what the tapes were missing. Its first 18,505 lines are unchanged.

## v0.1.0

- First release, as `github.com/Pushkal-Gupta/shapeshift-humanize-go`.
