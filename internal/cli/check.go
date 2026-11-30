package cli

import (
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/mascah/grove/internal/doc"
	"github.com/mascah/grove/internal/gitx"
	"github.com/mascah/grove/internal/instruct"
)

// check prints every problem in grove.yaml and in the Grove documents of
// this working tree, and each requirement a change is stale on.
func check(stdout io.Writer) error {
	p, err := openProject()
	if err != nil {
		return err
	}
	if _, err := atNamed(p); err != nil { // check may read no target, and says so all the same
		return err
	}
	ip := p.instruct()
	unknown, err := unknownConfig(p.Top, ip)
	if err != nil {
		return err
	}
	unknown = append(unknown, ip.Check()...)
	for _, u := range unknown {
		fmt.Fprintln(stdout, u)
	}
	root := os.DirFS(filepath.Join(p.Top, p.Root))
	c, err := doc.Load(root, ip.Layout)
	if err != nil {
		return err
	}
	found, err := diagnose(p, root, c, instruct.Project{})
	if err != nil {
		return err
	}
	for _, f := range found {
		fmt.Fprintln(stdout, f)
	}
	if n := len(unknown) + len(found); n > 0 {
		return fmt.Errorf("%s found", plural(n, "problem"))
	}
	fmt.Fprintf(stdout, "No problems in %s/.\n", p.Root)
	return nil
}

// diagnose returns every problem in c, the documents in root, each from
// the project's top. target is the target's commit and documents, read
// here only when a cycle or task needs them and target lacks them.
func diagnose(p project, root fs.FS, c *doc.Collection, target instruct.Project) ([]string, error) {
	bases, err := atBases(p, c.Changes)
	if err != nil {
		return nil, err
	}
	stale(p, root, c, bases)
	if err := stalePlans(p, c, &target); err != nil {
		return nil, err
	}
	if err := movedSinceBase(p, c, &target, bases); err != nil {
		return nil, err
	}
	shapes(root, c)
	sizes(p, root, c, bases)
	diags := slices.Clone(c.Diagnostics)
	for _, d := range c.Specs {
		diags = append(diags, d.Diagnostics...)
	}
	for _, ch := range c.Changes {
		diags = append(diags, ch.Diagnostics...)
	}
	for _, cy := range c.Cycles {
		diags = append(diags, cy.Diagnostics...)
	}
	var out []string
	for _, d := range diags {
		out = append(out, p.Root+"/"+d.String())
	}
	return out, nil
}

// stale reports, for each change in c, each requirement rewritten returns.
func stale(p project, root fs.FS, c *doc.Collection, bases map[string]gitx.Object) {
	for _, ch := range c.Changes {
		found, err := rewritten(p, root, c, ch, bases)
		if err != nil {
			ch.Diagnostics = append(ch.Diagnostics, doc.Diagnostic{Path: ch.Dir + "/.grove.yaml", Message: missing(p, "base", ch.Meta.Base)})
		}
		for _, r := range found {
			ch.Diagnostics = append(ch.Diagnostics, doc.Diagnostic{Path: r.file, Line: r.Line,
				Message: fmt.Sprintf("requirement %q was %s since base %s; revise the change with propose", r.Name, r.how, ch.Meta.Base[:min(7, len(ch.Meta.Base))])})
		}
	}
}

// atBases reads, in one git cat-file --batch, each change's base as
// "<base>^{commit}" and each maintained spec it touches there as
// "<base>:<root>/specs/<capability>/spec.md", keyed so; a name that is no
// object is left out.
func atBases(p project, changes []*doc.Change) (map[string]gitx.Object, error) {
	var names []string
	for _, ch := range changes {
		if ch.Meta.Base != "" {
			names = append(names, ch.Meta.Base+"^{commit}")
			for _, capability := range ch.Touches {
				names = append(names, ch.Meta.Base+":"+p.Root+"/specs/"+capability+"/spec.md")
			}
		}
	}
	objects, err := gitx.Objects(p.Top, names)
	out := map[string]gitx.Object{}
	for i, o := range objects {
		if o.ID != "" {
			out[names[i]] = o
		}
	}
	return out, err
}

