"""Oracle wrapper: ints of more than 4,300 digits as arguments.

The recorder cannot write such an int (Python's default limit on int-to-text conversion
refuses it), so a tape call names the arguments that are such ints and gives each as its
decimal text. big_int:<fn>(convert, *args, **kwargs) turns every argument named in convert
(a position in args, counted from 0, or a keyword) into int(text), with the limit lifted
for that conversion only, and calls humanize.<fn> under the default limit, which humanize's
own answer depends on. The answer, or the exception, is humanize's own. The port's adapter
answers the same names the same way (oracle/oracle.go).
"""

import importlib
import sys


def _int(text):
    limit = sys.get_int_max_str_digits()
    sys.set_int_max_str_digits(0)
    try:
        return int(text)
    finally:
        sys.set_int_max_str_digits(limit)


def _call(name, convert, args, kwargs):
    args, kwargs = list(args), dict(kwargs)
    for key in convert:
        if isinstance(key, int):
            args[key] = _int(args[key])
        else:
            kwargs[key] = _int(kwargs[key])
    return getattr(importlib.import_module("humanize"), name)(*args, **kwargs)


# One wrapper per humanize function a tape calls through this oracle.
for _name in ("apnumber", "clamp", "fractional", "intcomma", "intword", "metric",
              "natural_list", "naturalsize", "ordinal", "scientific"):
    globals()[_name] = (lambda name: lambda convert, *args, **kwargs:
                        _call(name, convert, args, kwargs))(_name)
    globals()[_name].__name__ = _name
