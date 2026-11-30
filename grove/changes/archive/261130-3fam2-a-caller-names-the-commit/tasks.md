<!-- Each task is a section headed "## T-NN — title". IDs are never
renumbered or reused. -->

## T-01 — Every read but claim's uses the commit `GROVE_AT` names

Result: with `GROVE_AT` set, `grove` given no command, `grove changes`,
`grove specs`, `grove check`, `grove review`, `grove serve` and every
`grove instructions` read the target at the commit it names, `grove
archive` measures from it, and each fails in one sentence when it names
none; unset or empty, each does as it does today.

Files:
- `internal/cli/project.go`
- `internal/cli/serve.go`
- `internal/cli/check.go`
- `internal/cli/archive.go`
- `internal/gitx/gitx.go`
- `internal/cli/walkthrough_test.go`
- `grove/specs/config/spec.md`

Interfaces: the environment variable `GROVE_AT`; one function in
`internal/cli` gives the commit the target's documents are read at, and
every such read but `claim`'s goes through it.

Constraints:
- `internal/cli/claim.go` is unchanged, and no command gains a flag.
- With `GROVE_AT` unset or empty, `grove archive` still finds where the
  branch left the target from the local target branch alone, not from the
  commit the other commands read.
- The variable is read in `internal/cli`; Git runs only in
  `internal/gitx` (`CLAUDE.md`, "Layout").
- The failure is one sentence (`CONSTITUTION.md` rule 14).
- The last sentence of the config spec's Purpose becomes what the
  proposal gives under "The text around the requirements".

Acceptance:
- On the fixture, each scenario of the config change spec's "Read the
  target at the commit a caller names", "Archive measures from the commit
  a caller names" and "Read the target as origin holds it" passes in
  `internal/cli/walkthrough_test.go`.
- With `GROVE_AT` naming a commit, `grove changes --json` and the
  `/api/project` of a `grove serve` started with it give the same object
  but for `read`, and its `commit` is the commit named.
- `just check` passes.

## T-02 — The project value gives task files, capabilities, requests and a cycle's readiness

Result: `grove changes --json` and `/api/project` give each task's
`files`, each change's `capabilities` and `requests`, and each cycle's
`ready`; a change's `.grove.yaml` takes `requests`, which `grove check`
reads as a list of strings and nothing gates on.

Files:
- `internal/doc/doc.go`
- `internal/doc/meta.go`
- `internal/doc/doc_test.go`
- `internal/cli/serve.go`
- `internal/cli/walkthrough_test.go`
- `grove/specs/changes/spec.md`

Interfaces: in the project value, `tasks[].files`, `capabilities` and
`requests` on a change and `ready` on a cycle; in a change's
`.grove.yaml`, the optional field `requests`.

Constraints:
- The value loses and renames no field: `claimable`, `verdict` and `runs`
  stay as they are.
- `internal/cli/page.html` is unchanged.
- `requests` is read by `grove check` and the project value and by
  nothing else (`CONSTITUTION.md` rules 7 and 10); a cycle file takes no
  `requests`.
- The first sentence of the changes spec's Boundaries becomes what the
  proposal gives under "The text around the requirements".

Acceptance:
- On the fixture, each scenario of the changes change spec's three
  requirements passes in `internal/cli/walkthrough_test.go`.
- Every scenario of the changes spec's "Print the project as data" and of
  the serve spec still passes unchanged.
- A direct test in `internal/doc` covers `requests`: a list of two
  strings, a scalar, an empty list and a list holding an empty string.
- `just check` passes.

## T-03 — The reference, the guide to the project as data, the template and the walkthrough

Result: the documentation says how a caller names the commit and what the
new fields hold, the `.grove.yaml` template shows `requests`, and the
walkthrough runs both.

Files:
- `docs/reference.md`
- `docs/coordinating.md`
- `internal/instruct/metadata/change.grove.yaml`
- `dev/walkthrough.md`
- `internal/cli/walkthrough_test.go`

Acceptance:
- `docs/reference.md` says, with the terminal commands, that `GROVE_AT`
  names the commit every command but `grove claim` reads the target at,
  what happens when it names none, and links the config spec; and lists
  `requests` among the optional fields of a change's `.grove.yaml`, saying
  Grove prints it and reads nothing else from it.
- The JSON example in `docs/coordinating.md`, "The project as data", shows
  a task's `files`, a change's `capabilities` and `requests`, and a
  cycle's `ready`, and its text says a change's own `files` are its
  documents.
- The template `grove instructions propose` prints for `.grove.yaml` has
  one commented line for `requests`, marked optional.
- `dev/walkthrough.md` has a step that reads the fixture at an earlier
  commit with `GROVE_AT` and one that adds `requests` to a change and
  reads it back from `grove changes --json`, and
  `internal/cli/walkthrough_test.go` follows both.
- `just check` passes, with the instruction text within its budget.