// staleRequirement is a requirement of change spec file, rewritten or
// removed, as how says.
type staleRequirement struct {
	doc.Requirement
	file, how string
}

// rewritten returns each requirement ch modifies or removes that the
// maintained spec in root gives a text that is neither what it was at ch's
// base, nor what ch itself or a change it depends on, in c, gives it.
// Reading root rather than the target, it sees a dependency archived on
// this branch; allowing the change's own text, it stays quiet after archive
// has reconciled the spec. bases is what atBases read.
func rewritten(p project, root fs.FS, c *doc.Collection, ch *doc.Change, bases map[string]gitx.Object) ([]staleRequirement, error) {
	if ch.Meta.Base == "" {
		return nil, nil
	}
	if _, ok := bases[ch.Meta.Base+"^{commit}"]; !ok {
		return nil, fmt.Errorf("base %s is no commit", ch.Meta.Base)
	}
	var out []staleRequirement
	for _, file := range slices.Sorted(maps.Keys(ch.Touches)) {
		spec := "specs/" + ch.Touches[file] + "/spec.md"
		b, _ := fs.ReadFile(root, file)
		for _, r := range doc.Requirements(string(b)) {
			was, ok := requirement(string(bases[ch.Meta.Base+":"+p.Root+"/"+spec].Data), r.Name)
			if (r.Section != "MODIFIED" && r.Section != "REMOVED") || !ok {
				continue
			}
			b, _ := fs.ReadFile(root, spec)
			now, present := requirement(string(b), r.Name)
			fine := present && now.Text == was.Text
			for _, g := range gives(root, behind(c, ch), ch.Touches[file], r.Name) {
				fine = fine || g.Section == "REMOVED" && !present || g.Section != "REMOVED" && present && g.Text == now.Text
			}
			if !fine {
				out = append(out, staleRequirement{r, file, map[bool]string{true: "rewritten", false: "removed"}[present]})
			}
		}
	}
	return out, nil
}

// shapes reports each requirement of a maintained spec or an open change
// spec in c that lacks "shall" or a scenario, and each change heading left
// in a maintained spec.
func shapes(root fs.FS, c *doc.Collection) {
	report := func(d *doc.Document, file string) {
		b, _ := fs.ReadFile(root, file)
		for _, r := range doc.Requirements(string(b)) {
			for _, m := range r.Problems() {
				d.Diagnostics = append(d.Diagnostics, doc.Diagnostic{Path: file, Line: r.Line, Message: m})
			}
		}
	}
	for _, d := range c.Specs {
		report(d, d.Path)
		b, _ := fs.ReadFile(root, d.Path)
		for _, l := range doc.ChangeHeadings(string(b)) {
			d.Diagnostics = append(d.Diagnostics, doc.Diagnostic{Path: d.Path, Line: l, Message: "this heading belongs in a change spec; a maintained spec lists its requirements under ## Requirements"})
		}
	}
	for _, ch := range c.Changes {
		for _, file := range slices.Sorted(maps.Keys(ch.Touches)) {
			report(&ch.Document, file)
		}
	}
}

// stalePlans reports each member of a cycle in c, not done, that changed
// on the target since the cycle's plan. Only then is the target read, if
// target lacks it, so a project with no such cycle checks without it.
func stalePlans(p project, c *doc.Collection, target *instruct.Project) error {
	for _, cy := range c.Cycles {
		if cy.Done || cy.Meta.Planned == "" {
			continue
		}
		if target.Agreed == nil {
			var err error
			if *target, err = p.agreed(); err != nil {
				return err
			}
		}
		changed, err := changedSincePlan(p, target.Commit, target.Agreed, cy)
		if err != nil {
			cy.Diagnostics = append(cy.Diagnostics, doc.Diagnostic{Path: cy.Path, Message: missing(p, "planned", cy.Meta.Planned)})
		}
		for _, id := range changed {
			cy.Diagnostics = append(cy.Diagnostics, doc.Diagnostic{Path: cy.Path,
				Message: fmt.Sprintf("planned: %s changed on %s since this plan%s; re-plan it with /grove-plan %s", id, p.Target, map[bool]string{true: ", so grove claim skips this cycle"}[cy.Meta.Unattended], cy.ID)})
		}
	}
	return nil
}

