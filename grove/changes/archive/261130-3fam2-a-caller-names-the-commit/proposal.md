# A caller names the commit Grove reads, and the project value says what each change plans

<!-- A proposal describes future work. It becomes approved future work when it
is merged into the target branch, which says nothing about implementation.
There is no status or approval field to maintain. -->

## Problem

A runner that keeps its own record of attempts cannot get from Grove what
it needs to decide what to build next. The runner here is Tend, the
owner's orchestrator, which runs Grove's skills in worktrees of one clone.
Its owner decided on 2026-11-29 that Tend keeps its own claim ledger and
stops calling `grove claim`
([mascah/tend#64](https://github.com/mascah/tend/pull/64), changes
261130-m5r67 and 261130-kq47p there).

- **Grove reads a commit the caller cannot choose.** Every read but
  `claim`'s takes the newest commit the local target and `origin/<target>`
  both hold (config spec, "Read the target as origin holds it";
  `ResolveBranch` in `internal/gitx/gitx.go` at 712fefd). A clone whose
  local target is behind origin reads the older commit, however lately it
  fetched.
- **So the runner moves a branch to be read.** Tend fast-forwards the
  clone's local target before each run, and leaves it where the target
  is checked out with uncommitted changes (`syncTarget` in `main.go`,
  mascah/tend at 88f3c73, whose comment says: "Grove reads the local
  target, so without this a change or cycle merged on GitHub stays
  unseen"). The agents'
  sessions cannot be handed a flag either: they run Grove through skills,
  which run `grove instructions <skill>` as written.
- **No read reaches an earlier commit.** Whether a new piece overlaps an
  attempt under way should be judged against what that attempt was claimed
  to build, the target as it was then. Nothing asks Grove for that.
- **The JSON leaves out what overlap is computed from.** `Task.Files` and
  `Change.Touches` are `json:"-"` (`internal/doc/doc.go` at 712fefd); a
  change's `files` in the value are its own documents. The value gives
  only the conclusion, `claimable` and `verdict`, and only against
  `grove/runs`.
- **A cycle's readiness is one answer with the claims folded in.** `value`
  in `internal/cli/serve.go` at 712fefd gives a cycle `claimable` only
  when it can be built and nothing on `grove/runs` is in its way, and
  `verdict` holds whichever reason came first. A caller with its own
  ledger cannot read "can be built" by itself.
- **A change cannot say what asked for it.** A change's `.grove.yaml`
  takes six fields and `grove check` reports any other (`parse` in
  `internal/doc/meta.go` and `loadChange`'s call of it in
  `internal/doc/doc.go` at 712fefd). A runner that drafts a change from an
  issue, and wants the pull request that builds it to close that issue,
  has to keep the link somewhere Git does not hold.

## Intended outcome

A caller sets `GROVE_AT` to a commit and every Grove command but `claim`
reads the target there: the project value, the instructions a skill
prints, `check`, `review` and `archive`. The caller fetches; Grove moves
and fetches nothing. `grove changes --json` gives, beside what it gives
today, the files each task names, the capabilities each change has a
change spec for, the requests a change names, and whether each cycle can
be built whatever `grove/runs` records. A change's `.grove.yaml` may list
the requests it answers; Grove prints them and reads nothing else from
them. Nothing is removed, so a caller of `grove claim` sees no difference.

## Scope

### In scope

- `GROVE_AT`, read by every command that reads the target except `grove
  claim`.
- Four additions to the project value: `files` on a task, `capabilities`
  and `requests` on a change, `ready` on a cycle.
- `requests` as an optional field of a change's `.grove.yaml`, checked by
  `grove check` as a list of strings.
- The reference, the guide's example of the project value, the
  `.grove.yaml` template and the walkthrough.
- `CONSTITUTION.md` rules 3, 4 and 7, amended in the pull request that
  proposes this change, with no code in it.

### Out of scope

- Removing `grove claim`, the branch `grove/runs`, the gates of
  `CONSTITUTION.md` rule 10 that rest on them, and `claimable`, `verdict`
  and `runs` in the value. That is a later change, once the runner's own
  ledger has shipped.
- A `--at` flag on any command.
- `grove claim` reading `GROVE_AT`.
- Grove fetching, validating or following a request, or gating on one.
- `requests` on a cycle.
- Showing the new fields on the page `grove serve` serves, or in the
  lines `grove changes` prints.
- Whether cycles stay in Grove, which Tend's design review left open.

## Decisions

Accepted in the round before writing (the owner: "yes to all"):

1. **Two Grove changes, this one only adding.** Asked: "Two Grove changes,
   this one only adding?" Reason: Tend 0.7 on the runner still calls
   `grove claim`, so removing `claim` and `grove/runs` waits until Tend's
   ledger has shipped.
2. **The commit is named with an environment variable, `GROVE_AT`, that
   every read honors.** Asked: "Name the commit with an environment
   variable, `GROVE_AT=<commit>`, that every read honors?" Reason: Tend's
   agents run Grove through skills, where Tend cannot add a flag. The
   owner gave up a `--at` flag by this answer.
3. **`requests` is a list of strings Grove does not interpret and gates on
   nothing.** Reason: the runner writes each request's URL, and Grove only
   prints it.
4. **The JSON gains each task's files, each change's capabilities, and
   whether a cycle is ready apart from claims, with nothing removed.**
   Reason: the runner can then compute overlap itself, and today's callers
   keep what they read.
5. **The constitution's rule on which commit Grove reads is amended in the
   same pull request.** Reason: the rule and what it allows are read
   together. The pull request holds no code, as the constitution asks of a
   change to it.

Earlier, on Tend's side (mascah/tend#64, design review section 20.10): the
claim ledger moves from Grove to Tend. This change is what Grove gives
Tend for that, and decides nothing about it.

## The text around the requirements

Archive replaces requirements, not the text around them, so the tasks
write it.

T-01: the last sentence of the config spec's Purpose becomes:

> The `target` in `grove.yaml` is read as this checkout and origin both
> hold it, or at the commit its caller names in `GROVE_AT`.

T-02: the first sentence of the changes spec's Boundaries becomes:

> This covers `grove changes`, `grove changes --json`, the `requests`
> field of a change's `.grove.yaml` and `grove archive`'s refusal of a
> change that is neither finished nor dropped.

## The constitution

Amended in this pull request, in a commit of its own:

- Rule 3: Grove reads `tasks.md` "to report each task's status and the
  files it names in the project value".
- Rule 4: the target is read at the commit both hold, "or, where its
  caller names a commit in `GROVE_AT`, at that commit; `claim` reads the
  target it fetches".
- Rule 7: "A change may name the requests it answers in `requests`, which
  Grove prints and reads nothing else from."

## Open questions

None must be answered before review. These can wait:

- **What may `GROVE_AT` name?** Recommended: any revision Git resolves to
  a commit of the repository, a full ID or a name such as `origin/main`,
  whatever its relation to the target branch; the value's `commit` says
  which commit was read. Reason: the caller reads an attempt's earlier
  claim commit as readily as the newest, and Grove checking ancestry would
  be a gate no step needs. Decides T-01.
- **Does `grove archive` measure from the commit named?** Recommended:
  yes, as the config change spec's "Archive measures from the commit a
  caller names" says. Reason: archive finds where the branch left the
  target from the local target branch alone (`fold` in
  `internal/cli/archive.go` at 712fefd). In a clone whose local target is
  never moved, that point falls ever further back, and a maintained spec
  reconciled or split on the target since then would make archive refuse
  a correct fold. With `GROVE_AT` unset archive measures as it does
  today, since a local target ahead of origin is a state the other reads
  step back from and archive must not. Decides T-01.
- **Should `grove claim` refuse while `GROVE_AT` is set, in place of
  ignoring it?** Recommended: ignore it. Reason: `claim` fetches the
  commit it reads, a caller that names commits does not call it, and the
  later change removes it. Decides T-01.
- **Does a task in the value's `branches` rows gain `files` too?**
  Recommended: yes, since it is the same type as a change's task
  (`CONSTITUTION.md` rule 15). Decides T-02.
- **Does the `.grove.yaml` template show `requests`?** Recommended: yes,
  as one commented line beside `depends_on`'s, so that an agent drafting
  from a request finds the field. The instruction text is 8,492 words of
  9,000 at 712fefd. Decides T-03.
- **Routine choices inside the agreed approach:** the wording of the two
  new messages, each one sentence; the name and place of the function
  that gives the commit; the tests' names; which fixture commit the
  walkthrough reads. Recommended: the implementer chooses. Decides T-01,
  T-02 and T-03.
- **When is this released?** Tend's ledger change pins a Grove release in
  its CI, so it waits for the release that holds this. Decides no task.

## Related documents

- Requirements: [specs/config/spec.md](specs/config/spec.md),
  [specs/changes/spec.md](specs/changes/spec.md)
- Tasks: [tasks.md](tasks.md)
