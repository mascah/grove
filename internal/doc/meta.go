package doc

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// read reads d's .grove.yaml into d.Meta and returns the line of each field
// it set.
func (d *Document) read(fsys fs.FS, required []string, optional ...string) (map[string]int, error) {
	b, err := fs.ReadFile(fsys, d.Dir+"/.grove.yaml")
	if err != nil {
		return nil, err
	}
	return d.parse(d.Dir+"/.grove.yaml", b, required, optional), nil
}

// parse reads the YAML mapping src of file into d.Meta, reporting every
// field of required that is missing or empty, and every field that is
// neither required nor optional, and returns the line of each field it set.
// Every field is a scalar but depends_on and changes, lists of change IDs,
// requests, a list of strings, and unattended, a boolean.
func (d *Document) parse(file string, src []byte, required, optional []string) map[string]int {
	var root yaml.Node
	if err := yaml.NewDecoder(bytes.NewReader(src)).Decode(&root); err != nil && !errors.Is(err, io.EOF) {
		line, msg := 0, strings.TrimPrefix(err.Error(), "yaml: ")
		if m := yamlErrorLine.FindStringSubmatch(err.Error()); m != nil {
			line, _ = strconv.Atoi(m[1])
			msg = m[2]
		}
		d.report(file, line, "invalid YAML: "+msg)
		return nil
	}
	values, lines, lists := map[string]string{}, map[string]int{}, map[string][]string{}
	unattended := false
	if len(root.Content) > 0 {
		n := root.Content[0]
		if n.Kind != yaml.MappingNode {
			d.report(file, n.Line, "expected a YAML mapping of fields")
			return nil
		}
		for i := 0; i+1 < len(n.Content); i += 2 {
			key, value := n.Content[i], n.Content[i+1]
			switch first, seen := lines[key.Value]; {
			case seen:
				d.report(file, key.Line, fmt.Sprintf("duplicate key %q; first set on line %d", key.Value, first))
			case !slices.Contains(required, key.Value) && !slices.Contains(optional, key.Value):
				all := slices.Concat(required, optional)
				d.report(file, key.Line, fmt.Sprintf("unknown field %q; this file takes %s and %s", key.Value, strings.Join(all[:len(all)-1], ", "), all[len(all)-1]))
			case key.Value == "depends_on" || key.Value == "changes":
				var ids []string
				if value.Decode(&ids) != nil || len(ids) == 0 || slices.Contains(ids, "") {
					d.report(file, key.Line, key.Value+": expected a list of change IDs, such as [261015-k3m9q]")
				} else {
					lists[key.Value], lines[key.Value] = ids, key.Line
				}
			case key.Value == "requests":
				var requests []string
				if value.Kind != yaml.SequenceNode || value.Decode(&requests) != nil || slices.Contains(requests, "") {
					d.report(file, key.Line, "requests: expected a list of requests, such as [https://github.com/acme/ledger/issues/7]")
				} else {
					lists[key.Value], lines[key.Value] = requests, key.Line
				}
			case key.Value == "unattended":
				if value.Decode(&unattended) != nil {
					d.report(file, key.Line, "unattended: expected true or false")
				} else {
					lines[key.Value] = key.Line
				}
			case value.Kind != yaml.ScalarNode || strings.TrimSpace(value.Value) == "":
				d.report(file, key.Line, key.Value+": expected a non-empty value")
			default:
				values[key.Value], lines[key.Value] = value.Value, key.Line
			}
		}
	}
	for _, key := range required {
		if _, ok := values[key]; !ok && lines[key] == 0 {
			d.report(file, 0, key+": required field is missing")
		}
	}
	d.Meta = Meta{Title: values["title"], Created: values["created"], Description: values["description"], Schema: values["schema"],
		DependsOn: lists["depends_on"], Base: values["base"], Requests: lists["requests"],
		Goal: values["goal"], Changes: lists["changes"], Planned: values["planned"], Unattended: unattended}
	return lines
}

// Front splits a Markdown file into its fields, the lines up to the second
// line of ---, the first one kept so that a field's line is the file's, and
// the text below them, from its first line that is not blank so that an
// indented code block stays one; ok is false when it does not start so. Only
// a line that is exactly ---, in either line ending, closes the fields, since
// an indented one may be inside a YAML block scalar.
func Front(src string) (fields, notes string, ok bool) {
	lines := strings.SplitAfter(src, "\n")
	delimiter := func(l string) bool { return strings.TrimRight(l, "\r\n") == "---" }
	if !delimiter(lines[0]) {
		return "", "", false
	}
	for i := 1; i < len(lines); i++ {
		if delimiter(lines[i]) {
			rest := lines[i+1:]
			for len(rest) > 0 && strings.TrimSpace(rest[0]) == "" {
				rest = rest[1:]
			}
			return strings.Join(lines[:i], ""), strings.TrimRight(strings.Join(rest, ""), " \t\r\n"), true
		}
	}
	return "", "", false
}

// heading reports file, with missing when there is none, or when its first
// "# " heading is not d's title. With no title, the missing title is the
// problem, reported already.
func (d *Document) heading(fsys fs.FS, file, missing string) error {
	b, err := fs.ReadFile(fsys, file)
	if errors.Is(err, fs.ErrNotExist) {
		d.report(file, 0, missing)
		return nil
	}
	if err != nil || d.Meta.Title == "" {
		return err
	}
	want, line := "# "+d.Meta.Title, 1
	for i, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "# ") {
			if strings.TrimRight(l, " \t\r") == want {
				return nil
			}
			line = i + 1
			break
		}
	}
	d.report(file, line, fmt.Sprintf("the first heading should be %q, the title in .grove.yaml", want))
	return nil
}

// specMeta returns a maintained spec's title, its first "# " heading, and
// its description, the first sentence of the first paragraph under
// "## Purpose", or the whole paragraph when no full stop ends a sentence.
func specMeta(src string) (title, description string) {
	lines := strings.Split(src, "\n")
	for _, l := range lines {
		if strings.HasPrefix(l, "# ") {
			title = strings.TrimSpace(l[2:])
			break
		}
	}
	i := slices.IndexFunc(lines, func(l string) bool { return strings.TrimSpace(l) == "## Purpose" })
	if i < 0 {
		return title, ""
	}
	var para []string
	for _, l := range lines[i+1:] {
		if l = strings.TrimSpace(l); l == "" && len(para) > 0 || strings.HasPrefix(l, "#") {
			break
		}
		if l != "" {
			para = append(para, l)
		}
	}
	text := strings.Join(para, " ")
	if j := strings.Index(text+" ", ". "); j >= 0 {
		text = text[:j+1]
	}
	return title, text
}

var yamlErrorLine = regexp.MustCompile(`^yaml: line ([0-9]+): (.*)$`)

func (d *Document) report(file string, line int, msg string) {
	d.Diagnostics = append(d.Diagnostics, Diagnostic{Path: file, Line: line, Message: msg})
}