// movedSinceBase reports once each change in c, in no cycle that is not
// done, naming each file its tasks name that differs on the target from the
// change's base.
// A member of such a cycle is its plan's to report instead (stalePlans).
// The target is resolved only then, if target lacks it, and the files each
// base differs in are read in one git diff-tree from what atBases read.
func movedSinceBase(p project, c *doc.Collection, target *instruct.Project, bases map[string]gitx.Object) error {
	var watched []*doc.Change
	var pairs [][2]string // the target and each distinct base
	for _, ch := range c.Changes {
		if inOpenCycle(c, ch.ID) || ch.Meta.Base == "" || !slices.ContainsFunc(ch.Tasks, func(t doc.Task) bool { return len(t.Files) > 0 }) {
			continue
		}
		if target.Commit == "" {
			var err error
			if target.Commit, err = p.target(); err != nil {
				return err
			}
		}
		if base, ok := bases[ch.Meta.Base+"^{commit}"]; ok { // stale reports a base that is no commit
			if watched = append(watched, ch); !slices.Contains(pairs, [2]string{target.Commit, base.ID}) {
				pairs = append(pairs, [2]string{target.Commit, base.ID})
			}
		}
	}
	diffs, err := diffTree(p, pairs, "--name-only", "--no-renames")
	if err != nil {
		return err
	}
	for _, ch := range watched {
		var files []string
		tasks := naming(ch, diffs[slices.Index(pairs, [2]string{target.Commit, bases[ch.Meta.Base+"^{commit}"].ID})])
		for _, t := range tasks {
			files = append(files, t.Files...)
		}
		if slices.Sort(files); len(files) > 0 {
			ch.Diagnostics = append(ch.Diagnostics, doc.Diagnostic{Path: ch.Dir + "/tasks.md",
				Message: fmt.Sprintf("%s changed on %s since base %s; revise the change with propose, which also re-bases it after a dependency lands", strings.Join(slices.Compact(files), " and "), p.Target, ch.Meta.Base[:min(7, len(ch.Meta.Base))])})
		}
	}
	return nil
}

// inOpenCycle reports whether a cycle in c that is not done lists change id.
func inOpenCycle(c *doc.Collection, id string) bool {
	return slices.ContainsFunc(c.Cycles, func(cy *doc.Cycle) bool { return !cy.Done && slices.Contains(cy.Meta.Changes, id) })
}

// diffTree runs one git diff-tree --stdin --always -r with args, given
// pairs, each a commit and the one to diff it from, and returns the lines
// it prints for each pair, in order. --always heads each pair's lines with
// its commit, even when they differ in nothing.
func diffTree(p project, pairs [][2]string, args ...string) ([][]string, error) {
	if len(pairs) == 0 {
		return nil, nil
	}
	var in strings.Builder
	for _, pair := range pairs {
		in.WriteString(pair[0] + " " + pair[1] + "\n")
	}
	out, err := gitx.Input(p.Top, in.String(), append([]string{"diff-tree", "--stdin", "--always", "-r"}, args...)...)
	var diffs [][]string
	for line := range strings.Lines(out) {
		if line, n := strings.TrimSuffix(line, "\n"), len(diffs); n < len(pairs) && line == pairs[n][0] {
			diffs = append(diffs, nil)
		} else {
			diffs[n-1] = append(diffs[n-1], line)
		}
	}
	return diffs, err
}

// moved returns ch's tasks that name a file differing at commit from it at
// ch's base, each with only those files.
func moved(p project, commit string, ch *doc.Change) ([]doc.Task, error) {
	diff, err := gitx.Run(p.Top, append([]string{"diff", "--name-only", "--no-renames", "--end-of-options", ch.Meta.Base, commit, "--"}, named(ch)...)...)
	if err != nil {
		return nil, err
	}
	return naming(ch, strings.Split(diff, "\n")), nil
}

// naming returns ch's tasks that name a file in changed, or a folder above
// one, each with only those files of changed.
func naming(ch *doc.Change, changed []string) []doc.Task {
	var out []doc.Task
	for _, t := range ch.Tasks {
		var files []string
		for _, f := range t.Files {
			for _, c := range changed {
				if c != "" && doc.Names(f, c) && !slices.Contains(files, c) {
					files = append(files, c)
				}
			}
		}
		if t.Files = files; len(files) > 0 {
			out = append(out, t)
		}
	}
	return out
}

