# Reference

## Terminal commands

| Command | Does |
| --- | --- |
| `grove` | Opens the reader on the maintained specs and approved changes. |
| `grove init` | Writes `grove.yaml` if there is none, and Grove's skills or commands for each harness it lists. Safe to re-run: see "Harnesses". Commits nothing. ([init spec](https://github.com/mascah/grove/blob/main/grove/specs/init/spec.md)) |
| `grove specs` | Lists the maintained specs on the target branch. |
| `grove changes` | Lists the approved changes on the target branch that are not archived, what each waits on, and the cycle not done that holds it, with `unattended` when it is marked and each cycle not done it follows, then `open questions` when its proposal has any and the tasks its `implementation.md` there marks blocked. ([changes spec](https://github.com/mascah/grove/blob/main/grove/specs/changes/spec.md), [cycles spec](https://github.com/mascah/grove/blob/main/grove/specs/cycles/spec.md)) |
| `grove changes --json` | Prints the project value `grove serve` reads as JSON: the target branch's changes, archived ones included, its cycles, the branches with work, the attempts, the history and the problems (see [Coordinating changes](coordinating.md), "The project as data"). ([changes spec](https://github.com/mascah/grove/blob/main/grove/specs/changes/spec.md)) |
| `grove check` | Reports each problem in this working tree's Grove documents, in `grove.yaml` and in the project's change schemas, as `path:line: message`, and exits non-zero if there is one. Among them: a requirement with no "shall" or no scenario, and a rule or a spec that a change grows past its limit, 60 words for a rule and 2,500 for a spec ([requirements spec](https://github.com/mascah/grove/blob/main/grove/specs/requirements/spec.md); to shorten a spec, [split](guides/split-a-maintained-spec.md) or [reconcile](guides/reconcile-a-maintained-spec.md) it); a `depends_on` that can never be met, and a requirement or a file that changed under a change since its `base` ([propose spec](https://github.com/mascah/grove/blob/main/grove/specs/propose/spec.md); [Coordinating changes](coordinating.md)); and a cycle that is malformed or that `grove claim` would skip ([cycles spec](https://github.com/mascah/grove/blob/main/grove/specs/cycles/spec.md)). |
| `grove review` | Shows what merging the current branch into the target would approve: each change it brings, as future work or with its code, each Grove document it adds, changes or removes, and the diff. While the branch holds a change open, or archived where the target does not, it lists before the documents each file the branch changes outside the document root: `planned <change-id>:T-NN` when a task's `Files:` names it or a folder above it, `also changed <change-id>:T-NN: <why>` when a task's `Also changed:` line in `implementation.md` names it, or `named nowhere`. ([implement spec](https://github.com/mascah/grove/blob/main/grove/specs/implement/spec.md), "Review names a change approved with its code", "Review shows planned against actual") |
| `grove archive <change-id>` | Moves the change's folder to `changes/archive/`, once every task in `tasks.md` is `Status: done` in `implementation.md`, or the file says `Status: dropped`. For a finished change it first checks that the maintained specs hold the change's requirements word for word. Commits nothing. ([changes spec](https://github.com/mascah/grove/blob/main/grove/specs/changes/spec.md), [requirements spec](https://github.com/mascah/grove/blob/main/grove/specs/requirements/spec.md)) |
| `grove claim` | In a clean checkout, fetches the target and `grove/runs` from `origin`, takes the oldest cycle on the target that is marked `unattended` and can be built, records the attempt as a commit on `grove/runs` pushed to `origin`, creates its branch from the target and prints the cycle's ID; with nothing to claim, or while the project is paused, that is while any change a record names is not archived, it prints nothing and exits non-zero. Starts no agent: `K=$(grove claim) && timeout 2h claude -p "/grove-implement $K"`. See [Running unattended](running.md). ([runs spec](https://github.com/mascah/grove/blob/main/grove/specs/runs/spec.md)) |
| `grove claim <id>` | As `grove claim`, but claims the cycle given, marked or not, or the approved change in no cycle given, not paused, and says why when it cannot: it cannot be built, it is in flight, or it shares a planned file with a change in flight. See [Running unattended](running.md), "Claim a cycle you name" and "Claim a change you name". |
| `grove claim --retry [<id>]` | Records a new attempt despite the pause, or, given a cycle or change, despite its being in flight or overlapping a change in flight; it still refuses a piece that cannot be built. `--retry` goes before or after the ID. |
| `grove serve` | Serves a page showing where the project stands, at `http://127.0.0.1:7070/`, until you press Ctrl-C: what `grove claim` would do with each cycle and each change in no cycle, the branches and working tree holding work the target lacks, the attempts recorded on `grove/runs`, the dependency graph, the target's history of the record and the maintained specs, each document readable in a side pane. It reads Git and files, and writes and fetches nothing. See [Watching the project](watching.md). ([serve spec](https://github.com/mascah/grove/blob/main/grove/specs/serve/spec.md)) |
| `grove serve --addr <host:port>` | Serves on another loopback address, such as `127.0.0.1:8080`. |
| `GROVE_AT=<commit> grove <command>` | Reads the target at the commit named, a full ID or a name such as `origin/main`, in every command but `grove claim`, which reads the target it fetches; `grove archive` checks the fold from where the branch left that commit. Grove fetches and moves nothing for it. When it names no commit, Grove says `GROVE_AT names no commit of this repository`, reads nothing and exits non-zero. Unset or empty, the target is read as `target` under "grove.yaml" says. For a caller that fetches the target itself and runs Grove through skills, where it cannot add a flag. ([config spec](https://github.com/mascah/grove/blob/main/grove/specs/config/spec.md)) |
| `grove version` | Prints the version of Grove, such as `grove 0.1.0`. A build from a checkout prints a Go pseudo-version naming its commit, and `dev` when Go recorded none. |

Skills run these; you do not need to:

| Command | Prints the instructions to |
| --- | --- |
| `grove instructions explore` | Explore an idea with the user, recommending and asking only what would change the recommendation, with the project's specs and changes listed. |
| `grove instructions prototype "<question>"` | Answer the question with a throwaway experiment on a `prototype/<slug>` branch that is never merged, writing no Grove document ([prototype spec](https://github.com/mascah/grove/blob/main/grove/specs/prototype/spec.md)). |
| `grove instructions propose [--schema <name>] ["<description>"]` | Write a new change from the conversation or the description, after one round of questions, with the project's change schema or the one named; check it, then offer to merge it now or build it on this branch first ([propose spec](https://github.com/mascah/grove/blob/main/grove/specs/propose/spec.md)). |
| `grove instructions propose --unattended [--schema <name>] "<request>"` | Write a new change from the request with no one in the session, asking nothing, the round written as open questions, ending at a branch ready for review (see [Draft a change with no one in the session](running.md#draft-a-change-with-no-one-in-the-session)). The flag may also be the first word inside the quotes. |
| `grove instructions propose <change-id>` | Revise a drafted change; for a change in a cycle not done, re-plan that cycle on the same branch too. |
| `grove instructions plan ["<description>"]` | Write a new cycle of approved changes, titled by the agent, editing no change (see [Planning cycles](planning.md); [cycles spec](https://github.com/mascah/grove/blob/main/grove/specs/cycles/spec.md)). |
| `grove instructions plan <change-id>` | Write a new cycle whose only change is that approved change. |
| `grove instructions plan <cycle-id>` | Revise the cycle as the working tree holds it, setting `planned` to the target's commit. |
| `grove instructions implement <change-id>` | Build a change asking no one: build the best choice where it leaves one open, with a `Check:` line for the reviewer, block only a costly choice, revise the change on the branch where needed; record progress, and archive it when every task is done. The change may be approved, or a draft this working tree holds. Refuses a change that waits on one not archived as finished ([implement spec](https://github.com/mascah/grove/blob/main/grove/specs/implement/spec.md)). |
| `grove instructions implement --runner <change-id>` or `<cycle-id>` | The same, for a caller that delivers the work itself, such as a runner that reviews the branch before opening the pull request: the `rules.delivery.implement` lines are left out, and the session is told to push nothing, open no pull request and create no branch or worktree ([implement spec](https://github.com/mascah/grove/blob/main/grove/specs/implement/spec.md), "Delivery rules and a caller that delivers"). |
| `grove instructions implement <cycle-id>` | Build each change of the cycle this working tree has not archived, in build order, marked `unattended` or not, each in a fresh context by `grove instructions implement --runner <change-id>` where the harness has subagents, starting at once those that wait on nothing and share no file, else one at a time; the session archives and commits each and reports every `Check:` line first (see [Coordinating changes](coordinating.md), "Building a cycle"). |
| `grove instructions archive <change-id>` | Fold the change's specs into the maintained specs word for word, adding the change's line to each one's History, then run `grove archive`, fixing the specs and running it again if it refuses ([requirements spec](https://github.com/mascah/grove/blob/main/grove/specs/requirements/spec.md)). |

The instructions of `implement`, `archive` and `propose <change-id>` name
each of the change's documents by path, for the agent to read with its own
file tool, and print none of their text, so they do not grow with the
change. For an approved change, `implement` also names each document whose
copy in the working tree differs from the target's, with the
`git show <commit>:<path>` command that prints the approved text.

## Harnesses

Grove has six skills: explore, prototype, propose, plan, implement and
archive. `grove init` writes a file for each of them, for each harness
under `agents` in `grove.yaml`. It writes them as skills, or as commands
where the harness has commands. It also removes the files of skills Grove
no longer has, such as `grove-apply`.

How you type implement, and the other skills alike:

| Harness | `agents` key | As skills | As commands |
| --- | --- | --- | --- |
| Claude Code | `claude` | `/grove-implement` | `/grove:implement` |
| Codex | `codex` | `$grove-implement` | none |
| Cursor | `cursor` | `/grove-implement` | none |
| OpenCode | `opencode` | not typed; ask for `grove-implement` by name | `/grove-implement` |
| Pi | `pi` | `/skill:grove-implement` | `/grove-implement` |
| Hermes | `hermes` | `/grove-implement` | none |

Type the words a skill takes after its name, such as
`/grove-implement 261020-m4k8t`.

Where the files go, `<skill>` being the skill's name:

| Harness | Skills | Commands |
| --- | --- | --- |
| `claude` | `.claude/skills/grove-<skill>/SKILL.md` | `.claude/commands/grove/<skill>.md` |
| `codex`, `cursor`, `hermes` | `.agents/skills/grove-<skill>/SKILL.md` | none |
| `opencode` | `.agents/skills/grove-<skill>/SKILL.md` | `.opencode/commands/grove-<skill>.md` |
| `pi` | `.agents/skills/grove-<skill>/SKILL.md` | `.pi/prompts/grove-<skill>.md` |

Harnesses that share `.agents/skills/` share one copy of each skill. Commit
the files with your project.

Two harnesses read a project's files only once you trust it: in Hermes, run
`hermes skills trust` in the repository; in Pi, trust the project when it
asks, or with `/trust`.

The first `grove init` runs where there is no `grove.yaml`. It chooses the
harnesses from what the repository holds, each as skills:

- `.claude/` or `CLAUDE.md` gives `claude`.
- `.codex/` or `AGENTS.md` gives `codex`.
- `.cursor/` gives `cursor`.
- `.opencode/` or `opencode.json` gives `opencode`.
- `.pi/` gives `pi`.
- `.hermes/` gives `hermes`.

With none of these, it chooses `claude` and `codex`. It writes them under
`agents`, and says which it chose.

Later runs follow `agents` and nothing else. Each run writes every file of
the harnesses listed, overwriting edits to them. It also removes Grove's
files that `agents` no longer gives: those of a harness taken out, of a
form changed, or of a skill Grove no longer has. It looks only in the
places in the table above. There it removes only `grove-` folders and
files, and files in `.claude/commands/grove/`. Its message names each one
it removed. The
[init spec](https://github.com/mascah/grove/blob/main/grove/specs/init/spec.md) has the exact rules.

## grove.yaml

```yaml
root: grove
target: main
agents:
  claude: commands
  codex: skills
context: |
  Run go test ./... before saying a task is done.
  Every public API stays backwards compatible.
rules:
  documents:
    proposal:
      - List who is affected.
    tasks:
      - Every task names its test.
  skills:
    implement:
      - Commit after each task, naming its task ID.
  delivery:
    implement:
      - Push the branch and open a pull request with gh pr create.
```

| Field | Default | Meaning |
| --- | --- | --- |
| `root` | `grove` | The folder that holds `specs/`, `changes/` and `cycles/`. |
| `target` | `main` | The branch whose contents count as agreed, read at the newest commit both the local branch and this checkout's `origin/<target>` hold, or at the one that exists, fetching nothing, unless `GROVE_AT` names a commit (see "Terminal commands"). Merging into it approves; with an `origin`, once the merge is pushed. |
| `agents` | `claude` and `codex`, as `skills` | Each harness `init` writes Grove's skills for, and whether as `skills` or `commands` (see "Harnesses"). The first `init` chooses them. |
| `schema` | `default` | The change schema a new change has unless the owner names another while proposing. See "Change schemas". |
| `context` | empty | Instructions given to every skill, so they reach agents working through Grove and no other session; project facts every session needs stay in `CLAUDE.md` or `AGENTS.md`. |
| `rules` | none | Extra lines for Grove's instructions. Under `documents`, for one kind of document, given when that document is written: `proposal`, `change-spec`, `tasks`, `implementation`, `spec`, and those of the project's own schemas. Under `skills`, for one skill, given with its instructions: `explore`, `prototype`, `propose`, `plan`, `implement`, `archive`. Under `delivery`, by the same skills, how the work leaves the working tree, such as pushing and opening a pull request; given after the skill's rules, and left out by `instructions implement --runner` |

`grove check` reports a field or a `rules` key that Grove does not know.
Other commands ignore it. A `rules.skills.apply` key is from before apply
became part of implement; `grove check` says its lines go under
`rules.skills.implement`. `grove check` also reports a harness under
`agents` that Grove does not know, or a form that harness does not have.
`init` stops at either.

`context` and `rules` add to Grove's own instructions; they cannot remove
or replace them. Short rules work better than long ones. When you correct
`/grove-implement`, or it finds something, in a way that would apply to
future work, its report may name one line for them, and it adds the line
only if you agree in the session. The
[config spec](https://github.com/mascah/grove/blob/main/grove/specs/config/spec.md) has the exact rules for `context`.

Grove's skills commit nothing unless you ask in the conversation or a rule
asks, as `implement` does above. Keep how the work is delivered under
`delivery` rather than `skills`: a session that should only commit, such
as one a runner starts, then never sees it.

## Change schemas

A change schema says what a change consists of and how each skill goes.
It lists kinds of document, each with a path, a template and a guide. For
each skill, it gives the skill's guide and the kinds of document it
writes. Grove has two built-in
schemas ([schemas spec](https://github.com/mascah/grove/blob/main/grove/specs/schemas/spec.md)): `bugfix`, for behavior that is wrong (see "Grove's bugfix"), and
`default`, the software change [Concepts](concepts.md) describes:

| Kind | Path, under the root | Written by |
| --- | --- | --- |
| `proposal` | `changes/<change>/proposal.md`, the change's main document | propose, implement |
| `change-spec` | `changes/<change>/specs/<capability>/spec.md` | propose, implement |
| `tasks` | `changes/<change>/tasks.md` | propose, implement |
| `implementation` | `changes/<change>/implementation.md` | implement, archive |
| `spec` | `specs/<capability>/spec.md`, a maintained spec | archive |

A schema's folder holds `schema.yaml`, a folder for each kind of document,
`documents/<kind>/` with its `template.md` and `guide.md`, and the guide for
each skill, `skills/<skill>.md`.

Some things a schema cannot change:

- Grove's skills, and what Grove requires of each. A skill's instructions
  give those first, such as propose asking at most five decisions in one
  round before it writes.
- That a merge approves a change.
- A change's `.grove.yaml`.
- How progress is recorded. Each task is a `T-NN` heading in `tasks.md`.
  It names the files it touches under `Files:`, one backticked path per
  bullet or, as before, separated by commas on one line; a path ending in
  `/` names a folder and every file under it. It names the interfaces it
  produces on an `Interfaces:` line. An optional `Delegated:` line names
  choices and paths the implementer may take without asking the owner;
  Grove does not read it. A task's `Also changed:` lines in
  `implementation.md` name each other file the implementer changed for
  it, because the task needed it or made it false, and why. A task's
  `Found:` lines name work outside the change that the implementer saw
  and did not do; Grove does not read them. A task's status is a `Status:` line in
  `implementation.md`, which `grove archive` reads.

So every schema has `tasks` and `implementation` at those paths, and keeps
the `Status:` lines of Grove's implementation template. Every schema has
one kind with `metadata: changes/<change>/.grove.yaml`: the change's main
document. No other kind has `metadata`. Every other kind is in the change
folder, except `spec`.

To add lines to Grove's instructions rather than replace a file, use `rules`
in `grove.yaml`.

### Your own files for default

To change one of `default`'s files, put your own at the same path under
`grove/schemas/default/`, such as `grove/schemas/default/documents/tasks/template.md`.
It replaces Grove's file whole. Every file you do not put there stays
Grove's, including later improvements to it. A skill's instructions include
the guides and templates it uses, so `grove instructions propose "x"` shows
the proposal, change-spec and tasks templates to start from.

Before printing a template, Grove fills in these values. Put them back
where you copy one.

- `{{change}}`: the change's ID.
- `{{title}}`: its title, once it has one.
- `{{created}}`: when it was created.
- `{{schema}}`: its schema.
- `{{base}}`: the target's commit, shortened to seven characters.
- `{{commit}}`: the target's full commit.

### A schema of your own

A project adds a schema in `grove/schemas/<name>/`, with a `schema.yaml`
that names only what differs from `default`, such as a schema for changes
too small for change specs:

```yaml
description: A small change with no change specs.
skills:
  propose:
    writes: [proposal, tasks]
```

| Field | Meaning |
| --- | --- |
| `description` | One line saying which work the schema is for, shown when the agent offers the project's schemas. |
| `documents` | The kinds of document, as a list of `kind`, `path`, `template`, `guide` and, for the main document, `metadata`. Given, it replaces `default`'s list whole. |
| `skills` | For a skill, such as `propose`, its `guide` and the kinds it `writes`. A field or skill left out is `default`'s. |

Each file the schema needs comes from `grove/schemas/<name>/`, else from
`grove/schemas/default/`, else from Grove's `default`. So a file of your
own for `default` is also your other schemas' file, unless they have
their own.

A change has a schema, which its `.grove.yaml` names as `schema`. It keeps
that schema: revising, implementing and archiving the change use it. A
change without one has `default`. To change a change's schema, edit its
`.grove.yaml`.

A new change has `grove.yaml`'s `schema`, unless the owner says which kind
of work it is while exploring or proposing. For that, the instructions
list the project's schemas, Grove's two first. The agent suggests
`bugfix` when the owner describes behavior that is wrong. Once the owner
confirms a schema, the agent asks for `grove instructions propose
--schema <name>`.

Schemas are shared by copying their folder.

`grove check` reports these mistakes in a schema:

- an unknown field in its `schema.yaml`;
- a kind a skill writes that the schema does not list;
- a file it names that is in none of its places;
- a file in its folder that it does not use, often a misspelled path;
- `tasks` or `implementation` missing or moved;
- a `schema` in `grove.yaml` or a change's `.grove.yaml` that names no
  schema.

Grove builds no skill's instructions from a schema with one of these
mistakes, except the unknown field and the unused file.

### Grove's bugfix

`bugfix` is for fixing behavior that is wrong. Every project has it, with
no file to write. It keeps `default`'s kinds and each skill's `writes`, and
has its own description, propose guide, and proposal template and guide:

- **Proposal.** Its sections are Observed, Expected, Reproduction, The
  requirement it breaks and Open questions.
- **Propose guide.** Reproduce the bug first, keeping the command and what
  it printed. If a maintained requirement says what should happen, cite it
  and write no change spec: what is agreed does not change. If none covers
  the behavior, ask in the round whether the corrected behavior should
  become agreed, and write a change spec that ADDs it only if the owner
  says yes. If the maintained spec itself is wrong, it is not a bug but a
  `default` change. The first task adds a test that reproduces the bug and
  fails before the fix.

`grove instructions propose --schema bugfix "x"` shows its files as a
session gets them. Each file comes from the first of these places that
has it, and each field of its `schema.yaml` from the first that gives it:

1. `grove/schemas/bugfix/`
2. Grove's `bugfix`
3. `grove/schemas/default/`
4. Grove's `default`

So to replace one of its files, put yours at the same path under
`grove/schemas/bugfix/`, such as
`grove/schemas/bugfix/documents/proposal/template.md`. The rest stay
Grove's. A file of your own for `default`, such as a tasks template,
reaches `bugfix` too, unless `grove/schemas/bugfix/` has its own.

## Files

```text
grove.yaml
grove/
  schemas/<name>/
    schema.yaml
    documents/<kind>/template.md, guide.md
    skills/<skill>.md
  specs/<capability>/
    spec.md
  changes/<id>-<slug>/
    .grove.yaml
    proposal.md
    specs/<capability>/spec.md
    tasks.md
    implementation.md
  changes/archive/<id>-<slug>/
  cycles/<id>-<slug>.md
```

A folder under `specs/` is a maintained spec when it holds `spec.md`
([maintained-specs spec](https://github.com/mascah/grove/blob/main/grove/specs/maintained-specs/spec.md)).
Its ID is the folder's name. Its title is the file's first `# ` heading;
`grove check` reports a spec with none. Its description, in each skill's
project index, is the first sentence of its `## Purpose`. A spec has no
`.grove.yaml`. `grove check` reports one left in a spec folder as no
longer read, until it is deleted.

A folder under `changes/` is a change when it holds a `.grove.yaml`. Its
ID is the start of the folder's name. `grove check` reports a change
without its main document: its schema's, which is `proposal.md` in
`default`. The main document starts with the change's title as its
heading, and `grove check` reports one whose first heading is not `# `
and the title. A change's other files have no metadata: their folder
names their change.

A change's `.grove.yaml` holds:

- `title`;
- `created`, when it was created;
- `schema`;
- `base`, the full commit of the target it was proposed from;
- optionally `description`, one line shown in lists;
- optionally `depends_on`, the IDs of the changes it waits on (see
  [Coordinating changes](coordinating.md));
- optionally `requests`, a list of what asked for the change, such as an
  issue's URL, which `grove changes --json` prints and from which Grove
  reads nothing else ([changes spec](https://github.com/mascah/grove/blob/main/grove/specs/changes/spec.md)).

Propose writes it from Grove's template.

A cycle file's name starts with its ID and ends `.md`. It starts with its
fields, as YAML between two lines of `---`:

- `title`;
- `created`, when it was created;
- optionally `goal`, one line;
- `changes`, the IDs of the approved changes in it;
- optionally `depends_on`, the IDs of the cycles it follows;
- `planned`, the full commit of the target its plan read;
- optionally `unattended: true`, which hands it to `grove claim` (see
  [Planning cycles](planning.md)).

Below the fields are the notes its plan wrote, free Markdown with no title
heading, or nothing. Grove reads none of them and prints them with the
file; a change's own documents hold over them.

A project whose cycle files still end `.yaml` has no cycles until they are
converted: Grove reads no cycle from a `.yaml` file, and `grove check`
reports each one, done or not, saying a cycle file is Markdown now and to
rename it to `<name>.md` and put its fields between two lines of `---`. To
convert one, rename it to `.md`, add a line of `---` above its fields and
another below, change nothing else, and merge the commit. Its `planned`
holds, so the plan stays fresh, and `grove claim` claims it as before.

Grove no longer reads `needs_human`: `grove check` reports it as an
unknown field. Delete the key and its entries.

The change folder above is `default`'s. `schemas/` holds the project's own
change schemas (see "Change schemas").
