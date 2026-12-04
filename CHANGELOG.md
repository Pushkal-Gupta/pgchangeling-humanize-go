# Changelog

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
