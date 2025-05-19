package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/craftbyte-dev/pivotwright/cli"
)

// undeclared walks a document beside its schema and lists every key the schema does
// not declare at that place.
func undeclared(path string, doc any, schema map[string]any) []string {
	var out []string
	switch v := doc.(type) {
	case map[string]any:
		if alts, ok := schema["oneOf"].([]any); ok {
			for _, a := range alts {
				if m := a.(map[string]any); m["type"] == "object" {
					schema = m
				}
			}
		}
		props, _ := schema["properties"].(map[string]any)
		for k, sub := range v {
			s, ok := props[k].(map[string]any)
			if !ok {
				out = append(out, path+"."+k)
				continue
			}
			out = append(out, undeclared(path+"."+k, sub, s)...)
		}
	case []any:
		items, _ := schema["items"].(map[string]any)
		for _, sub := range v {
			out = append(out, undeclared(path+"[]", sub, items)...)
		}
	}
	return out
}

func TestSchemaCoversTheExamples(t *testing.T) {
	r := run("schema")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	var schema map[string]any
	if err := json.Unmarshal([]byte(r.out), &schema); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join("..", "..", "examples", "*.json"))
	if len(files) < 3 {
		t.Fatalf("%d examples", len(files))
	}
	for _, f := range files {
		data, _ := os.ReadFile(f)
		var doc any
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		if bad := undeclared(filepath.Base(f), doc, schema); len(bad) > 0 {
			t.Errorf("not in the schema: %v", bad)
		}
	}
	// and the keys a planted mistake would use are caught by the walk
	var bad any
	_ = json.Unmarshal([]byte(`{"spans": [{"lenght": "1 m"}]}`), &bad)
	if got := undeclared("probe", bad, schema); len(got) != 1 || got[0] != "probe.spans[].lenght" {
		t.Errorf("the walk found %v in a misspelt file", got)
	}
}

func TestSchemaToAFile(t *testing.T) {
	out := filepath.Join(t.TempDir(), "machine.schema.json")
	if r := run("schema", "--out", out); r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	data, _ := os.ReadFile(out)
	if !json.Valid(data) {
		t.Error("not JSON")
	}
	if r := run("schema", "extra.json"); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
}
