// Command adapter is the JSON-lines program the PGchangeling replay talks to: one request
// per line on stdin, {"fn", "args", "kwargs"}, one answer per line on stdout:
// {"result": ...}, {"error": "<Python exception type>"} or {"unsupported": true}.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"os"

	"github.com/Pushkal-Gupta/pgchangeling-humanize-go/humanize"
	"github.com/Pushkal-Gupta/pgchangeling-humanize-go/oracle"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriter(os.Stdout)
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	for {
		line, err := in.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			_ = enc.Encode(answer(line))
			_ = out.Flush()
		}
		if err != nil {
			return
		}
	}
}

func answer(line []byte) map[string]any {
	req, err := humanize.ParseJSON(bytes.NewReader(line))
	d, ok := req.(*humanize.Dict)
	if err != nil || !ok {
		return map[string]any{"unsupported": true}
	}
	var fn string
	var args []humanize.Value
	var kwargs *humanize.Dict
	for i, k := range d.Keys {
		switch k {
		case "fn":
			fn, _ = d.Vals[i].(string)
		case "args":
			args, _ = d.Vals[i].([]humanize.Value)
		case "kwargs":
			kwargs, _ = d.Vals[i].(*humanize.Dict)
		}
	}
	res, err := oracle.Call(fn, args, kwargs) // humanize.Call, and the names of qa/oracle/
	var pe *humanize.PyError
	switch {
	case errors.As(err, &pe):
		return map[string]any{"error": pe.Type}
	case err != nil:
		return map[string]any{"unsupported": true}
	}
	return map[string]any{"result": res}
}
