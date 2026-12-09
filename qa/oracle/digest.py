"""Oracle wrapper: answers too long for a tape.

digest:<fn>(*args, **kwargs) calls humanize.<fn> unchanged and records, instead of a str
answer, "<length> <sha256>": its length in characters and the SHA-256 of its UTF-8 bytes,
in hex. None and exceptions pass through unchanged. The port's adapter answers the same
names by computing the same over the port's answer (oracle/oracle.go).
"""

import hashlib
import importlib


def _call(name, args, kwargs):
    result = getattr(importlib.import_module("humanize"), name)(*args, **kwargs)
    if not isinstance(result, str):
        return result
    data = result.encode("utf-8", "surrogatepass")
    return f"{len(result)} {hashlib.sha256(data).hexdigest()}"


# One wrapper per humanize function a tape calls through this oracle.
for _name in ("clamp", "intword", "metric", "naturalsize", "scientific"):
    globals()[_name] = (lambda name: lambda *args, **kwargs: _call(name, args, kwargs))(_name)
    globals()[_name].__name__ = _name
