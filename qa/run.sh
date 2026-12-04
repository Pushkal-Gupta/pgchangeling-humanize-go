#!/bin/sh
# Run every release-testing technique for the port and check the gate, with the
# pgchangeling qa engine (PGCHANGELING: its checkout, default the one next to this
# repository). The original, humanize 4.17.0, runs on Python 3.12.3, the Python the tapes
# and humanize/unicode_tables.go come from; it is installed into qa/work/orig.
#
#   qa/run.sh
#
# govulncheck and staticcheck are looked up in $(go env GOPATH)/bin; the run used
# staticcheck 2026.2.2 and govulncheck v1.10.0.
set -eu
cd "$(dirname "$0")/.."
harness="${PGCHANGELING:-$PWD/../pgchangeling}"
py="${PYTHON312:-python3.12}"
[ -d qa/work/orig/humanize ] || uv pip install -q --python "$py" --target qa/work/orig \
    --no-deps humanize==4.17.0
go build -o adapter ./cmd/adapter
PATH="$(go env GOPATH)/bin:$PATH"
export PATH
qa() {
    uv run -q --no-project --python "$py" --with-editable "$harness" --with coverage==7.18.0 \
        python -c 'import sys; from pgchangeling.cli import main; sys.argv[0] = "pgchangeling"; sys.exit(main())' qa "$@"
}
qa run -j 10 --fuzz-cases 1000
qa check
