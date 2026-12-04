# Contributing

This repository is a Go port of the number, file size and list functions of the Python
package humanize 4.17.0, proved by replaying calls recorded from the original. It is a
worked example of [PGchangeling](https://github.com/Pushkal-Gupta/pgchangeling), the
replay tool used by [pgremlin](https://pgremlin.com).
Fixes, new recorded cases and clearer documentation are all welcome.

## Set up

You need Go 1.22 or later and a C compiler (the port calls the C library's `log`, `log10`
and `pow` through cgo).

```sh
git clone https://github.com/<you>/pgchangeling-humanize-go
cd pgchangeling-humanize-go
```

## Run the tests and linters

```sh
go test ./...
gofmt -l .
go vet ./...
```

`go test ./...` replays every tape in `shadow/` and checks each tape's hash against
`shadow/verification.json`, without needing PGchangeling. `gofmt -l .` must
print nothing. `./verify.sh` runs all of these and builds the adapter.

## Replay the recorded calls

Each line of a tape in `shadow/` is one call to the original Python library with its
arguments and its result, or the name of the exception it raised. To replay them on the
port with PGchangeling, which also groups the calls that differ, run from the
repository root:

```sh
pip install pgchangeling
go build -o adapter ./cmd/adapter
pgchangeling replay shadow/suite.jsonl -- ./adapter
pgchangeling replay shadow/random.jsonl -- ./adapter
pgchangeling replay shadow/edge.jsonl -- ./adapter
pgchangeling replay shadow/holdout.jsonl -- ./adapter
```

Add `--out report.json` for the full list of calls that differ.

## What a change must keep

| Tape | Calls that must match |
|---|---|
| `shadow/suite.jsonl` | 475 of 475 |
| `shadow/random.jsonl` | 4,000 of 4,000 |
| `shadow/edge.jsonl` | 18,858 of 18,858 |
| `shadow/holdout.jsonl` | 19,982 of 19,982 |

Every tape matches in full today, and a change must keep it that way. The tapes were
recorded on macOS; the C math functions of another C library may round differently, so if
`go test` reports a difference on another platform, say so in the issue rather than
changing the port to fit. A pull request that lowers a count is not ready, even if its own
tests pass. Never edit a tape to make it match: the tapes are the record of what the
original did. A new case belongs on a new tape recorded from the original (see the
README), not typed by hand.

## How to work on an issue

1. Pick an issue (the
   [good first issues](https://github.com/Pushkal-Gupta/pgchangeling-humanize-go/issues?q=is%3Aopen+label%3A%22good+first+issue%22)
   are the place to start) and comment on it to say you are taking it. If someone has
   already claimed it, or a pull request for it is open, pick another one. For anything
   larger than a small fix, open an issue first so the approach can be agreed.
2. Make a branch from an up-to-date `main`, for example `git switch -c fix-42` for
   issue 42.
3. Write the test first: a unit test that fails on `main`, or a call the replay shows
   differing. Watch it fail.
4. Fix the port, then run the tests, the linters and every replay above.
5. Open a pull request against `main` here. Put `Closes #N` in the description, paste the
   replay summaries, and fill in the checklist.

Keep each pull request to one issue: no unrelated renames, reformatting or extra fixes.

## Commit email

GitHub credits a commit to you only when its email belongs to your account. If you do not
want to publish your own address, use the noreply address shown at
<https://github.com/settings/emails>:

```sh
git config user.email "<id>+<username>@users.noreply.github.com"
```

## Trying pgremlin here

pgremlin is the bot of [PGoblin](https://pgremlin.com). It reads an issue, writes a test
that fails, fixes the code, and opens a draft pull request in your own fork, never here.

```sh
curl -fsSL https://pgremlin.com/install.sh | sh
goblin init
goblin app-create
goblin learn Pushkal-Gupta/pgchangeling-humanize-go
goblin fix Pushkal-Gupta/pgchangeling-humanize-go#N
```

Run these with your fork cloned under `~/Desktop` and an `upstream` remote pointing here;
`goblin init` finds the clone there (pass `--scan <folder>` if it is elsewhere).
`goblin app-create` makes your own bot, which can write only to your forks, and
`goblin learn` drafts the policy pack that tells PGoblin how to build and test this
repository; read the draft before the first run. pgremlin leaves claimed issues alone, so
claim the issue in a comment first, as a person would. If you then want the change merged
here, open the pull request yourself and disclose the AI use.

## AI use and conduct

AI-assisted contributions are welcome; [AGENTS.md](AGENTS.md) has the policy. Everyone
taking part follows the [code of conduct](CODE_OF_CONDUCT.md). Report security problems
as [SECURITY.md](SECURITY.md) describes.
