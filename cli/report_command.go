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
		usage:   "pivotwright report [--depth D] [--only info,package,...] [--out FILE] [--units metric|us] <machine.json>",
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
		{"Regulator settings", "regulators", nil, func(f config.File) bool { return f.Spec.Regulator > 0 }},
		{"Sensitivity", "sensitivity", nil, always},
		{"Slips", "lint", nil, always},
	}
}

func runReport(e env, args []string) error {
	fs := flags("report")
	override := unitsFlag(fs)
	depth := fs.String("depth", "", "the depth a turn puts on for the runoff check; the season's, or 1 in")
	out := fs.String("out", "", "write the report to this file rather than to the screen")
	only := fs.String("only", "", "the sections to include, by command name, comma separated")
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
	if sum, err := summarise(path, f); err == nil {
		fmt.Fprintf(&b, "\n| | |\n|---|---|\n")
		for _, row := range [][2]string{
			{"length", d.length(sum.length)},
			{"watered", d.area(sum.area)},
			{"flow", d.flow(sum.flow) + ", " + d.capacity(sum.flow/sum.area)},
			{"pivot pressure", d.pressure(sum.inlet) + " for " + d.pressure(sum.end) + " at the end"},
			{"nozzles", fmt.Sprintf("%d, %s to %s, %d plugged", sum.nozzles, sum.smallest, sum.largest, sum.plugged)},
			{"predicted CU", number(sum.cu, 1) + "%"},
			{"peak rate at the end", d.rate(sum.peak)},
		} {
			fmt.Fprintf(&b, "| %s | %s |\n", row[0], row[1])
		}
	}
	want := map[string]bool{}
	for _, name := range strings.Split(*only, ",") {
		if name = strings.TrimSpace(name); name != "" {
			want[name] = true
		}
	}
	all := sections(*depth)
	for name := range want {
		known := false
		for _, s := range all {
			known = known || s.cmd == name
		}
		if !known {
			return usagef("--only: no section %q", name)
		}
	}
	findings := []string{}
	for _, s := range all {
		if !s.when(f) || len(want) > 0 && !want[s.cmd] {
			continue
		}
		var buf bytes.Buffer
		sub := env{stdin: e.stdin, stdout: &buf, stderr: io.Discard}
		argv := append(append([]string{}, s.args...), path)
		if *override != "" && s.cmd != "lint" {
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
