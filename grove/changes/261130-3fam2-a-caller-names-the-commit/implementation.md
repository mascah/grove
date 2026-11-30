# Implementation: A caller names the commit Grove reads, and the project value says what each change plans

<!-- Progress on change 261130-3fam2, written by whoever implements it. It is not
part of what was approved and does not amend it. If the owner drops the change,
write "Status: dropped" here with their reason. -->

## Tasks

### T-01 — Every read but claim's uses the commit `GROVE_AT` names

Status: done

`project.target` in `internal/cli/project.go` gives the commit every read of
the target's documents but claim's is at: `atNamed`, the commit `GROVE_AT`
names, or else `gitx.ResolveBranch` as before. `agreed`, the project value,
`check`'s base and plan checks and the page's `/api/doc` go through it.
`check` and `serve` resolve `GROVE_AT` first, so a bad one fails before
anything is read, and `archive` takes it as the commit `fold` measures
from, or else `refs/heads/<target>`. `gitx.Commit` (the old `resolve`,
exported) resolves a revision to a commit. `internal/cli/claim.go` is
unchanged. The config spec's Purpose ends with the sentence the proposal
gives.

Checks: `TestGroveAt` in `internal/cli/walkthrough_test.go` passes; it
fails when archive's unnamed case uses `project.target` instead of the
local branch (tried by hand). `TestOriginTarget` still passes. `go test
./...` passes.

Check: `GROVE_AT` takes any revision Git resolves to a commit, a full ID or
a name such as `origin/main`, whatever its relation to the target, as the
open question recommends; Grove checks no ancestry.
Check: `grove archive` measures from the commit `GROVE_AT` names, and from
the local target branch when it is unset or empty, as the open question
recommends.
Check: `grove claim` ignores `GROVE_AT` rather than refusing, as the open
question recommends.
Check: the failure reads `GROVE_AT names no commit of this repository:
"<value>"`, one sentence.

### T-02 — The project value gives task files, capabilities, requests and a cycle's readiness

Status: done

`doc.Task.Files` is now `files` in JSON, omitted when empty. `doc.Meta`
gains `Requests` (`requests`), and `parse` in `internal/doc/meta.go` takes
it as a sequence of non-empty strings, reporting anything else with the
line of its key; `loadChange` accepts it, and a cycle file does not.
`pageChange` gains `capabilities` (`Change.Capabilities()`), and
`pageCycle` gains `ready`, which is true when `runnable` finds nothing
against the cycle, before `busy` reads `grove/runs`. `claimable`, `verdict`
and `runs` are as they were. `internal/cli/page.html` is unchanged. The
changes spec's Boundaries open with the sentence the proposal gives.

Checks: `TestRequests` in `internal/doc/doc_test.go` (two strings, a
scalar, an empty list, a list holding an empty string) and in
`internal/cli/walkthrough_test.go`, `TestServe` (cycles K, M and N, and K
in flight), `TestGroveAt` (T-01's files at an earlier commit) and
`TestCheck` all pass. `go test ./...` passes.

Check: `requests: []` is accepted and gives no `requests` key; the spec
asks for "a list of strings none of them empty", which an empty list is,
though `depends_on` refuses one.
Check: a task in the value's `branches` rows gains `files` too, since it is
the same `doc.Task`, as the open question recommends.
Check: the unknown-field message for a change's `.grove.yaml` now lists
`requests` among the fields it takes, so `TestCheck`'s expected line
changed.

### T-03 — The reference, the guide to the project as data, the template and the walkthrough

Status: not started

## Scenarios

## Reconciliation
