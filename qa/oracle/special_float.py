"""Oracle wrapper: NaN and infinite floats as arguments.

JSON cannot carry a NaN or an infinite float, so a tape call names the arguments that
are such floats and gives each as the text "nan", "inf" or "-inf". special_float:<fn>
(convert, *args, **kwargs) turns every argument named in convert (a position in args,
counted from 0, or a keyword) into float(text) and calls humanize.<fn> with the rest
unchanged; the answer, or the exception, is humanize's own. The port's adapter answers
the same names the same way (oracle/oracle.go).
"""

import importlib


def _call(name, convert, args, kwargs):
    args, kwargs = list(args), dict(kwargs)
    for key in convert:
        if isinstance(key, int):
            args[key] = float(args[key])
        else:
            kwargs[key] = float(kwargs[key])
    return getattr(importlib.import_module("humanize"), name)(*args, **kwargs)


# One wrapper per humanize function a tape calls through this oracle.
for _name in ("apnumber", "clamp", "fractional", "intcomma", "intword", "metric",
              "natural_list", "naturalsize", "ordinal", "scientific"):
    globals()[_name] = (lambda name: lambda convert, *args, **kwargs:
                        _call(name, convert, args, kwargs))(_name)
    globals()[_name].__name__ = _name
