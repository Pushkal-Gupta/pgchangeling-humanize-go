package humanize

// CPython's math.log, math.log10 and float ** call the platform C library. Go's math
// package computes these differently (math.Log10(1000) is not exactly 3 on every
// platform), and the ported functions take floor() of the result, so a last-bit
// difference changes the answer. The port calls the same C functions through cgo.

/*
#cgo LDFLAGS: -lm
#include <math.h>
*/
import "C"

func cLog(x float64) float64    { return float64(C.log(C.double(x))) }
func cLog10(x float64) float64  { return float64(C.log10(C.double(x))) }
func cPow(x, y float64) float64 { return float64(C.pow(C.double(x), C.double(y))) }
