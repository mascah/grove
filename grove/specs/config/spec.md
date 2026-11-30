# Config

## Purpose

The `context` in a project's `grove.yaml` is instructions the owner gives
every skill, so they reach agents working through Grove, including a
session started on a claimed cycle, and no other session. The `target`
in `grove.yaml` is read as this checkout and origin both hold it, or at
the commit its caller names in `GROVE_AT`.

## Boundaries

This covers `context` in `grove.yaml`: how instructions show it, and how
`grove check` and `grove init` treat it. `target` is covered below; the
rest of `grove.yaml` has no maintained spec yet; `docs/reference.md` explains it. Project facts every session needs belong
in `CLAUDE.md` or `AGENTS.md`, which Grove does not read.

## Requirements

### Requirement: Give context to every skill

Where `grove.yaml` on the target holds a non-empty `context`, the system
shall print it, under a "Project context" heading before what Grove
requires of the skill, in the instructions of every skill.

#### Scenario: Building a claimed cycle

- GIVEN the target's `grove.yaml` holds `context: Run python3 -m unittest
  before saying a task is done.`
- WHEN `grove instructions implement <change-id>` runs, as
  the session started on a claimed cycle does for each of its members
- THEN its output has a "Project context" section with that line, before
  "What Grove requires of implement"

#### Scenario: No context

- GIVEN `grove.yaml` holds no `context`
- WHEN `grove instructions propose` runs
- THEN its output has no "Project context" section

### Requirement: Check knows context

The system shall accept `context` in `grove.yaml` as a known field in
`grove check`, and `grove init` shall write it, empty, with a comment
saying what it is for.

#### Scenario: Checking a project with context

- GIVEN `grove.yaml` holds `context`
- WHEN the owner runs `grove check`
- THEN it reports no unknown field for `context`

### Requirement: Read the target as origin holds it

When a command reads the branch `grove.yaml` names as `target` and
`GROVE_AT` is not set or is empty, the system shall read it at the newest
commit that both the local branch and the checkout's
`refs/remotes/origin/<target>` hold, or at whichever of the two exists
when only one does, fetching nothing.

#### Scenario: Proposed from a local main that is ahead

- GIVEN two clones of one origin, and in the first the local `main` holds
  a commit that origin's `main` does not
- WHEN its owner proposes a change on a branch there and the branch is
  squash-merged into origin's `main`
- THEN the change's `base` is the commit origin's `main` held, and in the
  second clone, after a pull, `grove check` reports nothing for the change

#### Scenario: A checkout with no local target branch

- GIVEN a checkout whose `origin/main` was fetched and which has no local
  `main`, as a pull-request job's checkout is
- WHEN `grove check` or `grove changes` runs
- THEN it reads the target at `origin/main` and reports as a clone with a
  local `main` at that commit would

#### Scenario: A local merge not yet pushed

- GIVEN the local `main` holds a change's folder that `origin/main` does
  not
- WHEN `grove changes` runs
- THEN the change is not listed, and is listed once `main` is pushed

#### Scenario: No remote

- GIVEN a repository with no `origin`
- WHEN any command reads the target
- THEN it reads the local branch, as before this change

#### Scenario: The variable is empty

- GIVEN `GROVE_AT` is set to the empty string
- WHEN `grove changes` runs
- THEN it reads the target as it does with `GROVE_AT` unset

### Requirement: Read the target at the commit a caller names

Where the environment variable `GROVE_AT` names a commit of the
repository, the system shall read the target at that commit in every
command but `grove claim`, whatever the local branch and origin hold,
fetching nothing; and where it is set and names no commit, the system
shall say so, read nothing and exit non-zero.

#### Scenario: A local target that is behind

- GIVEN a clone whose local `main` is at commit A and whose fetched
  `origin/main` is at commit B, which approves change C
- WHEN `grove changes` runs, then `GROVE_AT=<B> grove changes`
- THEN the first lists no C, and the second lists C as approved

#### Scenario: Instructions in a worktree of that clone

- GIVEN that clone, and a worktree of it on a branch made from B
- WHEN `GROVE_AT=<B> grove instructions implement --runner <C>` runs in
  the worktree
- THEN it prints the instructions to build C as `main` holds it at B

#### Scenario: An earlier commit

- GIVEN the target holds change C archived, and its earlier commit A holds
  C approved, with T-01 naming `ledger/cli.py`
- WHEN `GROVE_AT=<A> grove changes --json` runs
- THEN `commit` is A, C's `state` is `approved`, and C's T-01 has `files`
  `["ledger/cli.py"]`

#### Scenario: No such commit

- WHEN `GROVE_AT=nonesuch grove check` runs
- THEN Grove says `GROVE_AT` names no commit, reports nothing else and
  exits non-zero

#### Scenario: Claim reads what it fetches

- GIVEN `GROVE_AT` names an earlier commit of the target, which does not
  hold approved change C
- WHEN `grove claim <C>` runs
- THEN C is claimed from the fetched target, as the runs spec says

### Requirement: Archive measures from the commit a caller names

Where `GROVE_AT` names a commit, the system shall, in `grove archive`,
take as where the branch left the target the newest commit that `HEAD`
and that commit both hold; and where `GROVE_AT` is not set or is empty,
the newest that `HEAD` and the local target branch both hold.

#### Scenario: A local target that is behind

- GIVEN a clone whose local `main` is at commit A and whose fetched
  `origin/main` is at commit B, B holding change D archived as finished
  where A does not, and a worktree on a branch made from B that has built
  change C
- WHEN `GROVE_AT=<B> grove archive <C>` runs in the worktree
- THEN the fold is compared with the maintained specs as B holds them and
  what C gives, and D is not counted as archived on the branch

#### Scenario: A local target ahead of origin, no commit named

- GIVEN origin's `main` is at commit A, the local `main` is at commit B,
  where a maintained spec was reworded since A, and a branch made from B
  has built change C
- WHEN `grove archive <C>` runs with `GROVE_AT` unset
- THEN the fold is compared with the maintained specs as B holds them, as
  before this change

## Known discrepancies

None recorded.

## Open questions

None.

## History

- [261023-cnnhm](../../changes/archive/261023-cnnhm-restore-context/) Restore context in grove.yaml
- [261023-g0a3h](../../changes/archive/261023-g0a3h-implement-builds-unattended/) Implement builds unattended, and apply goes
- [261108-jpg8n](../../changes/archive/261108-jpg8n-claim-replaces-run/) grove claim replaces grove run, with attempt records on a branch
- [261109-0arqh](../../changes/archive/261109-0arqh-target-as-origin-holds-it/) The target is what this checkout and origin both hold
- [261114-zpgx9](../../changes/archive/261114-zpgx9-implement-ends-at-a-branch-ready-for-review/) Implement ends at a branch ready for review
- [261130-3fam2](../../changes/archive/261130-3fam2-a-caller-names-the-commit/) A caller names the commit Grove reads, and the project value says what each change plans
