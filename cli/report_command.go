package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/craftbyte-dev/pivotwright/config"
	"github.com/craftbyte-dev/pivotwright/version"
)

func init() {
	register("report", command{
		summary: "a design report in Markdown, every check the file allows",
		usage:   "pivotwright report [--depth D] [--out FILE] [--units metric|us] <machine.json>",
		run:     runReport,
	})
}

// section is one part of a report: a heading and the command whose output it holds.
type section struct {
	title string
	cmd   string
	args  []string
	when  func(f config.File) bool
}

func always(config.File) bool { return true }

func sections(depth string) []section {
	return []section{
		{"The machine", "info", nil, always},
		{"Sprinkler package", "package", nil, always},
		{"Pressure along the lateral", "pressure", nil, always},
		{"Timer chart", "depth", nil, func(f config.File) bool { return f.Speed > 0 }},
		{"Predicted uniformity", "uniformity", nil, always},
		{"Runoff", "runoff", []string{"--depth", depth}, func(f config.File) bool { return f.Landing.HasSoil }},
		{"The field", "field", nil, func(f config.File) bool { return f.Field.Given }},
		{"Towers", "towers", nil, always},
		{"Pump", "pump", nil, func(f config.File) bool { return f.Supply.Given }},
	}
}

func runReport(e env, args []string) error {
	fs := flags("report")
	override := unitsFlag(fs)
	depth := fs.String("depth", "", "the depth a turn puts on for the runoff check; the season's, or 1 in")
	out := fs.String("out", "", "write the report to this file rather than to the screen")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	f, d, err := load(path, *override)
	if err != nil {
		return err
	}
	if *depth == "" {
		*depth = "1 in"
		if f.Season.Given {
			*depth = d.depth(f.Season.Depth)
		}
	}
	var b bytes.Buffer
	name := f.Name
	if name == "" {
		name = "Machine report"
	}
	fmt.Fprintf(&b, "# %s\n\n", name)
	fmt.Fprintf(&b, "Worked out by pivotwright %s on %s.\n", version.Number, time.Now().UTC().Format("2 January 2006"))
	findings := []string{}
	for _, s := range sections(*depth) {
		if !s.when(f) {
			continue
		}
		var buf bytes.Buffer
		sub := env{stdin: e.stdin, stdout: &buf, stderr: io.Discard}
		argv := append(append([]string{}, s.args...), path)
		if *override != "" {
			argv = append([]string{"--units", *override}, argv...)
		}
		err := commands[s.cmd].run(sub, argv)
		switch {
		case errors.Is(err, errFindings):
			findings = append(findings, s.title)
		case err != nil:
			return fmt.Errorf("%s: %w", strings.ToLower(s.title), err)
		}
		fmt.Fprintf(&b, "\n## %s\n\n```\n%s```\n", s.title, buf.String())
	}
	if len(findings) > 0 {
		fmt.Fprintf(&b, "\n## Findings\n\n")
		for _, t := range findings {
			fmt.Fprintf(&b, "- %s: see above\n", t)
		}
	}
	if err := writeOut(e, *out, b.String()); err != nil {
		return err
	}
	if len(findings) > 0 {
		return errFindings
	}
	return nil
}