// missing says the commit field names is not in the repository; a shallow
// clone may simply not have fetched it, so there it says how to.
func missing(p project, field, commit string) string {
	if gitx.Shallow(p.Top) {
		return field + ": " + commit + " is not in this shallow clone; fetch its full history, such as with git fetch --unshallow"
	}
	return field + ": " + commit + " is not a commit in this repository"
}

// absent is check's line for file's field naming commit, which is not in
// the repository, as an error.
func absent(p project, file, field, commit string) error {
	return fmt.Errorf("%s/%s: %s", p.Root, file, missing(p, field, commit))
}

// named returns every file ch's tasks name.
func named(ch *doc.Change) []string {
	var out []string
	for _, t := range ch.Tasks {
		out = append(out, t.Files...)
	}
	return out
}

// changedSincePlan returns each member of cy that at, the documents at
// commit, holds open, whose folder, or a file its tasks name, sincePlan
// lists.
func changedSincePlan(p project, commit string, at *doc.Collection, cy *doc.Cycle) ([]string, error) {
	paths, ok := p.plans[cy]
	if !ok {
		var err error
		if paths, err = sincePlan(p, commit, at, cy); err != nil {
			return nil, err
		}
		if p.plans != nil {
			p.plans[cy] = paths
		}
	}
	var out []string
	for _, id := range cy.Meta.Changes {
		if ch := at.Change(id); ch != nil && slices.ContainsFunc(paths, func(f string) bool {
			return strings.HasPrefix(f, p.Root+"/"+ch.Dir+"/") || slices.ContainsFunc(named(ch), func(n string) bool { return doc.Names(n, f) })
		}) {
			out = append(out, id)
		}
	}
	return out, nil
}

// sincePlan returns the paths changed by each commit on commit's
// first-parent history since cy's planned commit that neither edits the
// cycle file, nor archives a change cy lists, read from cy as passed rather
// than the target's copy, nor archives a change of a cycle cy depends on,
// directly or through others, as at, the documents at commit, holds them.
// A commit that edits the cycle file is the plan checking what it changed,
// so a squash or merge commit of a revision and its re-plan leaves the plan
// fresh; one that archives is a merge the plan expected, so the cycle can
// reach the target one pull request per member.
func sincePlan(p project, commit string, at *doc.Collection, cy *doc.Cycle) ([]string, error) {
	planned, err := gitx.Run(p.Top, "rev-parse", "--verify", "--end-of-options", cy.Meta.Planned+"^{commit}")
	if err != nil {
		return nil, err
	}
	log, err := gitx.Run(p.Top, "log", "--first-parent", "--diff-merges=first-parent", "--name-only", "--no-renames", "--format=%x00", strings.TrimSpace(planned)+".."+commit)
	if err != nil {
		return nil, err
	}
	var commits [][]string // the files each commit changed
	for _, c := range strings.Split(log, "\x00")[1:] {
		commits = append(commits, strings.Split(strings.TrimSpace(c), "\n"))
	}
	var archived []string // the folders the changes of cy and the cycles it depends on are archived in
	add := func(d *doc.Cycle) {
		for _, ch := range at.Archived {
			if slices.Contains(d.Meta.Changes, ch.ID) {
				archived = append(archived, p.Root+"/"+ch.Dir+"/")
			}
		}
	}
	add(cy)
	seen := map[string]bool{cy.ID: true}
	var follow func(ids []string)
	follow = func(ids []string) {
		for _, id := range ids {
			if d := at.Cycle(id); d != nil && !seen[id] {
				seen[id] = true
				add(d)
				follow(d.Meta.DependsOn)
			}
		}
	}
	follow(cy.Meta.DependsOn)
	// A commit that edited the cycle file under its old .yaml name, before
	// the commit that made it .md, edited it all the same; one after did not.
	md, old := p.Root+"/"+cy.Path, p.Root+"/"+strings.TrimSuffix(cy.Path, ".md")+".yaml"
	_, err = gitx.Run(p.Top, "cat-file", "-e", strings.TrimSpace(planned)+":"+md)
	converted := err == nil
	expected := func(files []string) bool {
		return slices.Contains(files, md) || !converted && slices.Contains(files, old) || slices.ContainsFunc(files, func(f string) bool {
			return slices.ContainsFunc(archived, func(dir string) bool { return strings.HasPrefix(f, dir) })
		})
	}
	// A cycle's .yaml and .md both changed in one commit is that cycle
	// converted to Markdown, not edited, whichever cycle it is.
	conversion := func(files []string, f string) bool {
		base, ok := strings.CutSuffix(f, ".yaml")
		if !ok {
			base, ok = strings.CutSuffix(f, ".md")
		}
		return ok && path.Dir(f) == p.Root+"/cycles" && slices.Contains(files, base+".yaml") && slices.Contains(files, base+".md")
	}
	var out []string
	for _, files := range slices.Backward(commits) { // oldest first
		if !expected(files) {
			for _, f := range files {
				if !conversion(files, f) {
					out = append(out, f)
				}
			}
		}
		converted = converted || slices.Contains(files, md)
	}
	return out, nil
}

