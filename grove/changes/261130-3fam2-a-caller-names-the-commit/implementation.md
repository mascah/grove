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

Status: not started

### T-03 — The reference, the guide to the project as data, the template and the walkthrough

Status: not started

## Scenarios

## Reconciliation
