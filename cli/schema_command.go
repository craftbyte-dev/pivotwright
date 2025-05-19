package cli

import "github.com/craftbyte-dev/pivotwright/config"

func init() {
	register("schema", command{
		summary: "a JSON Schema for the machine file, for an editor to check it with",
		usage:   "pivotwright schema [--out FILE]",
		run:     runSchema,
	})
}

func runSchema(e env, args []string) error {
	fs := flags("schema")
	out := fs.String("out", "", "write the schema to this file rather than to the screen")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) > 0 {
		return usagef("schema takes no files")
	}
	if *out == "" {
		return writeJSON(e, config.Schema())
	}
	var b jsonBuffer
	if err := writeJSON(env{stdout: &b}, config.Schema()); err != nil {
		return err
	}
	return writeOut(e, *out, b.String())
}

// jsonBuffer collects what writeJSON writes.
type jsonBuffer struct{ data []byte }

func (b *jsonBuffer) Write(p []byte) (int, error) { b.data = append(b.data, p...); return len(p), nil }
func (b *jsonBuffer) String() string              { return string(b.data) }