// behind returns ch and every change it depends on, directly or through
// others, open or archived in c.
func behind(c *doc.Collection, ch *doc.Change) []*doc.Change {
	all := map[string]*doc.Change{}
	for _, x := range slices.Concat(c.Changes, c.Archived) {
		all[x.ID] = x
	}
	var out []*doc.Change
	var walk func(x *doc.Change)
	walk = func(x *doc.Change) {
		if x == nil || slices.Contains(out, x) {
			return
		}
		out = append(out, x)
		for _, id := range x.Meta.DependsOn {
			walk(all[id])
		}
	}
	walk(ch)
	return out
}

// gives returns what the change specs of changes about capability say
// requirement name becomes: each ADDED, MODIFIED or REMOVED block of that
// name.
func gives(root fs.FS, changes []*doc.Change, capability, name string) []doc.Requirement {
	var out []doc.Requirement
	for _, ch := range changes {
		for _, file := range slices.Sorted(maps.Keys(ch.Touches)) {
			if ch.Touches[file] != capability {
				continue
			}
			b, _ := fs.ReadFile(root, file)
			for _, r := range doc.Requirements(string(b)) {
				if r.Name == name && r.Section != "" {
					out = append(out, r)
				}
			}
		}
	}
	return out
}

// requirement returns requirement name in spec, and whether it has one.
func requirement(spec, name string) (doc.Requirement, bool) {
	for _, r := range doc.Requirements(spec) {
		if r.Name == name {
			return r, true
		}
	}
	return doc.Requirement{}, false
}

// The words a rule and a maintained spec may hold before a change that
// grows them is reported (requirements spec).
const ruleLimit, specLimit = 60, 2500

// sizes reports, for each change in c, each rule it adds over ruleLimit,
// each rule it leaves over ruleLimit and longer than it was, and each
// maintained spec it leaves over specLimit and larger than at its base. A
// requirement was what a change it depends on gives it, else what base
// holds, so shortening a dependency's long rule is not growth.
func sizes(p project, root fs.FS, c *doc.Collection, bases map[string]gitx.Object) {
	for _, ch := range c.Changes {
		for _, file := range slices.Sorted(maps.Keys(ch.Touches)) {
			capability := ch.Touches[file]
			at := string(bases[ch.Meta.Base+":"+p.Root+"/specs/"+capability+"/spec.md"].Data)
			before := len(strings.Fields(at))
			after := before
			b, _ := fs.ReadFile(root, file)
			for _, r := range doc.Requirements(string(b)) {
				if r.Section == "" {
					continue
				}
				was, ok := requirement(at, r.Name)
				for _, g := range gives(root, behind(c, ch)[1:], capability, r.Name) {
					was, ok = g, g.Section != "REMOVED"
				}
				if ok {
					after -= words(was)
				}
				if r.Section == "REMOVED" {
					continue
				}
				after += words(r)
				if n := r.RuleWords(); n > ruleLimit && (!ok || r.Section == "ADDED") {
					ch.Diagnostics = append(ch.Diagnostics, doc.Diagnostic{Path: file, Line: r.Line,
						Message: fmt.Sprintf("requirement %q has a rule of %d words against a limit of %d", r.Name, n, ruleLimit)})
				} else if n > ruleLimit && n > was.RuleWords() {
					ch.Diagnostics = append(ch.Diagnostics, doc.Diagnostic{Path: file, Line: r.Line,
						Message: fmt.Sprintf("the rule of requirement %q grew from %d words to %d against a limit of %d", r.Name, was.RuleWords(), n, ruleLimit)})
				}
			}
			if after > specLimit && after > before {
				ch.Diagnostics = append(ch.Diagnostics, doc.Diagnostic{Path: file,
					Message: fmt.Sprintf("this change takes the %s spec from %d words to %d against a limit of %d", capability, before, after, specLimit)})
			}
		}
	}
}

