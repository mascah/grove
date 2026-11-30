package cli

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"io/fs"
	"maps"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"

	"github.com/mascah/grove/internal/doc"
	"github.com/mascah/grove/internal/gitx"
)

//go:embed page.html
var page []byte

// server answers the page and the project value it reads.
type server struct {
	p     project
	mu    sync.Mutex                // one value is built at a time, so scans is safe
	scans map[string][]branchChange // a branch tip's changes against a target commit, which never change
}

// serve answers the page on addr, a loopback address, until the process is
// stopped.
func serve(stdout io.Writer, addr string) error {
	p, err := openProject()
	if err != nil {
		return err
	}
	if _, err := atNamed(p); err != nil {
		return err
	}
	if host, _, err := net.SplitHostPort(addr); err != nil || !loopback(host) {
		return errors.New("--addr must be a loopback address and port, such as 127.0.0.1:7070")
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "http://%s/\n", ln.Addr())
	s := &server{p: p, scans: map[string][]branchChange{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	mux.HandleFunc("GET /api/project", s.project)
	mux.HandleFunc("GET /api/doc", s.doc)
	return http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A site the browser visits can point a name of its own at loopback;
		// answering only loopback names keeps it from reading the project.
		if host, _, _ := net.SplitHostPort(r.Host); !loopback(host) {
			http.Error(w, "the page answers only at a loopback address", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	}))
}

func loopback(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || ip != nil && ip.IsLoopback()
}

// value is what /api/project answers and grove changes --json prints.
type value struct {
	Root     string          `json:"root"`
	Target   string          `json:"target"`
	Commit   string          `json:"commit"`
	Read     time.Time       `json:"read"`
	Specs    []*doc.Document `json:"specs"`
	Changes  []pageChange    `json:"changes"`
	Cycles   []pageCycle     `json:"cycles"`
	Branches []branchRow     `json:"branches"`
	Runs     []pageRun       `json:"runs"`
	History  []event         `json:"history"`
	Problems []string        `json:"problems"`
}

// pageChange is a change as grove changes --json gives it.
type pageChange struct {
	*doc.Change
	Cycle        string   `json:"cycle,omitempty"`        // the cycle not done that lists it
	Ready        bool     `json:"ready"`                  // approved and waiting on nothing
	Claimable    *bool    `json:"claimable,omitempty"`    // for a loose change, grove claim given its ID would claim it
	Verdict      string   `json:"verdict,omitempty"`      // for a loose change, what grove claim given its ID would do, or why not
	Files        []string `json:"files"`                  // its documents, from the root
	Capabilities []string `json:"capabilities,omitempty"` // those it has a change spec for
}

type pageCycle struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Goal       string   `json:"goal,omitempty"`
	Created    string   `json:"created"`
	Path       string   `json:"path"`
	Planned    string   `json:"planned"`
	Changes    []string `json:"changes"`  // its open members in build order, then those waiting outside it
	Archived   []string `json:"archived"` // its members archived
	DependsOn  []string `json:"depends_on,omitempty"`
	Stale      []string `json:"stale,omitempty"` // members changed on the target since the plan
	Unattended bool     `json:"unattended"`
	Done       bool     `json:"done"`
	Ready      bool     `json:"ready"`     // buildable, whatever grove/runs records
	Claimable  bool     `json:"claimable"` // grove claim given its ID would claim it
	Runs       bool     `json:"runs"`      // claimable, and no change is in flight
	Verdict    string   `json:"verdict"`   // what grove claim given its ID would do with it, or why not
}

// pageRun is an attempt with its branch's latest commit time, local or on origin.
type pageRun struct {
	attempt
	InFlight bool   `json:"in_flight"` // the attempt of a change in flight
	Moved    string `json:"moved,omitempty"`
}

// branchRow is a branch, or the working tree, holding work the target lacks.
type branchRow struct {
	Name       string         `json:"name"`
	Tip        string         `json:"tip"` // worktree for the working tree
	Date       string         `json:"date"`
	Subject    string         `json:"subject"`
	OriginOnly bool           `json:"origin_only"` // no local branch has it
	Pushed     bool           `json:"pushed"`      // origin holds the same tip
	Changes    []branchChange `json:"changes"`
}

