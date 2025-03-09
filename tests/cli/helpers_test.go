package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

// north is the quarter section machine the examples start from.
const north = `{
  "name": "North quarter",
  "units": "us",
  "spans": [
    {"count": 5, "length": "180 ft", "pipe": "6 5/8", "spacing": "114 in"},
    {"count": 2, "length": "180 ft", "pipe": "6", "spacing": "114 in"}
  ],
  "overhang": {"length": "82 ft", "pipe": "4 1/2", "spacing": "57 in"},
  "flow": "800 gpm",
  "endPressure": "25 psi",
  "regulator": "15 psi",
  "drop": "8 ft"
}`

type result struct {
	code     int
	out, err string
}

func run(args ...string) result {
	return runWith("", args...)
}

func runWith(stdin string, args ...string) result {
	var out, errb bytes.Buffer
	code := cli.Run(args, strings.NewReader(stdin), &out, &errb)
	return result{code, out.String(), errb.String()}
}

// machineFile writes a machine file into a fresh directory and returns its path.
func machineFile(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "machine.json")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// with changes one key of the north machine.
func with(key, value string) string {
	i := strings.Index(north, `"`+key+`"`)
	if i < 0 {
		return strings.Replace(north, `"name"`, `"`+key+`": `+value+`, "name"`, 1)
	}
	end := strings.Index(north[i:], "\n")
	line := north[i : i+end]
	comma := ""
	if strings.HasSuffix(line, ",") {
		comma = ","
	}
	return strings.Replace(north, line, `"`+key+`": `+value+comma, 1)
}