// words returns the number of words in r, its heading included, as wc -w
// counts them.
func words(r doc.Requirement) int {
	return len(strings.Fields("### Requirement: " + r.Name + "\n" + r.Text))
}

// configFields are grove.yaml's fields, as project reads them.
var configFields = []string{"root", "target", "agents", "schema", "context", "rules"}

// unknownConfig returns a problem for each field and rules key of grove.yaml,
// rules being keyed by documents, skills and delivery, then by kind and by skill,
// that Grove does not know, and a schema that is not one. Other commands
// ignore the unknown fields and keys (D-58).
func unknownConfig(top string, ip instruct.Project) ([]string, error) {
	b, err := os.ReadFile(filepath.Join(top, "grove.yaml"))
	if err != nil {
		return nil, err
	}
	var root yaml.Node
	if err := yaml.Unmarshal(b, &root); err != nil || len(root.Content) == 0 {
		return nil, err
	}
	var skills []string
	for _, s := range instruct.Skills() {
		skills = append(skills, s.Name)
	}
	kinds, out := ip.Kinds(), []string(nil)
	fields := root.Content[0].Content
	for i := 0; i+1 < len(fields); i += 2 {
		key, value := fields[i], fields[i+1]
		if _, _, problem := ip.Layout(value.Value); key.Value == "schema" && problem != "" {
			out = append(out, fmt.Sprintf("grove.yaml:%d: %s", value.Line, problem))
		}
		if !slices.Contains(configFields, key.Value) {
			out = append(out, fmt.Sprintf("grove.yaml:%d: unknown field %q; grove.yaml takes %s", key.Line, key.Value, and(configFields)))
			continue
		}
		for j := 0; key.Value == "agents" && j+1 < len(value.Content); j += 2 {
			if _, problem := harnessFile(value.Content[j].Value, value.Content[j+1].Value); problem != "" {
				out = append(out, fmt.Sprintf("grove.yaml:%d: %s", value.Content[j].Line, problem))
			}
		}
		for j := 0; key.Value == "rules" && j+1 < len(value.Content); j += 2 {
			section, names := value.Content[j], value.Content[j+1]
			valid, noun := skills, "skills"
			switch section.Value {
			case "documents":
				valid, noun = kinds, "kinds"
			case "skills", "delivery":
			default:
				out = append(out, fmt.Sprintf("grove.yaml:%d: unknown rules key %q; rules takes documents, skills and delivery", section.Line, section.Value))
				continue
			}
			for n := 0; n+1 < len(names.Content); n += 2 {
				if k := names.Content[n]; section.Value == "skills" && k.Value == "apply" {
					out = append(out, fmt.Sprintf("grove.yaml:%d: unknown rules.skills key \"apply\"; its lines go under rules.skills.implement", k.Line))
				} else if !slices.Contains(valid, k.Value) {
					out = append(out, fmt.Sprintf("grove.yaml:%d: unknown rules.%s key %q; %s are %s", k.Line, section.Value, k.Value, noun, strings.Join(valid, ", ")))
				}
			}
		}
	}
	return out, nil
}

func problems(stdout io.Writer, ds []doc.Diagnostic) {
	for _, d := range ds {
		fmt.Fprintf(stdout, "  problem: %s\n", d)
	}
}
