"""Time 100,000 calls each of humanize.intcomma, intword and naturalsize in Python.

The inputs are the 1,000 integers in bench/inputs.json, cycled. Best of five runs.

    python bench/bench.py
"""

from __future__ import annotations

import json
import pathlib
import platform
import time

import humanize

N = 100_000
INPUTS = json.loads((pathlib.Path(__file__).parent / "inputs.json").read_text())


def best(fn) -> float:
    xs = (INPUTS * (N // len(INPUTS) + 1))[:N]
    runs = []
    for _ in range(5):
        t = time.perf_counter()
        for x in xs:
            fn(x)
        runs.append(time.perf_counter() - t)
    return min(runs)


if __name__ == "__main__":
    print(f"Python {platform.python_version()}, humanize {humanize.__version__}")
    for name in ("intcomma", "intword", "naturalsize"):
        print(f"{name:12s} {best(getattr(humanize, name)) * 1000:8.1f} ms for {N:,} calls")