type branchChange struct {
	ID            string     `json:"id"`
	Title         string     `json:"title"`
	Dir           string     `json:"dir"`
	Draft         bool       `json:"draft"` // the target does not hold it; otherwise it approves it
	Tasks         []doc.Task `json:"tasks"`
	New           []string   `json:"new"` // its files, from the root, whose blob the target's history never held
	OpenQuestions string     `json:"open_questions,omitempty"`
}

// event is a commit on the target that did something to the record.
type event struct {
	Commit  string        `json:"commit"`
	Date    string        `json:"date"`
	Subject string        `json:"subject"`
	Marks   []historyMark `json:"marks"`
}

// historyMark is approved, revised or archived for a change, planned or
// re-planned for a cycle, or spec for a maintained spec.
type historyMark struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

func (s *server) project(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	v, err := s.value()
	s.mu.Unlock()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func (s *server) value() (*value, error) {
	p := s.p
	p.plans = map[*doc.Cycle][]string{}
	commit, err := p.target()
	if err != nil {
		return nil, err
	}
	fsys, err := gitx.TreeFS(p.Top, commit, p.Root)
	if err != nil {
		return nil, err
	}
	ip := p.instruct()
	ip.Commit = commit
	ip.Schemas, _ = fs.Sub(fsys, "schemas") // the target's, as claim reads them; fails only on an invalid name
	if ip.Agreed, err = doc.Load(fsys, ip.Layout); err != nil {
		return nil, err
	}
	c := ip.Agreed
	v := &value{Root: p.Root, Target: p.Target, Commit: commit, Read: time.Now(), Specs: c.Specs, Changes: []pageChange{}} // [] for no changes, as scripts iterate it
	tip := tipOf(p.Top, "refs/remotes/origin/grove/runs")
	if tip == "" {
		tip = tipOf(p.Top, runs)
	}
	recs, err := records(p.Top, tip)
	if err != nil {
		return nil, err
	}
	flight := inFlight(recs, c)
	moved := map[string]string{} // a branch's name to its latest commit time, local or on origin
	if len(recs) > 0 {
		refs, err := gitx.Run(p.Top, "for-each-ref", "--sort=-committerdate", "--format=%(refname) %(committerdate:iso-strict)", "refs/heads", "refs/remotes/origin")
		if err != nil {
			return nil, err
		}
		for line := range strings.Lines(refs) {
			ref, date, _ := strings.Cut(strings.TrimSpace(line), " ")
			name, local := strings.CutPrefix(ref, "refs/heads/")
			if !local {
				name = strings.TrimPrefix(ref, "refs/remotes/origin/")
			}
			if _, ok := moved[name]; !ok {
				moved[name] = date
			}
		}
	}
	for i, a := range recs {
		v.Runs = append(v.Runs, pageRun{a, slices.Contains(slices.Collect(maps.Values(flight)), &recs[i]), moved[a.Branch]})
	}
	last := newest(recs, flight)
	for _, ch := range slices.Concat(c.Changes, c.Archived) {
		row := *ch // runnable below rewrites WaitsOn of a member waiting outside its cycle
		pc := pageChange{Change: &row, Ready: ch.State == "approved" && len(ch.WaitsOn) == 0, Files: ch.Files, Capabilities: ch.Capabilities()}
		for _, cy := range c.Cycles {
			if !cy.Done && slices.Contains(cy.Meta.Changes, ch.ID) {
				pc.Cycle = cy.ID
			}
		}
		if pc.Cycle == "" && ch.State == "approved" {
			_, ordered, err := piece(p, ip, ch.ID)
			if err == nil {
				err = busy(p, c, ch.ID, ordered, flight)
			}
			ok := err == nil
			if pc.Claimable, pc.Verdict = &ok, "grove claim "+ch.ID+" would claim it"; err != nil {
				pc.Verdict = err.Error()
			}
		}
		v.Changes = append(v.Changes, pc)
	}
	for _, cy := range c.Cycles {
		pc := pageCycle{ID: cy.ID, Title: cy.Meta.Title, Goal: cy.Meta.Goal, Created: cy.Meta.Created, Path: cy.Path, Planned: cy.Meta.Planned,
			DependsOn: cy.Meta.DependsOn, Unattended: cy.Meta.Unattended, Done: cy.Done}
		ordered, waiting := buildable(c, c, cy)
		for _, ch := range slices.Concat(ordered, waiting) {
			pc.Changes = append(pc.Changes, ch.ID)
		}
		pc.Archived = slices.DeleteFunc(slices.Clone(cy.Meta.Changes), func(id string) bool { return !c.InArchive(id) })
		if !cy.Done {
			pc.Stale, _ = changedSincePlan(p, commit, c, cy) // an error is runnable's to give as the verdict
		}
		ordered, err := runnable(p, ip, cy)
		if pc.Ready = err == nil; err == nil {
			err = busy(p, c, cy.ID, ordered, flight)
		}
		if err != nil {
			pc.Verdict = err.Error()
		} else {
			cmd, why := "grove claim", ""
			if !cy.Meta.Unattended || last != nil {
				cmd += " " + cy.ID
			}
			if !cy.Meta.Unattended {
				why = "; it is not marked unattended"
			}
			if last != nil {
				why += "; grove claim given no piece is paused after attempt " + last.ID + " of " + cmp.Or(last.Cycle, last.Changes[0])
			}
			pc.Claimable, pc.Runs, pc.Verdict = true, last == nil, cmd+" would claim it"+why
		}
		v.Cycles = append(v.Cycles, pc)
	}
	if v.Branches, err = s.branches(commit, c); err != nil {
		return nil, err
	}
	if v.History, err = history(p, commit); err != nil {
		return nil, err
	}
	v.Problems, err = diagnose(p, fsys, c, ip)
	return v, err
}

// branches returns each local and origin branch the target at commit does
// not hold merged, and the working tree, with the changes whose files there
// hold a blob the target's history never held, newest first. Telling by
// blob rather than by content leaves out a branch squash-merged and then
// overtaken, whose files differ from the target's but are old.
func (s *server) branches(commit string, c *doc.Collection) ([]branchRow, error) {
	p := s.p
	objects, err := gitx.Run(p.Top, "rev-list", "--objects", commit, "--", p.Root)
	if err != nil {
		return nil, err
	}
	held := map[string]bool{}
	for line := range strings.Lines(objects) {
		sha, _, _ := strings.Cut(strings.TrimSpace(line), " ")
		held[sha] = true
	}
	// Sorted by refname on equal dates, a local branch comes before its origin twin.
	refs, err := gitx.Run(p.Top, "for-each-ref", "--no-merged="+commit, "--sort=refname", "--sort=-committerdate",
		"--format=%(refname)%00%(refname:short)%00%(objectname)%00%(committerdate:iso-strict)%00%(subject)", "refs/heads", "refs/remotes/origin")
	if err != nil {
		return nil, err
	}
	var rows []branchRow
	local := map[string]int{} // a local branch's name to its row
	for line := range strings.Lines(refs) {
		f := strings.Split(strings.TrimSuffix(line, "\n"), "\x00")
		name, remote := strings.CutPrefix(f[0], "refs/remotes/origin/")
		// grove/runs holds records, sharing no history with the target.
		if name == runs || remote && (name == "HEAD" || name == p.Target || name == "grove/runs") {
			continue
		}
		if i, ok := local[name]; remote && ok && rows[i].Tip == f[2] {
			rows[i].Pushed = true
			continue
		}
		if !remote {
			local[strings.TrimPrefix(f[0], "refs/heads/")] = len(rows)
		}
		rows = append(rows, branchRow{Name: f[1], Tip: f[2], Date: f[3], Subject: f[4], OriginOnly: remote})
	}
	if err := s.scan(rows, commit, held, c); err != nil {
		return nil, err
	}
	status, err := gitx.Run(p.Top, "status", "--porcelain", "-z", "--untracked-files=all", "--no-renames", "--", p.Root)
	if err != nil {
		return nil, err
	}
	var edited []string
	for _, rec := range strings.Split(status, "\x00") {
		if len(rec) > 3 && !strings.Contains(rec[:2], "D") {
			edited = append(edited, rec[3:])
		}
	}
	if len(edited) > 0 {
		sums, err := gitx.Run(p.Top, append([]string{"hash-object", "--"}, edited...)...)
		if err != nil {
			return nil, err
		}
		var fresh []string
		for i, sum := range strings.Fields(sums) {
			if !held[sum] {
				fresh = append(fresh, edited[i])
			}
		}
		changes, err := s.classify(fresh, os.DirFS(filepath.Join(p.Top, p.Root)), c)
		if err != nil {
			return nil, err
		}
		rows = slices.Insert(rows, 0, branchRow{Name: "working tree", Tip: "worktree", Date: time.Now().Format(time.RFC3339), Subject: "uncommitted", Changes: changes})
	}
	return slices.DeleteFunc(rows, func(b branchRow) bool { return len(b.Changes) == 0 }), nil
}

// scan sets the changes of each of rows that have a file whose blob held
// lacks, diffing every tip not scanned before against commit in one git
// diff-tree. Diffed from commit rather than from the merge-base, a file
// differs that the target changed since, but its blob is held all the same.
func (s *server) scan(rows []branchRow, commit string, held map[string]bool, c *doc.Collection) error {
	var pairs [][2]string
	for _, r := range rows {
		if _, ok := s.scans[r.Tip+" "+commit]; !ok && !slices.Contains(pairs, [2]string{r.Tip, commit}) {
			pairs = append(pairs, [2]string{r.Tip, commit})
		}
	}
	diffs, err := diffTree(s.p, pairs, "--raw", "--no-abbrev", "--no-renames", "--", s.p.Root)
	if err != nil {
		return err
	}
	for i, pair := range pairs {
		var fresh []string
		for _, line := range diffs[i] {
			meta, file, _ := strings.Cut(line, "\t")
			if m := strings.Fields(meta); m[4] != "D" && !held[m[3]] {
				fresh = append(fresh, file)
			}
		}
		var changes []branchChange
		if len(fresh) > 0 {
			fsys, err := gitx.TreeFS(s.p.Top, pair[0], s.p.Root)
			if err != nil {
				return err
			}
			if changes, err = s.classify(fresh, fsys, c); err != nil {
				return err
			}
		}
		s.scans[pair[0]+" "+commit] = changes
	}
	for i := range rows {
		rows[i].Changes = s.scans[rows[i].Tip+" "+commit]
	}
	return nil
}

// classify returns the changes in fsys, a branch's root, that a file of
// fresh is in, leaving out those c, the target's, holds archived.
func (s *server) classify(fresh []string, fsys fs.FS, c *doc.Collection) ([]branchChange, error) {
	at, err := doc.Load(fsys, s.p.instruct().Layout)
	if err != nil {
		return nil, err
	}
	var out []branchChange
	for _, ch := range slices.Concat(at.Changes, at.Archived) {
		var files []string
		for _, f := range fresh {
			if rel := strings.TrimPrefix(f, s.p.Root+"/"); strings.HasPrefix(rel, ch.Dir+"/") {
				files = append(files, rel)
			}
		}
		if len(files) > 0 && !c.InArchive(ch.ID) {
			out = append(out, branchChange{ID: ch.ID, Title: ch.Meta.Title, Dir: ch.Dir, Draft: c.Change(ch.ID) == nil, Tasks: ch.Tasks, New: files, OpenQuestions: ch.OpenQuestions})
		}
	}
	return out, nil
}

// history returns each commit on the first-parent history of commit,
// newest first, that approved, revised or archived a change, planned or
// re-planned a cycle, or edited a maintained spec, with what it did.
func history(p project, commit string) ([]event, error) {
	log, err := gitx.Run(p.Top, "log", "--first-parent", "--diff-merges=first-parent", "--no-renames", "--name-status", "--format=%x00%H%x01%cI%x01%s", commit)
	if err != nil {
		return nil, err
	}
	var out []event
	for _, block := range strings.Split(log, "\x00")[1:] {
		header, files, _ := strings.Cut(block, "\n")
		h := strings.SplitN(header, "\x01", 3)
		e := event{Commit: h[0], Date: h[1], Subject: h[2]}
		add := func(kind, name string) {
			if m := (historyMark{kind, name[:min(12, len(name))]}); !slices.Contains(e.Marks, m) {
				e.Marks = append(e.Marks, m)
			}
		}
		for line := range strings.Lines(files) {
			status, file, _ := strings.Cut(strings.TrimSpace(line), "\t")
			rel, under := strings.CutPrefix(file, p.Root+"/")
			parts := strings.Split(rel, "/")
			switch {
			case !under:
			case len(parts) == 4 && parts[0] == "changes" && parts[1] == "archive":
				if parts[3] == ".grove.yaml" && status == "A" {
					add("archived", parts[2])
				}
			case len(parts) >= 3 && parts[0] == "changes" && parts[1] != "archive":
				if parts[2] == ".grove.yaml" && status == "A" {
					add("approved", parts[1])
				} else if status != "D" {
					add("revised", parts[1])
				}
			case len(parts) == 2 && parts[0] == "cycles":
				if kind := map[string]string{"A": "planned", "M": "re-planned"}[status]; kind != "" {
					add(kind, parts[1])
				}
			case len(parts) == 3 && parts[0] == "specs" && parts[2] == "spec.md":
				e.Marks = append(e.Marks, historyMark{"spec", parts[1]})
			}
		}
		e.Marks = slices.DeleteFunc(e.Marks, func(m historyMark) bool {
			return m.Kind == "revised" && slices.Contains(e.Marks, historyMark{"approved", m.ID})
		})
		if len(e.Marks) > 0 {
			out = append(out, e)
		}
	}
	return out, nil
}

var commitRef = regexp.MustCompile(`^[0-9a-f]{40}$`)

// markdown renders as Glamour's goldmark does, with GFM tables. Without
// html.WithUnsafe it drops raw HTML, so a teammate's file cannot script
// the page.
var markdown = goldmark.New(goldmark.WithExtensions(extension.GFM))

// doc answers one Markdown or YAML file under the root, at the target
// (ref empty), at a commit or in the working tree, Markdown as HTML, the
// fields a cycle file starts with as text above its notes.
func (s *server) doc(w http.ResponseWriter, r *http.Request) {
	ref, name := r.URL.Query().Get("ref"), r.URL.Query().Get("path")
	if ext := path.Ext(name); !fs.ValidPath(name) || ext != ".md" && ext != ".yaml" || ref != "" && ref != "worktree" && !commitRef.MatchString(ref) {
		http.Error(w, "the page reads a Markdown or YAML file under the root, at the target, a commit or the working tree", http.StatusBadRequest)
		return
	}
	var b []byte
	var err error
	if ref == "worktree" {
		var root *os.Root
		if root, err = os.OpenRoot(filepath.Join(s.p.Top, s.p.Root)); err == nil {
			defer root.Close()
			b, err = fs.ReadFile(root.FS(), name)
		}
	} else {
		if ref == "" {
			ref, err = s.p.target()
		}
		var out string
		if err == nil {
			out, err = gitx.Run(s.p.Top, "show", ref+":"+s.p.Root+"/"+name)
		}
		b = []byte(out)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if path.Ext(name) == ".yaml" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write(b)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if fields, notes, ok := doc.Front(string(b)); ok {
		fmt.Fprintf(w, "<pre><code>%s</code></pre>\n", html.EscapeString(fields[strings.IndexByte(fields, '\n')+1:]))
		b = []byte(notes)
	}
	markdown.Convert(b, w)
}
