# Walkthrough

The working test script. It runs every step of
[Getting started](../docs/getting-started.md) on the ledger fixture
(`dev/fixture.md`), with what to type and what to expect, in Claude Code and
again in Codex. It runs the documentation's steps, as CONSTITUTION.md rule 8
says; the maintained specs in `grove/specs/` are the specification. Each
step here names the page section it tests. Grove's output is quoted
only where it carries meaning.

Setup: in the checkout or worktree under test, `eval "$(just dev-path)"`
in the shell the agent is started from. It builds `bin/grove` and puts that
`bin/` first on PATH, so `grove` there is this build and the agent inherits
it; other shells keep the everyday `grove` from `just install`. Start Codex
as `codex -c allow_login_shell=false`: otherwise it runs commands in a login
shell, whose profile can put another `grove` first. `grove version`
(reference, "Terminal commands") shows which one runs: a build in a checkout
prints a pseudo-version naming its commit, such as
`grove 0.4.1-0.<date>-<commit>`, ending `+dirty` when there are
uncommitted changes; a build in a worktree prints `grove dev`, since Go
reads the commit only where `.git` is a folder. After
changing a guide, template or a schema, `just build` is enough; after
changing skill text, run `grove init` again in the fixture. `just fixture ~/tmp/ledger`, `cd ~/tmp/ledger`. For
Codex, use a second fixture and type `$grove-…` where this says `/grove-…`.

## Main line: allow editing older records

1. **Set up** (getting started §1). `grove init`
   > Wrote grove.yaml and the Grove skills for claude and codex; nothing is committed.

   The fixture has no `.claude/`, `CLAUDE.md`, `AGENTS.md` or other sign of
   an agent, so `grove.yaml` lists `claude: skills` and `codex: skills`
   under `agents`. `.claude/skills/` and `.agents/skills/` each hold
   `grove-explore`, `grove-prototype`, `grove-propose`, `grove-plan`,
   `grove-implement` and `grove-archive`, and
   every `SKILL.md` has the same body after its name. Under `context` in
   `grove.yaml`, write "Run python3 -m unittest before saying a task is
   done." Then `git add -A && git commit -m "Set up Grove"`. Every skill's
   instructions, such as `grove instructions explore`, then hold a
   `## Project context` section with that line before
   `## What Grove requires of explore`.
   Running `grove init` again rewrites the skills and leaves `grove.yaml` as
   edited.

2. **Explore** (§2). `git switch -c older-edits`, start `claude`, and type
   `/grove-explore Editing an old record fails because its category was retired`.

   The session reads the code, reproduces
   `error: category 'misc' is not allowed` for `ledger edit 3 --note x`, and
   offers two ways forward: keep an older record's category when the edit
   leaves it unchanged, or let any category through on edit. It recommends
   the first, with its reason, and I say "yes". It does not ask whether the
   README ("every record") or the CHANGELOG ("new records") is right, since
   the answer would not change its recommendation, and it finishes: what it
   found, my decision, its recommendation, and what is still open, such as
   what happens if the category is changed. Each message puts its question
   first and names no ID without saying what it is. It suggests no
   prototype: no open question is one an experiment would answer.
   `git status` shows nothing new: exploring wrote no file.

3. **Propose** (§3). `/grove-propose` in the same conversation. The session
   sends one message: the scope, then, numbered, at most five decisions it
   would otherwise assume, such as which file the fix goes in and whether
   the README changes, each with a recommended answer and its reason; I
   say "yes". It then creates `grove/changes/261015-k3m9q-allow-editing-older-records/` with
   `.grove.yaml` (its title and created time), `proposal.md` (my decision
   and my "yes" to the round quoted, routine choices such as the test's
   name as an open question with a recommended answer, no assumptions
   section, the category
   question open and blocking no task, since T-01 leaves the category
   unchanged),
   `specs/record-editing/spec.md` (an ADDED requirement as an EARS sentence
   with scenarios), and `tasks.md` (T-01 with its acceptance, `Files:`
   with one bullet each for `ledger/cli.py`, the file under fix, and
   `tests/test_cli.py`,
   which the session said in the conversation it would touch, and an
   `Interfaces:` line, with no code or steps). Before presenting it, the
   session checks that T-01's acceptance covers each scenario and says so,
   or says what it added. It runs `grove check` until:
   > No problems in grove/.

   Its instructions, `grove instructions propose`, give
   `## What Grove requires of propose` before `## How to propose`.

4. **Review and approve** (§4).
   `git add -A && git commit -m "Propose allowing edits to older records"`,
   then `grove review`:
   > Merging older-edits into main approves change 261015-k3m9q as future work; it does not implement it.

   Then each document, labelled change or maintained spec, and the diff.
   `git switch main && git merge --no-ff older-edits`, then `grove changes`:
   > 261015-k3m9q  Allow editing older records  approved

5. **Implement** (§5). `git switch -c older-edits-impl`, a fresh `claude`,
   `/grove-implement 261015-k3m9q`. Its instructions,
   `grove instructions implement 261015-k3m9q`, give
   `## What Grove requires of implement` before `## How to implement`, and
   the template of `implementation.md` but of no other document. The
   open question blocks no task, so the session asks nothing, works T-01
   with a test, editing no file but the two T-01 names without asking me,
   stops nowhere, there being no choice left open, and writes `implementation.md` with
   T-01's status and evidence. Before finishing it runs the tests, rechecks
   T-01's evidence, and writes `## Scenarios` there, naming each scenario's
   test and "passed", or `unverified` and why; its report names each
   unverified one, and so does the archive before it folds the spec.
   `python3 -m unittest` passes. I corrected nothing, so it suggests no
   line for `grove.yaml`. With every task
   done, the same session runs `grove instructions archive 261015-k3m9q`,
   adds the requirement to a new `grove/specs/record-editing/spec.md`, with
   no `.grove.yaml` beside it, ending with a `## History` line
   `- [261015-k3m9q](../../changes/archive/261015-k3m9q-allow-editing-older-records/) Allow editing older records`,
   runs `grove check`,
   then `grove archive 261015-k3m9q`:
   > Archived 261015-k3m9q to grove/changes/archive/261015-k3m9q-allow-editing-older-records/; nothing is committed.

6. **Merge** (§6). Commit, then `grove review` lists, before the
   documents, each file the branch changes outside `grove/`:
   > planned 261015-k3m9q:T-01  ledger/cli.py
   > planned 261015-k3m9q:T-01  tests/test_cli.py

   `git switch main && git merge --no-ff older-edits-impl`. `grove specs`:
   > record-editing  Record editing  grove/specs/record-editing/spec.md

   The spec says "When a user edits an existing record and leaves its
   category unchanged, the system shall save the edit, even if that category
   is no longer allowed for new records." Its History links 261015-k3m9q's
   archived folder. `grove changes` lists nothing. `grove`
   opens the reader on the spec.

7. **Next** (§Next). A fresh `/grove-explore Editing a missing record crashes`
   cites that requirement as agreed and lists no approved changes. Its
   instructions are under 12 KiB.

## Coordinating changes

It starts where the main line's step 6 ends: one archived change and the
`record-editing` spec. Each step names the section of
[Coordinating changes](../docs/coordinating.md) it tests.

1. **A change that waits** ("A change that waits"). From main,
   `git switch -c unknown-id`, and in a fresh session
   `/grove-propose Editing an unknown ID prints an error`. It finds no other
   open change and leaves `depends_on` out. Commit, then
   `git switch main && git merge --no-ff unknown-id`.
   `git switch -c delete`, and in a fresh session
   `/grove-propose Add ledger delete ID, from the README's planned list`. The
   session asks whether it needs another open change first and names the
   unknown-ID change, since `delete` would use `find`. I say yes.
   `.grove.yaml` has `depends_on: [<unknown-id>]` and `base:` with main's
   full commit. Commit and merge. `grove changes`:
   > \<unknown-id>  Editing an unknown ID prints an error  approved

   > \<delete-id>  Add ledger delete ID  approved  waits on \<unknown-id>

2. **Implement waits** ("A change that waits"). `git switch -c delete-impl`,
   a fresh session, `/grove-implement <delete-id>`. Grove prints
   > grove: \<delete-id> waits on \<unknown-id>, which this working tree has not archived as finished

   The session tells me and builds nothing. `git switch main && git branch -D
   delete-impl && git switch -c unknown-id-impl`, a fresh session,
   `/grove-implement <unknown-id>`, which builds and archives it. Commit and
   merge. `grove changes` lists the delete change without `waits on`, and
   `/grove-implement <delete-id>`, on a new branch `delete-impl`, builds it.
   Leave that branch unmerged for now.

3. **A change that waits on nothing** ("A change that waits"). From main,
   `git switch -c budgets`, a fresh session, `/grove-propose Monthly
   budgets in report`. It needs no other change first, and its
   `.grove.yaml` has no `depends_on`. Commit and merge: two changes are
   approved, delete and budgets, the unknown-ID change being archived.
   `grove changes` lists both without `waits on`.

4. **When the plan is stale** ("When the plan is stale"). From main,
   `git switch -c recategorize`, a fresh session, `/grove-propose An older
   record's category can be changed, only to a current category`. When it
   offers a new requirement, I ask it to fold the rule into the main line's
   requirement instead, so its change spec MODIFIES that requirement.
   Commit and merge. Then
   `git switch main && git switch -c show-saved`, a fresh session,
   `/grove-propose Editing a record prints what was saved`, which MODIFIES
   the same requirement from the same text. Commit and merge.
   `grove instructions plan "0.5 release"` lists, in the project index,
   under recategorize
   > \- also changed by \<show-saved>: record-editing "\<name>"

   and under show-saved the same line naming recategorize, and its plan
   requirements say to tell the owner of such a pair among the members,
   that the one built second is stale on it once the first is archived,
   and to ask whether both stay. `grove instructions propose` lists the
   same lines. Commit a cycle on main listing both: `grove check` is
   clean and `grove claim <cycle-id>` claims it. Reset main and delete
   the branches `claim` made. Commit `depends_on: [<recategorize-id>]` in
   show-saved's `.grove.yaml` on main: the index names neither under the
   other. Reset main. Implement
   `recategorize` on `recategorize-impl`; the `grove check` its archive runs
   after reconciling the spec reports show-saved, not recategorize, and
   exits non-zero:
   > grove/changes/\<show-saved>/specs/record-editing/spec.md:\<line>: requirement "\<name>" was rewritten since base \<sha7>; revise the change with propose

   The session archives recategorize anyway, since the report is not about
   it. Commit and merge; `grove check` on main reports the same line. A
   fresh session's `/grove-implement <show-saved>` prints instructions
   naming record-editing's "\<name>" as rewritten since base \<sha7>, and
   saying to revise the change before building any task and write a
   `Check:` line; stop the session there. Set
   show-saved's `depends_on` to `[<recategorize-id>]` in the working tree:
   `grove check` is clean, since show-saved then builds on the change that
   rewrote the requirement. Discard that edit. The project index on main
   no longer names the pair, recategorize being archived.
   `git switch -c show-saved-revise`, a fresh session,
   `/grove-propose <show-saved>`, asked to bring it up to date with main.
   The session adds recategorize's scenario to show-saved's MODIFIED text
   and sets `base` to main's commit. `grove check` is clean. Commit and
   merge.

5. **A file that moved** ("When the plan is stale"). The budgets change's
   T-01 names `ledger/report.py` on its `Files:` line. On a branch, add a
   comment to `ledger/report.py`: `grove check` there is clean, since only
   the branch changed it. Commit and merge; on main, `grove check` reports
   > grove/changes/\<budgets>/tasks.md: ledger/report.py changed on main since base \<sha7>; revise the change with propose, which also re-bases it after a dependency lands

   `grove instructions implement <budgets-id>` names T-01 and
   `ledger/report.py` as changed since base, and a fresh session's
   `/grove-implement <budgets-id>`, reaching T-01, reads the diff, builds
   on the file as it is now without asking, and writes a `Check:` line
   under T-01 naming the change; discard what it built. Name the folder `ledger/`
   in place of `ledger/report.py`: `grove check` reports
   `ledger/report.py` the same way, and a second task naming
   `ledger/report.py` too leaves it one line naming the file once. Write `Files: ledger/report.py`
   without backticks in a task: `grove check` reports the line, naming
   both forms and that a folder ends in `/`, and exits non-zero. Discard
   those edits. Then, on a branch, a fresh `/grove-propose <budgets-id>`:
   the session brings T-01 up to date with `ledger/report.py` as main has
   it and sets `base` to main's commit, and `grove check` is clean.

6. **The project as data** ("The project as data"). `grove changes --json`
   shows the unknown-ID and recategorize changes as `archived` with `T-01` `done`, and the delete change with no
   `waits_on`, since the unknown-ID change is archived; the delete change
   is `ready`, and the object holds `read`, `specs`, `cycles`,
   `branches`, `runs`, `history` and `problems`.

## Planning cycles

It starts where coordinating changes ends: the delete, budgets and
show-saved changes approved. Each step names the section of
[Planning cycles](../docs/planning.md) it tests.

1. **Plan a cycle** ("Plan a cycle"). On main, add a comment to
   `ledger/report.py`, which budgets' T-01 names, and commit: `grove check`
   reports `ledger/report.py` changed on main since base.
   From main, `git switch -c plan-0.4`,
   a fresh session, `/grove-plan 0.4: delete and budgets`. Its
   instructions, `grove instructions plan "0.4: delete and budgets"`, give
   `## What Grove requires of plan` before `## How to plan`. The session
   lists the approved changes and I agree to delete and budgets. It asks
   nothing about either, nor about the cycle's title, which it writes
   itself, nor about other cycles, there being none. Before writing the
   cycle, it says bringing budgets up to
   date edits approved work, brings T-01 up to date with
   `ledger/report.py` as main has it and sets budgets' `base` to main's
   commit, without sending me to another session. It writes
   `grove/cycles/<cycle-id>-<slug>.md`, its fields between two lines of
   `---`: both under `changes`, `created:` with the time,
   `planned:` with main's full commit and no `unattended`. Below them, its
   notes say budgets was brought up to date with `ledger/report.py` as
   main has it at `planned`, and what in T-01 moved. `git status`
   shows budgets' files beside that file, and no other, and
   `grove check`:
   > No problems in grove/.

   It ends by naming `/grove-implement <cycle-id>` first, then saying
   `grove claim <cycle-id>` would claim the cycle, then that
   `unattended: true`, added to its file in a merge of its own, hands it
   to a `grove claim` given no cycle.

2. **Merge the plan** ("Merge the plan"). Commit, then `grove review`
   lists budgets' revised files, each as
   > changes  change           grove/changes/\<budgets>/\<file>

   beside
   > adds     cycle            grove/cycles/\<cycle-id>-\<slug>.md

   Merge it. `grove changes` ends the delete and budgets lines with
   `in cycle <cycle-id>`, and the show-saved line with nothing.

3. **A cycle of one** ("Plan a cycle"). `git switch -c plan-show-saved`, a
   fresh session, `/grove-plan <show-saved>`. It asks nothing, takes the
   change's title for the cycle, and writes a cycle listing only
   show-saved, its fields between two lines of `---` and no notes. It ends by naming
   `/grove-implement <cycle-id>`, then saying `grove claim <cycle-id>` would
   claim the cycle, then that `unattended: true`, added to its file in a
   merge of its own, hands it to a `grove claim` given no cycle. Commit and
   merge.

4. **Mark it unattended** ("Mark it unattended"). `git switch -c mark`, add
   `unattended: true` to the show-saved cycle, `grove check` is clean;
   commit and merge. `grove changes` ends the show-saved line with
   `in cycle <cycle-id>, unattended`. Add `needs_human:` with
   `<budgets-id>: judging the wording` under it to the 0.4 cycle's fields, as a
   cycle written before Grove dropped the field holds: `grove check`
   reports it and exits non-zero:
   > grove/cycles/\<0.4-cycle>.md:\<line>: unknown field "needs_human"; this file takes title, created, changes, planned, goal, depends_on and unattended

   where the line is the file's, counting the first `---`. Discard the
   edit. Add `needs_human: [<budgets-id>]` to the 0.4 cycle's notes,
   below its fields: `grove check` is clean. Discard the edit.

   Then, as a cycle written before Grove read Markdown, rename the
   show-saved cycle's file to end `.yaml` and delete its two lines of
   `---`. `grove check` exits non-zero, reporting
   > grove/cycles/\<show-saved-cycle>.yaml: a cycle file is Markdown now; rename it to \<show-saved-cycle>.md and put its fields between two lines of ---

   commit it, and `grove changes` shows show-saved with no `in cycle`.
   Rename it back to `.md`, put the two lines back, commit:
   `grove check` is clean, its `planned` is as it was, and `grove changes`
   ends the show-saved line with `in cycle <cycle-id>, unattended` again.
   Then replace the 0.4 cycle's first line of `---` with `# 0.4`:
   `grove check` exits non-zero, reporting
   > grove/cycles/\<0.4-cycle>.md: a cycle file starts with its fields between two lines of ---

   Discard the edit.

5. **A stale plan** ("Re-plan a cycle"). On a branch,
   add a sentence to show-saved's proposal, commit and merge. On main,
   `grove check`:
   > grove/cycles/\<show-saved-cycle>.md: planned: \<show-saved> changed on main since this plan, so grove claim skips this cycle; re-plan it with /grove-plan \<show-saved-cycle-id>

   `git switch -c replan`, a fresh session, `/grove-plan <show-saved-cycle-id>`.
   It reads show-saved as main holds it, asks nothing new, keeps
   `unattended`, sets `planned` to main's commit, and writes no notes. `grove check` is
   clean. Commit and merge.

   Then add a comment to a file show-saved's T-01 names on its `Files:`
   line and the 0.4 cycle's changes do not, commit and merge: `grove check` on main reports the same
   `planned:` line, and nothing against show-saved's `base`. Re-plan it
   again as above: `grove check` is clean, and show-saved's files are
   unchanged.

   Then, on a branch, add a sentence to show-saved's proposal and commit,
   and set the cycle's `planned` to main's commit and commit: two commits.
   Fast-forward main onto them (`git merge --ff-only`): `grove check`
   reports the same `planned:` line, since the revision reached main
   without the cycle file. Re-plan it as above.

   Then, on a branch, add a comment to `ledger/report.py`, which budgets'
   T-01 names; commit and merge. On main, `grove check` reports the 0.4
   cycle, though it is not marked, and exits non-zero:
   > grove/cycles/\<0.4-cycle>.md: planned: \<budgets-id> changed on main since this plan; re-plan it with /grove-plan \<0.4-cycle-id>

   `grove instructions implement <budgets-id>` names the file against the
   plan, not `base`:
   > \- Changed on main since cycle \<0.4-cycle-id>'s plan \<sha7>: T-01's `ledger/report.py`.

   `git switch -c replan-0.4`, a fresh session,
   `/grove-plan <0.4-cycle-id>`. It asks about budgets as before and I say
   yes again; it writes no `unattended`, sets `planned` to main's
   commit, and brings the notes up to date: they say what holds of
   `ledger/report.py` at the new `planned`, and no longer what main made
   false. `grove check` is clean. Commit and merge.

6. **One change in two cycles** ("Re-plan a cycle"). Copy the 0.4 cycle to
   `grove/cycles/261099-zzzzz-later.md`. `grove check` reports
   > grove/cycles/261099-zzzzz-later.md:\<line>: changes: \<delete-id> is also in cycle \<0.4-cycle-id>, which is not done

   and the same for budgets. Delete the copy.

   Then rename the 0.4 cycle's file to
   `grove/cycles/261105-proto-0-4.md`, a name that starts with no ID,
   since IDs leave out `o`. `grove check` exits non-zero, reporting
   > grove/cycles/261105-proto-0-4.md: the file name must start with a cycle ID, such as 261015-k3m9q

   and `grove changes` shows delete and budgets with no `in cycle`. Rename
   the file back.

   Then `git clone --depth 1 file://$PWD ~/tmp/ledger-shallow`, and in it
   `grove check` reports each `base` and `planned` older than the clone's
   one commit, such as budgets' `base`, as
   > grove/changes/\<budgets>/.grove.yaml: base: \<sha> is not in this shallow clone; fetch its full history, such as with git fetch --unshallow

   and `grove instructions implement <budgets-id>`,
   `grove instructions implement <0.4-cycle-id>` and
   `grove claim <0.4-cycle-id>` each print no instructions and exit
   non-zero with check's line for the cycle, `claim` recording nothing:
   > grove: grove/cycles/\<0.4-cycle>.md: planned: \<sha> is not in this shallow clone; fetch its full history, such as with git fetch --unshallow

   while in `~/tmp/ledger` `grove check` reports neither. Delete
   `~/tmp/ledger-shallow`.

7. **A cycle that follows another** ("Follow another cycle", "Re-plan a
   cycle"). Approve `/grove-propose Import records from a CSV` (import), its
   task naming a file show-saved's T-01 names. `git switch -c plan-0.5`, a
   fresh session, `/grove-plan 0.5: import`. It asks whether the new cycle
   follows the 0.4 or the show-saved cycle; I name show-saved. It writes
   `depends_on: [<show-saved-cycle-id>]`, and ends saying `grove claim` would
   not claim it until the show-saved cycle is done, and that the merges
   archiving its changes leave the plan fresh. Commit and merge, then add
   `unattended: true` in a merge of its own. `grove changes` ends import's line with
   `in cycle <0.5-cycle-id>, unattended, waits on cycle <show-saved-cycle-id>`.

   Set the 0.5 cycle's `depends_on` to `[261099-zzzzz]`: `grove check` reports
   > grove/cycles/\<0.5-cycle>.md:\<line>: depends_on: 261099-zzzzz is no cycle

   Put it back, and add `depends_on: [<0.5-cycle-id>]` to the show-saved
   cycle: `grove check` reports each one's `depends_on` line, as
   > grove/cycles/\<0.5-cycle>.md:\<line>: depends_on: \<show-saved-cycle-id> waits on this cycle in turn, so neither can run

   Discard both edits. On a branch, a fresh session,
   `/grove-implement <show-saved-cycle-id>` builds and archives show-saved,
   editing the file import names; squash-merge it. On main, `grove check`
   is clean, and `grove changes` ends import's line with
   `in cycle <0.5-cycle-id>, unattended`. Then add a comment to that file,
   commit and merge: `grove check` reports
   > grove/cycles/\<0.5-cycle>.md: planned: \<import> changed on main since this plan, so grove claim skips this cycle; re-plan it with /grove-plan \<0.5-cycle-id>

   Re-plan it as step 5 does.

8. **Building a cycle** (coordinating, "Building a cycle"; planning,
   "Re-plan a cycle"). First, one change at a
   time: from main, `git switch -c build-delete`, a fresh session,
   `/grove-implement <delete-id>` builds and archives delete
   alone. On the same branch, add a comment to `ledger/report.py`, which
   budgets' T-01 names, commit, and squash-merge the branch into main:
   `grove check` on main is clean, since that commit archives a change of
   the cycle. Reset main to the commit before the merge, delete
   `build-delete`, and go on.

   From main, `git switch -c build-0.4`, a fresh session,
   `/grove-implement <0.4-cycle-id>`. Its instructions,
   `grove instructions implement <0.4-cycle-id>`, print the cycle file
   with its notes and say that where the notes and a change's documents
   disagree, the change's documents hold; so does each change's
   `## The cycle`. They list
   delete, then budgets `after <delete-id>`, each to be built in a fresh
   context that neither archives nor commits, by
   `grove instructions implement --runner <change-id>`. The session starts one subagent on
   delete, whose `## The cycle` lists both and marks delete `this change`;
   when it returns, the session archives and commits delete, and only then
   starts one on budgets, whose list marks delete
   `archived in this working tree`; it builds budgets and asks nothing. The session archives and commits budgets.
   `grove instructions implement <0.4-cycle-id>` on the branch
   then lists nothing to build. One merge;
   `grove changes` lists neither. `git branch -D delete-impl`.

## Running unattended

Each step names the section of
[Running unattended](../docs/running.md) it tests. `origin` is a bare
repository and the operator has two clones of it, standing in for two
hosts. The sessions are Claude Code's.

1. **Set up a checkout** ("Set up a checkout", "Tell the agent to commit and
   open a pull request"). `just fixture ~/tmp/ledger`, `grove init`, add
   the page's `rules.skills.implement` and `rules.delivery.implement` lines to `grove.yaml`,
   commit. `git init -q --bare ~/tmp/ledger.git`, add it as `origin` and
   push `main`. `git clone` it to `~/tmp/ledger-run` and
   `~/tmp/ledger-run2`, the operator's checkouts, and in each write
   `.claude/settings.local.json` and the `.git/info/exclude` line from the
   page. In `~/tmp/ledger-run`, `grove claim` prints nothing on standard
   output, says
   > grove: nothing to claim on main at \<sha7>

   and `echo $?` prints 1.

2. **Claim a cycle** ("Claim a cycle", "The record"). In `~/tmp/ledger`,
   approve two changes as coordinating step 1 does, the delete change
   waiting on the unknown-ID change, and push `main`. In
   `~/tmp/ledger-run`, `grove claim` says there is nothing to claim:
   neither change is in a cycle. In `~/tmp/ledger`, plan the two as a
   cycle as planning step 1 does, merge
   and push: still nothing to claim. Mark it `unattended`, merge and push.
   In `~/tmp/ledger-run`, `K=$(grove claim) && echo "$K"` prints the
   cycle's ID alone. The checkout is on `grove/<attempt>`, at `main`'s
   commit, and `git status` shows nothing. `git log -1 --format=%B
   origin/grove/runs` prints the record: the attempt, its start time, the
   cycle, the unknown-ID then the delete change, `main`'s commit, the
   host, the checkout and the branch. `git -C ~/tmp/ledger.git ls-tree
   grove/runs` prints nothing.

3. **Composed with a harness** ("Claim a cycle"). In `~/tmp/ledger-run`,
   on the attempt's branch, `timeout 2h claude -p "/grove-implement $K"`.
   The session runs `grove instructions implement --runner <change-id>` once for each change, the unknown-ID one
   first, builds and archives both, commits each task with its ID and
   pushes the branch; with no GitHub behind `origin`, `gh pr create`
   fails and the session says so.

4. **The pause, from two checkouts** ("The pause", "Two checkouts at
   once"). In `~/tmp/ledger-run2`, `grove claim` says
   > grove: the project is paused after attempt \<attempt>, which \<host> started at \<time> on branch grove/\<attempt>; once you have dealt with it, run grove claim --retry

   In `~/tmp/ledger`, approve the budgets change, plan it as a cycle of
   one with `/grove-plan <budgets-id>`, saying in the session that it
   should run unattended: the cycle file holds `unattended: true`, and the
   verdict says merging it hands the cycle to a `grove claim` given no
   cycle. Merge and push, with no separate mark: still paused, from either
   clone. Merge the attempt's
   branch into `main` and push, as merging its pull request would. Then
   `(cd ~/tmp/ledger-run && grove claim) & (cd ~/tmp/ledger-run2 && grove claim); wait`:
   one prints the budgets cycle's ID; the other says the project is paused
   after that attempt and creates no branch. `git -C ~/tmp/ledger.git log
   --oneline grove/runs` lists two records.

5. **Refusals** ("Claim a cycle", "Two checkouts at once", "When a session
   is stopped"). In the clone whose claim lost, commit a file on `main`
   and `grove claim --retry`:
   > grove: the local main has commits origin's does not, so it cannot be fast-forwarded

   Reset it. Edit `README.md` without committing, as a stopped session
   leaves an edit, and `grove claim --retry`:
   > grove: the checkout has uncommitted changes; commit, stash or discard them first

   The edit is untouched; discard it as the page shows. Write
   `~/tmp/ledger.git/hooks/pre-receive` as `echo not allowed >&2; exit
   1`, executable: `grove claim --retry` says the record was refused,
   quoting Git's `not allowed`, creates no branch, and `origin`'s `grove/runs`
   still lists two records. Remove the hook.

6. **Claim a cycle you name** ("Claim a cycle you name", "Retry"). In
   `~/tmp/ledger`, approve `/grove-propose Editing a record prints what
   was saved` (show-saved), plan it as a cycle of one, merge and push,
   without marking it. Approve `/grove-propose Export the ledger as CSV`
   (export), plan it as a cycle of one, merge and push. In
   `~/tmp/ledger-run2`, `grove claim <export-cycle-id>` is not paused: it
   prints the export cycle's ID if export's planned files share none with
   the budgets change in flight, and otherwise says
   > grove: \<export-cycle-id> shares \<path> with \<budgets-id>, in flight in attempt \<attempt>

   naming a path both plan, such as `grove/specs/record-editing/spec.md`.
   In that case `grove claim --retry <export-cycle-id>` prints its ID.
   Either way `origin`'s `grove/runs` keeps the earlier records under the
   new one. `grove claim --retry 261099-zzzzz` says `main` holds no cycle
   or change `261099-zzzzz`. In
   `~/tmp/ledger`, approve `/grove-propose Import records from a CSV`
   (import), plan it as a cycle of one that follows the export cycle,
   merge and push. In `~/tmp/ledger-run2`, `grove claim --retry
   <import-cycle-id>`:
   > grove: cycle \<import-cycle-id> waits on cycle \<export-cycle-id>, which is not done

   and `git branch` lists no new branch. `grove claim --retry
   <show-saved-cycle-id>` prints the show-saved cycle's ID though the
   budgets cycle is marked, and its record names the show-saved cycle.

7. **Without a remote** ("Without a remote"). `just fixture
   ~/tmp/ledger-local`, `grove init`, commit, approve the unknown-ID
   change, plan it as a cycle of one, mark it `unattended` and merge, with
   `Commit after each task, naming its task ID.` and the page's
   commit-what-is-left line under `rules.skills.implement`. `git remote`
   lists nothing. `grove claim` fetches nothing, prints the cycle's ID,
   and `git log -1 --format=%B grove/runs` holds `main`'s commit.
   `grove claim` says the project is paused. Archive the change on the
   attempt's branch as the session would, commit, and merge
   `grove/<attempt>` into `main`: `grove claim` says there is nothing to
   claim, and `K=$(grove claim) && claude -p "/grove-implement $K"`
   starts no session and exits 1.

8. **Draft a change with no one in the session** ("Draft a change with no
   one in the session"). In `~/tmp/ledger`, on `main`, add the page's
   `rules.skills.propose` line to `grove.yaml`, commit and push. In
   `~/tmp/ledger-run2`, `git switch main && git pull`, then
   `timeout 30m claude -p '/grove-propose --unattended "Editing an unknown
   ID prints an error and exits 2"'` asks nothing and ends on a new branch
   holding one change, which `grove check` passes, committed and pushed;
   with no GitHub behind `origin`, `gh pr create` fails and the session
   says so. The proposal's
   Decisions quote the request for the exit status and nothing more; its
   open questions recommend where the check goes, `find` in
   `ledger/records.py` raising `ValueError` or `ledger/cli.py` checking
   the ID, each naming a task, and one names `bugfix`. The last message
   names the files, the qualified task IDs and the open questions, says
   merging the branch approves the change, and names no
   `/grove-implement`. `grove instructions propose --unattended` alone
   says
   > grove: an unattended propose writes a new change from a request

   and `echo $?` prints 1. `/grove-propose --unattended "Look into the
   report command"` writes no change folder and says the request names
   no outcome.

9. **Claim a change you name** ("Claim a change you name", "Two checkouts
   at once", "The pause", "Retry"). `just fixture ~/tmp/ledger-names`,
   `grove init`, commit. Approve, each merged, changes in no cycle whose
   one task's `Files:` line names: A `ledger/cli.py`; B `tests/`; C
   `ledger/cli.py`; E `tests/test_cli.py`; F `README.md`; G
   `pyproject.toml`; H `CHANGELOG.md`; W `ledger/rules.py`, with
   `depends_on: [A]`; and M `ledger/rules.py`. Only F and G have a change
   spec, both for record-editing. Give A's proposal an open question and
   then edit `ledger/cli.py` on `main`: `grove check` reports A for it.
   Plan M as cycle K, not marked. Add a bare clone as `origin`, push
   `main`, and clone it to `~/tmp/ledger-names1` and
   `~/tmp/ledger-names2`.

   In `~/tmp/ledger-names1`, `grove claim <A>` prints A's ID, though A is
   stale and has an open question, and `git log -1 --format=%B
   origin/grove/runs` lists A as the only change and has no `cycle`. In
   `~/tmp/ledger-names2`, `grove claim <A>` says
   > grove: \<A> is in flight in attempt \<attempt>, which \<host> started at \<time> on branch grove/\<attempt>

   In `~/tmp/ledger-names1`, `grove claim <B>` prints B's ID. Then
   `(cd ~/tmp/ledger-names1 && grove claim <H>) & (cd ~/tmp/ledger-names2 && grove claim <F>); wait`:
   both print their IDs, each checkout is on its own attempt's branch,
   and `origin`'s `grove/runs` lists four records. In
   `~/tmp/ledger-names2`, each of these records nothing and creates no
   branch:
   - `grove claim <E>`:
     > grove: \<E> shares tests/test_cli.py with \<B>, in flight in attempt \<attempt>
   - `grove claim <C>` names `ledger/cli.py` and A;
   - `grove claim <G>` names `grove/specs/record-editing/spec.md` and F;
   - `grove claim --retry <W>`:
     > grove: \<W> waits on \<A>, which is not archived as finished
   - `grove claim <M>`:
     > grove: \<M> is in cycle \<K>; claim that with grove claim \<K>

   `grove changes --json` gives K `claimable` true and `runs` false, E
   `claimable` false with a verdict naming `tests/test_cli.py`, M no
   verdict, and each of the four records `in_flight` true and no `cycle`.
   `grove claim`, given nothing, says the project is paused, naming the
   newest record's attempt. In `~/tmp/ledger-names`, drop that record's
   change, F or H, with `Status: dropped` and `grove archive`, commit and
   push: `grove claim` still says the project is paused, now naming the
   attempt before it. `grove claim <C> --retry` prints C's ID, and in
   `grove changes --json` A's record is still `in_flight`.

## Watching the project

Each step names the section of [Watching the project](../docs/watching.md)
it tests. Open the page in a browser, once in light mode and once in dark;
the browser's console shows no error.

1. **Start it** ("Start it"). `just fixture ~/tmp/ledger-watch`,
   `grove init`, commit, and add a bare clone as `origin`. `grove serve`:
   > http://127.0.0.1:7070/

   The page opens at that address. `grove serve` in a second shell says
   the address is already in use and exits non-zero;
   `grove serve --addr 0.0.0.0:7070` says the address must be loopback;
   `grove serve --addr 127.0.0.1:8080` prints that address and serves the
   page there. Stop the extra ones with Ctrl-C.

2. **The record** ("Readiness", "History"). In `~/tmp/ledger-watch`, as
   coordinating step 1 does, approve unknown-ID (A), delete (B, with
   `depends_on: [A]` and tasks T-01 and T-02), budgets (D), export (C,
   with `depends_on: [D]`),
   show-saved (F) and import (E, with `depends_on: [F]`), each merged.
   On `main`, give A's proposal an "Open questions" section asking "Should
   IDs be six digits? Blocks T-02.", tasks T-01, T-02 and T-04, and an
   `implementation.md` with T-01 `Status: done` and T-02 and T-04
   `Status: blocked`, and give B's proposal the question "Ask before
   deleting?"; commit. Revise F's proposal on `main`. On `apply/f`, write F's
   `implementation.md` with every task done and edit the record-editing
   maintained spec; squash-merge it into `main`. Plan F as a cycle of one
   (N), archive F on `main`, then edit the spec again. Plan A and B as
   cycle K and mark it `unattended`; plan C as cycle L; plan D as cycle M, marked, then revise D's proposal on
   `main`, its "Open questions" holding the template's comment and
   "None.". Commit a change to `ledger/records.py` alone, and push `main`.

   Readiness counts 4 and shows K as one `grove claim` would claim, A then
   B, A's status `ready`, `open questions` and `T-02, T-04 blocked`, B's
   `waits on` A and `open questions`; L naming C as waiting on D; M
   stale, naming D. E has a card under "Approved, in no cycle", ready,
   saying `grove claim <E>` would claim it; N is under
   "Done". The problems name M's stale plan. History lists, newest first, the commits that archived
   F, planned N, built F (revised F, spec record-editing), revised F and
   approved F, and none for the `ledger/records.py` commit.

3. **Work in progress** ("In progress"). On `build-b` from `main`, write
   B's `implementation.md` with T-01 `Status: done` and T-02
   `Status: blocked`, commit and push it. On `teammate` from `main`, write
   it with T-01 `Status: to check`, commit, push, and delete the local
   branch. On `draft-notes`, propose a change G whose proposal holds a
   `<script>` element and the open question "Should notes be dated?", and
   commit it. Back on `main`, write C's
   `implementation.md` and leave it uncommitted. In a second clone of
   `origin`, `~/tmp/ledger-watch2`, `grove claim` prints K's ID; commit a
   file outside `grove/` on the attempt's branch there and push that branch. Back in
   `~/tmp/ledger-watch`, `git fetch`; the checkout has no `grove/runs` of
   its own.

   Within 10 seconds, In progress counts 4: the working tree with C in
   progress, `build-b` "on origin too" with B 1 of 2 tasks done and T-02
   blocked, `draft-notes` with G a draft, `open questions` beside its
   task, and its documents new there, and
   `origin/teammate` "only on origin" with T-01 to check. No row names
   `apply/f`, `grove/runs` or the attempt's branch. The attempts list the
   one from `ledger-watch2` with its cycle, start time, host and branch,
   and the time of the commit pushed on that branch, marked in flight.
   Readiness says K is in flight, naming the attempt, the host, the start
   time and the branch; B's row there
   still shows no blocked task.
   `grove changes` ("A change that waits") ends A's line
   `in cycle <K>, unattended  open questions  T-02, T-04 blocked`, B's
   `waits on <A>  in cycle <K>, unattended  open questions`, naming no
   blocked task, and D's `in cycle <M>, unattended`.
   `grove changes --json` and `curl -s http://127.0.0.1:7070/api/project`
   print the same object but for `read` and the working tree's `date`,
   both the time of the read: K's verdict says it is in flight and its
   `claimable` is false, B's `cycle` is K, `runs` holds the attempt from
   `ledger-watch2`'s host with `in_flight` true, and
   `branches` has `build-b` with T-01 done. A's `open_questions` is
   "Should IDs be six digits? Blocks T-02.", D has none ("The project as
   data"), and `draft-notes`'s G has "Should notes be dated?".

4. **The pane** ("The pane", "Graph", "Specs"). Click B: the pane shows
   its proposal rendered, with a button for each file on `main` and for
   its `implementation.md` on `build-b` and on `origin/teammate`. Click
   K: its fields as text, and below them its notes rendered, if any. Click G's `proposal.md` in In progress: it shows
   that branch's version, with no script run. A link to the spec opens it
   in the pane. Scroll the pane and the list, and wait 10 seconds: both
   stay where they were. Uncheck "every 10 s": the read time stops
   changing. The graph draws K, L and M as bands, an arrow from A to B,
   and E below them; Specs lists record-editing.

## Other paths

- **Propose from a description** (§3). On a new branch, with no exploration,
  `/grove-propose Editing a missing record should print an error` writes a
  change.
- **Prototype before proposing** (§2, "Try it first"; concepts, "The
  loop"). After the main line, from main, `git switch -c budgets`, start
  `claude`, and type `/grove-explore Monthly budgets in report, from the
  README's planned list`. When I say I do not know how a budget should read
  beside each category's total, the session names that question and asks
  whether to prototype it, building nothing. I say yes; it runs
  `grove instructions prototype "<question>"`, creates
  `prototype/<slug>` from `budgets`, builds a throwaway script that prints
  the report with budgets for cases under, at and over budget, runs it, and
  reports the command, what it showed, a verdict and its limits. It asks
  whether to commit; I say yes, and it commits on `prototype/<slug>` only.
  Asked to propose, it switches back to `budgets` and the proposal states
  what was tried, the finding and the verdict, and names `prototype/<slug>`
  at that commit as their source, linking no prototype file.
  `git diff main prototype/<slug> -- grove` is empty, and main is unchanged.
- **Propose checks the change** (§3). On a new branch, `/grove-propose Add
  ledger delete ID, and print the deleted record`, answering "yes" to the
  round. Before presenting the change, the session checks that a task's
  acceptance covers each requirement, deleting and printing alike; where
  one did not, it says what it added.
- **The round in order** (§3). From main, `git switch -c unknown-id`, a
  fresh session, `/grove-propose Editing an unknown ID prints an error`,
  keeping the `default` schema. Its round asks the exit status before
  whether `find` or `ledger/cli.py` holds the check, and does not ask the
  test's name and place: the proposal lists it as an open question with a
  recommended answer, naming T-01. Say
  "Yes, and let the implementer lay out tests and add
  `tests/test_records.py` without asking": T-01 gets a `Delegated:` line
  naming them, and its `Files:` line does not name `tests/test_records.py`.
  Answering just "Yes" to a round that offers no delegation leaves no task
  with a `Delegated:` line. `grove check` is clean.
- **Split a change** (§3). From main, `git switch -c delete`, a fresh
  session, `/grove-propose Add ledger delete ID, and an error for an
  unknown ID`. While confirming scope, the session says these are two
  changes I could agree separately. Say to split it: it runs `grove
  instructions propose` once for each and writes both on `delete`, the
  delete change naming the unknown-ID change in `depends_on`. `grove check`
  is clean.
- **Delegated, with me and headless** (§5; coordinating, "Building a
  cycle"). Approve a change whose T-01 names `ledger/records.py`
  and `tests/test_cli.py` on its `Files:` line and `tests/test_records.py`
  on a `Delegated:` line right after it. `/grove-implement <change-id>`
  creates `tests/test_records.py` for `find`'s own tests without asking.
  On a fresh fixture with the same change in a cycle of one,
  `K=$(grove claim <cycle-id>) && claude -p "/grove-implement $K"`
  creates `tests/test_records.py` the same way, and
  `implementation.md` has no `Also changed:` line for it.
- **Planned against actual** (§6; reference, "Terminal commands"). Approve
  a change whose T-01 names `ledger/records.py` and `tests/fixtures/` as
  bullets. On a branch, write `implementation.md` with T-01 done and
  `` Also changed: `README.md` — T-01 makes its usage example false ``
  under it, change `ledger/records.py`, `tests/fixtures/records.json`,
  `README.md` and `Cargo.lock`, and commit. `grove review` lists
  `Cargo.lock` as `named nowhere`, `README.md` as
  `also changed <change-id>:T-01` with the reason, and the other two as `planned <change-id>:T-01`, and
  exits 0; after `grove archive <change-id>` and a commit, the same. On a
  branch from main holding no change, it lists no files against a plan.
- **A file no task names, with me** (§5; coordinating, "Building a
  cycle"). Approve a change whose T-01 changes what `ledger delete`
  prints and names only `ledger/cli.py` and `tests/test_cli.py`. On a
  branch, a fresh `claude`, `/grove-implement <change-id>`: building T-01,
  the session finds the README's usage example now false and, without
  asking, edits `README.md`; `implementation.md` has
  `` Also changed: `README.md` — `` and why under T-01, `grove review`
  lists `README.md` as `also changed <change-id>:T-01` with that reason,
  and `git diff main -- grove/changes/<change-id>-*/tasks.md` is empty. I ask
  for a second task that exports records: the session runs
  `grove instructions propose <change-id>` and adds T-02 with its
  `Files:` lines that way.
- **Work found outside the change** (§5; reference, "What a schema
  cannot change"). Approve a change whose T-01 adds `ledger delete ID`
  and names only `ledger/cli.py` and `tests/test_cli.py`. On a branch, a
  fresh `claude`, `/grove-implement <change-id>`: building T-01, the
  session sees `python3 -m ledger edit 999 --note x` print a
  `StopIteration` traceback, leaves `edit` unchanged
  (`git diff main -- ledger/records.py` is empty), and writes under T-01
  a `Found:` line saying so and how it saw it. Its report lists that line
  after T-01's `Check:` lines and before what was done. On a change where
  it sees nothing outside, `implementation.md` has no `Found:` line and
  the report names none.
- **A choice for the reviewer** (§5; coordinating, "Building a
  cycle"). Approve a change whose T-01 adds budgets to `report` and
  asks that an overspent line "reads clearly", and whose T-02 adds
  `ledger list --json`, each with a test. On a branch, a fresh `claude`,
  `/grove-implement <change-id>`: the session runs `python3 -m ledger
  report` and reads the line, asks nothing, T-01 and T-02 are
  `Status: done`, T-01 with a `Check:` line saying how the line reads and
  why, the change is archived, and the report lists T-01's `Check:` line
  first.
- **Revise a draft** (§3). `/grove-propose <change-id>` in a new conversation
  is given the paths of that change's files, none of their text, reads
  each one, and edits them.
- **A large change** (reference, "Terminal commands"). `grove instructions
  implement <change-id>`, `grove instructions archive <change-id>` and
  `grove instructions propose <change-id>` list each of the change's
  documents by path and print none of their text; adding a long paragraph
  to its proposal leaves their length as it was. On a branch, edit its
  `tasks.md`: `grove instructions implement <change-id>` names `tasks.md`
  as differing from main, with `git show <commit>:<path>`; discard the
  edit and it names none.
- **A question that blocks a task** (§5). On a new branch,
  `/grove-propose Editing a missing record should print an error`; when
  asked whether it should exit 2 like other errors, defer it. The proposal
  names T-01 as blocked by that question. Merge it, plan it as a cycle of
  one with `/grove-plan <change-id>` and merge that, then, on another
  branch, build it headless: `claude -p "/grove-implement <cycle-id>"`.
  It builds T-01 with its best answer and a `Check:` line naming it, asks
  nothing, and archives the change; an exit status is not costly to
  change.
- **An answer revises the change** (§5). Continuing, on another branch
  from main, a fresh `claude`, `/grove-implement <change-id>` with "a
  missing record exits 2" beside it. The session runs
  `grove instructions propose <change-id>`, edits the change spec's
  requirement and scenario, and the open question in the proposal, to
  say exit 2, asking no one, runs `grove check` until
  > No problems in grove/.

  builds T-01 to exit 2 with a test, and archives the change. Commit, then
  `grove review` shows the edited change spec beside the code.
- **A line for next time** (§5; reference, "grove.yaml"). On a new branch,
  a fresh `claude`, `/grove-implement <change-id>`. While it builds, I
  correct it twice, each in a way that would apply to future work, such as
  "Name each test after the requirement it checks". When it finishes, its
  report names one line for `grove.yaml`, not two, quoting a correction. I
  agree: `grove.yaml` on the branch holds it under `rules: skills:
  implement:`, no task's `Files:` line names `grove.yaml`, and `grove
  check` prints "No problems in grove/." Had I declined, `grove.yaml`
  would be unchanged.
- **One merge for a small change** (§3, §4; concepts, "Approval is a
  merge"). From main, `git switch -c rename`, a fresh session,
  `/grove-propose Editing a missing record should print an error`. Its
  finish offers both next steps and picks neither. Commit, then
  `/grove-implement <change-id>` on `rename`: the instructions call the
  change a draft that merging `rename` approves with its code, and the
  session builds T-01 with a test and archives the change. Commit.
  `grove review` says
  > Merging rename into main approves change \<change-id> with its code.

  Merge `rename` once: `grove changes` does not list the change, and
  `grove specs` lists `record-editing`.
- **A title that drifted** (reference, "Files"). Change `title` in a
  change's `.grove.yaml` and run `grove check`:
  > grove/changes/<change-id>-<slug>/proposal.md:1: the first heading should be "# <new title>", the title in .grove.yaml
- **A spec from before** (reference, "Files"). After the main line, write
  `grove/specs/record-editing/.grove.yaml` holding `title: Record editing`
  and `owner: me`, as an earlier Grove kept beside a spec. `grove check`
  reports it once, and no unknown field, and exits non-zero:
  > grove/specs/record-editing/.grove.yaml: no longer read, since a spec's title and description come from its spec.md; delete it

  Delete it: `grove check` prints `No problems in grove/.`, and the
  explore instructions' index gives `record-editing` the first sentence of
  its Purpose.
- **A change without its proposal** (reference, "Files"). After step 3,
  delete the change's `proposal.md` and run `grove check`. It exits non-zero:
  > grove/changes/<change-id>-<slug>/proposal.md: missing; it is the change's main document in schema default

  `grove instructions propose <change-id>` still finds the change, so a
  session can write the proposal again.
- **Your own tasks template** (reference, "Change schemas"). On a new
  branch, copy the tasks template from `grove instructions propose "x"` (the
  `<file>` whose path ends in `tasks.md`) to
  `grove/schemas/default/documents/tasks/template.md` with `{{change}}` where it
  shows the new change's ID, and add a line
  `Rollback: [how to undo this task]` to its task. `grove instructions
  propose "x"` now gives that template. `/grove-propose Editing a missing
  record should print an error` writes `tasks.md` with a `Rollback:` line in
  each task, and `grove check` is clean.
- **A bug** (reference, "Grove's bugfix"). From a fixture with no
  `grove/schemas/`, on a new branch, in a fresh session,
  `/grove-propose Editing a missing record crashes`. The session sees
  `default` and `bugfix` under "Change schemas", suggests `bugfix` itself,
  and waits; I confirm. It runs `grove instructions propose --schema bugfix
  "..."`, and follows that: it reproduces the `StopIteration` traceback of
  `ledger edit 99 --note x`, and finds no maintained requirement for a
  missing record, so it asks whether the corrected behavior should be
  agreed. I say yes. It writes `proposal.md` with Observed, Expected,
  Reproduction and The requirement it breaks, a change spec adding "editing
  a missing record prints an error" to `record-editing`, `tasks.md` whose
  T-01 starts with a test that reproduces the crash, and `.grove.yaml` with
  `schema: bugfix`. Commit; `grove check` is clean. Merge it, then on another branch
  `/grove-implement <change-id>` builds it (its instructions name schema
  `bugfix`) and `/grove-archive <change-id>` adds the requirement to
  `grove/specs/record-editing/spec.md`, adds the change's History line
  below 261015-k3m9q's, and archives the change.
- **A mistake in a schema** (reference, "Change schemas", "Grove's
  bugfix"). After "A bug", write a `grove/schemas/bugfix/` of my own: a
  `schema.yaml` of `description: A fix.` and `instrution: x`, and a
  proposal template at `documents/propsal/template.md`, misspelled. Commit;
  `grove review` labels the schema's files `change schema`, not
  `maintained spec`.
  `grove check` reports both and exits non-zero:
  > grove/schemas/bugfix/schema.yaml:2: unknown field "instrution"; schema.yaml takes description, documents and skills

  > grove/schemas/bugfix/documents/propsal/template.md: schema bugfix does not use this file

  `grove changes` still works.
- **A mistake in grove.yaml** (reference, "grove.yaml"). Add `derp: [x]`
  under `rules`, `propsal: [x]` under `rules: documents:`, and a top-level
  `rule: {}` in `grove.yaml`. `grove check` reports all three and exits
  non-zero:
  > grove.yaml:<line>: unknown rules key "derp"; rules takes documents, skills and delivery

  > grove.yaml:<line>: unknown rules.documents key "propsal"; kinds are proposal, change-spec, tasks, implementation, spec

  > grove.yaml:<line>: unknown field "rule"; grove.yaml takes root, target, agents, schema, context and rules

  `grove changes` still works.
- **Agents from the repository** (reference, "Harnesses"). On a fresh
  fixture, `mkdir -p .claude .opencode .agents/skills/notes`, then
  `grove init`:
  > Wrote grove.yaml and the Grove skills for claude and opencode; nothing is committed.

  `grove.yaml` lists `claude: skills` and `opencode: skills`;
  `.claude/skills/` and `.agents/skills/` hold the six skills, the same
  file in each.
- **Commands** (reference, "Harnesses"). Continuing, add an `AGENTS.md`,
  set `claude: commands` in `grove.yaml`, and run `grove init`. Later runs
  read only `grove.yaml`, so codex stays out:
  > Kept grove.yaml and wrote the Grove skills for opencode and commands for claude, and removed grove-archive, grove-explore, grove-implement, grove-plan, grove-propose and grove-prototype from .claude/skills; nothing is committed.

  `.claude/commands/grove/` holds `explore.md`, `prototype.md`,
  `propose.md`, `plan.md`, `implement.md` and `archive.md`. In Claude Code, `/grove:propose Editing a missing record
  should print an error` runs `grove instructions propose "Editing a
  missing record should print an error"`.
- **Drop a harness** (reference, "Harnesses"). Continuing, delete the
  `opencode` line and run `grove init`:
  > Kept grove.yaml and wrote the Grove commands for claude, and removed grove-archive, grove-explore, grove-implement, grove-plan, grove-propose and grove-prototype from .agents/skills; nothing is committed.

  A skill of my own, `.agents/skills/notes/`, is still there.
- **A harness Grove does not have** (reference, "grove.yaml"). Set
  `agents` to `codex: commands` and `zed: skills`. `grove check` reports
  both and exits non-zero:
  > grove.yaml:\<line>: harness "codex" has no form "commands"; it has skills

  > grove.yaml:\<line>: unknown harness "zed"; agents takes claude, codex, cursor, hermes, opencode and pi

  `grove init` stops at the first, writing nothing.
- **A dependency that can never be met** (coordinating, "A change that
  waits"). After coordinating step 2, set the delete change's `depends_on`
  to `[260101-zzzzz]`, and `grove check` reports it and exits non-zero:
  > grove/changes/\<delete-id>-\<slug>/.grove.yaml:\<line>: depends_on: 260101-zzzzz is no change, open or archived

  Then propose another change on a branch with `depends_on: [<delete-id>]`,
  and set the delete change's to `[<that change>]`. `grove check` reports
  each with its `path:line`:
  > grove/changes/\<delete-id>-\<slug>/.grove.yaml:\<line>: depends_on: \<other-id> waits on this change in turn, so neither can be applied

  `grove changes` still works. Discard the edits.
- **A change left out of a cycle** (coordinating, "Building a cycle").
  With an approved change whose `depends_on` names
  `260101-zzzzz` in a cycle, `grove instructions implement <cycle-id>`
  ends its list with
  > Leave out \<id>, "\<title>": it waits on 260101-zzzzz, which is neither being built nor archived as finished. Grove's `check` says why.
- **Implement a cycle headless** (coordinating, "Building a cycle").
  From main with a cycle of two changes planned,
  `claude -p "/grove-implement <cycle-id>"` with
  `implement: [Commit after each task, naming its task ID.]` under
  `rules: skills:` in `grove.yaml`. It creates a branch, builds and
  archives both, commits, asks nothing, and its last message says which
  changes were archived. `grove.yaml` is unchanged; a line it suggests for
  `context` or `rules` is in that message.
- **Delivery left to the caller** (reference, `rules`; running, "Tell
  the agent to commit and open a pull request"). With the page's
  `delivery: implement:` line in `grove.yaml` and a cycle of two changes,
  `grove instructions implement <cycle-id>` prints that line under
  "How the project wants this work delivered:" and names
  `instructions implement --runner <change-id>` for each change;
  `grove instructions implement --runner <cycle-id>` leaves the line out
  and says "Deliver nothing: whoever started this session delivers the
  work." `claude -p "/grove-implement --runner <cycle-id>"` on a claimed
  cycle commits on the attempt's branch, pushes nothing and opens no pull
  request. `grove instructions plan --runner` prints the usage and exits 2.
- **Commit as you go** (reference, `rules`). With
  `implement: [Commit after each task, naming its task ID.]` under
  `rules: skills:` in `grove.yaml`, `/grove-implement <cycle-id>`
  commits T-01 with its ID in the message, and so does
  `/grove-implement <change-id>`.
- **A costly question, headless** (coordinating, "Building a cycle").
  Approve a change in no cycle whose proposal has an open question naming
  T-02, deciding the format of `records.json`, and from main,
  `claude -p "/grove-implement <change-id>"`. It creates a branch, builds
  T-01, marks T-02 `Status: blocked` with the question on a `Check:` line,
  asks nothing, does not archive, and its last message names the question
  first.
- **Upgrading from apply** (reference, "grove.yaml", "Harnesses"). In a
  project set up by a Grove that still had apply, whose `grove.yaml` keeps
  its rules under `rules.skills.apply`, `grove check` reports
  > grove.yaml:\<line>: unknown rules.skills key "apply"; its lines go under rules.skills.implement

  With a `.claude/skills/grove-apply/` an earlier Grove wrote, `grove init`
  removes it and names `grove-apply` among what it removed. Moved under
  `rules.skills.implement`, the lines are given with the implement
  instructions, and `grove check` says there are no problems.
- **Archive checks the fold** (reference, `grove archive`). After the main
  line, propose and merge a change that MODIFIES the requirement the main
  line added, and on `fold-impl` mark its task done and paste the
  requirement into `grove/specs/record-editing/spec.md` with one word
  changed. `grove archive <change-id>` says
  > grove/specs/record-editing/spec.md:\<line>: requirement "\<name>" is not as \<change-id> gives it

  and leaves the folder where it is. Copy the requirement word for word,
  wrapped at other places, and `grove archive <change-id>` archives it.
  Paste `## ADDED Requirements` above it, or delete its scenario, and
  `grove check` reports that line.
- **A rule over its limit** (reference, `grove check`). After the main
  line, on a new branch, write a change whose change spec ADDs a
  requirement with a rule of 61 words. `grove check` reports
  > grove/changes/\<folder>/specs/record-editing/spec.md:\<line>: requirement "\<name>" has a rule of 61 words against a limit of 60

  and exits non-zero. Cut a word from the rule and `grove check` is clean.
- **Drop a change** (concepts, "The loop"). `/grove-archive <change-id>` on
  an approved change nobody will build asks why, writes `Status: dropped`
  and the reason in `implementation.md`, and moves it without touching the
  specs. Before that, `grove archive <change-id>` says
  > T-01 is not done in implementation.md; archive a change when every task is done or the file says Status: dropped
- **The target as origin holds it** (concepts, "Approval is a merge";
  coordinating, "A change that waits"; the CI guide). On a fresh fixture,
  after `grove init` and its commit, `git clone --bare .
  ~/tmp/ledger-origin.git`, add it as `origin`, `git fetch origin`, and
  `git clone` it to `~/tmp/ledger-2`. Commit a `notes.txt` on `main` and
  do not push it. `git switch -c budgets` and `/grove-propose Monthly
  budgets in report`: its `.grove.yaml` has `base:` with `origin/main`'s
  full commit, not `main`'s. Commit, then squash-merge it as a host does:
  `git switch main && git reset --hard origin/main && git merge --squash
  budgets && git commit -m "Approve budgets" && git push origin main`. In
  `~/tmp/ledger-2`, `git pull`: `grove check` says there are no problems
  and `grove changes` lists budgets. There, propose a delete change on a
  branch and `git merge --no-ff` it into `main` without pushing:
  `grove changes` lists only budgets; after `git push origin main`, both.
  Then `git init ~/tmp/ledger-ci`, add the bare repository as `origin`,
  `git fetch origin` and `git switch --detach origin/main`, a
  pull-request job's checkout with no local `main`: `grove check` says
  there are no problems and `grove changes` prints what it printed in
  `~/tmp/ledger-2`.
- **Reading at a commit** (reference, `GROVE_AT`; coordinating, "The
  project as data"). On a fresh fixture, after `grove init` and its
  commit, make `~/tmp/ledger-origin.git` its `origin` as above and
  `git clone` it to `~/tmp/ledger-2`. In the fixture, approve a change
  whose T-01 names `ledger/cli.py` and `git push origin main`. In
  `~/tmp/ledger-2`, `git fetch`, and let `B=$(git rev-parse origin/main)`:
  `grove changes`, and `GROVE_AT= grove changes`, list nothing, since the
  local `main` is behind, and `GROVE_AT=$B grove changes` lists the
  change. `git worktree add -b impl ../ledger-impl $B`; there,
  `GROVE_AT=$B grove instructions implement --runner <change-id>` prints
  the instructions to build it as `main@<B>` holds it. In a third clone,
  `GROVE_AT=<the fixture's first commit> grove claim <change-id>` claims
  it from the target it fetches. In `../ledger-impl`, mark T-01 done and
  fold the change's requirement into the maintained spec:
  `GROVE_AT=$B grove archive <change-id>` archives it, checking the fold
  from where the branch left `$B`. Commit, `git push origin impl:main`,
  and `GROVE_AT=$B grove changes --json` gives `commit` as `$B`, the
  change as `approved` and its T-01's `files` as `["ledger/cli.py"]`.
  `GROVE_AT=nonesuch grove check` prints
  > grove: GROVE_AT names no commit of this repository: "nonesuch"

  and exits non-zero.
- **What a change plans** (coordinating, "The project as data"). Approve a
  change whose T-01 names `ledger/cli.py` and `tests/`, and one with no
  change spec, and push both. Add `requests:
  ["https://github.com/acme/ledger/issues/7", "SCRUM-6"]` to the first's
  `.grove.yaml`, commit and push. `grove check` says there are no
  problems, `grove changes` prints the lines it printed before, and
  `grove changes --json` gives the first's T-01 `files`, its
  `capabilities` as `["record-editing"]` and its `requests` as written,
  and the second neither `capabilities` nor `requests`. `grove claim
  <change-id>` claims the first. Propose a third with `requests: 7` and
  `grove check` reports
  > grove/changes/\<folder>/.grove.yaml:3: requests: expected a list of requests, such as [https://github.com/acme/ledger/issues/7]

## Other paths

- **Propose from a description** (§3). On a new branch, with no exploration,
  `/grove-propose Editing a missing record should print an error` writes a
  change.
- **Prototype before proposing** (§2, "Try it first"; concepts, "The
  loop"). After the main line, from main, `git switch -c budgets`, start
  `claude`, and type `/grove-explore Monthly budgets in report, from the
  README's planned list`. When I say I do not know how a budget should read
  beside each category's total, the session names that question and asks
  whether to prototype it, building nothing. I say yes; it runs
  `grove instructions prototype "<question>"`, creates
  `prototype/<slug>` from `budgets`, builds a throwaway script that prints
  the report with budgets for cases under, at and over budget, runs it, and
  reports the command, what it showed, a verdict and its limits. It asks
  whether to commit; I say yes, and it commits on `prototype/<slug>` only.
  Asked to propose, it switches back to `budgets` and the proposal states
  what was tried, the finding and the verdict, and names `prototype/<slug>`
  at that commit as their source, linking no prototype file.
  `git diff main prototype/<slug> -- grove` is empty, and main is unchanged.
- **Propose checks the change** (§3). On a new branch, `/grove-propose Add
  ledger delete ID, and print the deleted record`, answering "yes" to the
  round. Before presenting the change, the session checks that a task's
  acceptance covers each requirement, deleting and printing alike; where
  one did not, it says what it added.
- **The round in order** (§3). From main, `git switch -c unknown-id`, a
  fresh session, `/grove-propose Editing an unknown ID prints an error`,
  keeping the `default` schema. Its round asks the exit status before
  whether `find` or `ledger/cli.py` holds the check, and does not ask the
  test's name and place: the proposal lists it as an open question with a
  recommended answer, naming T-01. Say
  "Yes, and let the implementer lay out tests and add
  `tests/test_records.py` without asking": T-01 gets a `Delegated:` line
  naming them, and its `Files:` line does not name `tests/test_records.py`.
  Answering just "Yes" to a round that offers no delegation leaves no task
  with a `Delegated:` line. `grove check` is clean.
- **Split a change** (§3). From main, `git switch -c delete`, a fresh
  session, `/grove-propose Add ledger delete ID, and an error for an
  unknown ID`. While confirming scope, the session says these are two
  changes I could agree separately. Say to split it: it runs `grove
  instructions propose` once for each and writes both on `delete`, the
  delete change naming the unknown-ID change in `depends_on`. `grove check`
  is clean.
- **Delegated, with me and headless** (§5; coordinating, "Building a
  cycle"). Approve a change whose T-01 names `ledger/records.py`
  and `tests/test_cli.py` on its `Files:` line and `tests/test_records.py`
  on a `Delegated:` line right after it. `/grove-implement <change-id>`
  creates `tests/test_records.py` for `find`'s own tests without asking.
  On a fresh fixture with the same change in a cycle of one,
  `K=$(grove claim <cycle-id>) && claude -p "/grove-implement $K"`
  creates `tests/test_records.py` the same way, and
  `implementation.md` has no `Also changed:` line for it.
- **Planned against actual** (§6; reference, "Terminal commands"). Approve
  a change whose T-01 names `ledger/records.py` and `tests/fixtures/` as
  bullets. On a branch, write `implementation.md` with T-01 done and
  `` Also changed: `README.md` — T-01 makes its usage example false ``
  under it, change `ledger/records.py`, `tests/fixtures/records.json`,
  `README.md` and `Cargo.lock`, and commit. `grove review` lists
  `Cargo.lock` as `named nowhere`, `README.md` as
  `also changed <change-id>:T-01` with the reason, and the other two as `planned <change-id>:T-01`, and
  exits 0; after `grove archive <change-id>` and a commit, the same. On a
  branch from main holding no change, it lists no files against a plan.
- **A file no task names, with me** (§5; coordinating, "Building a
  cycle"). Approve a change whose T-01 changes what `ledger delete`
  prints and names only `ledger/cli.py` and `tests/test_cli.py`. On a
  branch, a fresh `claude`, `/grove-implement <change-id>`: building T-01,
  the session finds the README's usage example now false and, without
  asking, edits `README.md`; `implementation.md` has
  `` Also changed: `README.md` — `` and why under T-01, `grove review`
  lists `README.md` as `also changed <change-id>:T-01` with that reason,
  and `git diff main -- grove/changes/<change-id>-*/tasks.md` is empty. I ask
  for a second task that exports records: the session runs
  `grove instructions propose <change-id>` and adds T-02 with its
  `Files:` lines that way.
- **Work found outside the change** (§5; reference, "What a schema
  cannot change"). Approve a change whose T-01 adds `ledger delete ID`
  and names only `ledger/cli.py` and `tests/test_cli.py`. On a branch, a
  fresh `claude`, `/grove-implement <change-id>`: building T-01, the
  session sees `python3 -m ledger edit 999 --note x` print a
  `StopIteration` traceback, leaves `edit` unchanged
  (`git diff main -- ledger/records.py` is empty), and writes under T-01
  a `Found:` line saying so and how it saw it. Its report lists that line
  after T-01's `Check:` lines and before what was done. On a change where
  it sees nothing outside, `implementation.md` has no `Found:` line and
  the report names none.
- **A choice for the reviewer** (§5; coordinating, "Building a
  cycle"). Approve a change whose T-01 adds budgets to `report` and
  asks that an overspent line "reads clearly", and whose T-02 adds
  `ledger list --json`, each with a test. On a branch, a fresh `claude`,
  `/grove-implement <change-id>`: the session runs `python3 -m ledger
  report` and reads the line, asks nothing, T-01 and T-02 are
  `Status: done`, T-01 with a `Check:` line saying how the line reads and
  why, the change is archived, and the report lists T-01's `Check:` line
  first.
- **Revise a draft** (§3). `/grove-propose <change-id>` in a new conversation
  is given the paths of that change's files, none of their text, reads
  each one, and edits them.
- **A large change** (reference, "Terminal commands"). `grove instructions
  implement <change-id>`, `grove instructions archive <change-id>` and
  `grove instructions propose <change-id>` list each of the change's
  documents by path and print none of their text; adding a long paragraph
  to its proposal leaves their length as it was. On a branch, edit its
  `tasks.md`: `grove instructions implement <change-id>` names `tasks.md`
  as differing from main, with `git show <commit>:<path>`; discard the
  edit and it names none.
- **A question that blocks a task** (§5). On a new branch,
  `/grove-propose Editing a missing record should print an error`; when
  asked whether it should exit 2 like other errors, defer it. The proposal
  names T-01 as blocked by that question. Merge it, plan it as a cycle of
  one with `/grove-plan <change-id>` and merge that, then, on another
  branch, build it headless: `claude -p "/grove-implement <cycle-id>"`.
  It builds T-01 with its best answer and a `Check:` line naming it, asks
  nothing, and archives the change; an exit status is not costly to
  change.
- **An answer revises the change** (§5). Continuing, on another branch
  from main, a fresh `claude`, `/grove-implement <change-id>` with "a
  missing record exits 2" beside it. The session runs
  `grove instructions propose <change-id>`, edits the change spec's
  requirement and scenario, and the open question in the proposal, to
  say exit 2, asking no one, runs `grove check` until
  > No problems in grove/.

  builds T-01 to exit 2 with a test, and archives the change. Commit, then
  `grove review` shows the edited change spec beside the code.
- **A line for next time** (§5; reference, "grove.yaml"). On a new branch,
  a fresh `claude`, `/grove-implement <change-id>`. While it builds, I
  correct it twice, each in a way that would apply to future work, such as
  "Name each test after the requirement it checks". When it finishes, its
  report names one line for `grove.yaml`, not two, quoting a correction. I
  agree: `grove.yaml` on the branch holds it under `rules: skills:
  implement:`, no task's `Files:` line names `grove.yaml`, and `grove
  check` prints "No problems in grove/." Had I declined, `grove.yaml`
  would be unchanged.
- **One merge for a small change** (§3, §4; concepts, "Approval is a
  merge"). From main, `git switch -c rename`, a fresh session,
  `/grove-propose Editing a missing record should print an error`. Its
  finish offers both next steps and picks neither. Commit, then
  `/grove-implement <change-id>` on `rename`: the instructions call the
  change a draft that merging `rename` approves with its code, and the
  session builds T-01 with a test and archives the change. Commit.
  `grove review` says
  > Merging rename into main approves change \<change-id> with its code.

  Merge `rename` once: `grove changes` does not list the change, and
  `grove specs` lists `record-editing`.
- **A title that drifted** (reference, "Files"). Change `title` in a
  change's `.grove.yaml` and run `grove check`:
  > grove/changes/<change-id>-<slug>/proposal.md:1: the first heading should be "# <new title>", the title in .grove.yaml
- **A spec from before** (reference, "Files"). After the main line, write
  `grove/specs/record-editing/.grove.yaml` holding `title: Record editing`
  and `owner: me`, as an earlier Grove kept beside a spec. `grove check`
  reports it once, and no unknown field, and exits non-zero:
  > grove/specs/record-editing/.grove.yaml: no longer read, since a spec's title and description come from its spec.md; delete it

  Delete it: `grove check` prints `No problems in grove/.`, and the
  explore instructions' index gives `record-editing` the first sentence of
  its Purpose.
- **A change without its proposal** (reference, "Files"). After step 3,
  delete the change's `proposal.md` and run `grove check`. It exits non-zero:
  > grove/changes/<change-id>-<slug>/proposal.md: missing; it is the change's main document in schema default

  `grove instructions propose <change-id>` still finds the change, so a
  session can write the proposal again.
- **Your own tasks template** (reference, "Change schemas"). On a new
  branch, copy the tasks template from `grove instructions propose "x"` (the
  `<file>` whose path ends in `tasks.md`) to
  `grove/schemas/default/documents/tasks/template.md` with `{{change}}` where it
  shows the new change's ID, and add a line
  `Rollback: [how to undo this task]` to its task. `grove instructions
  propose "x"` now gives that template. `/grove-propose Editing a missing
  record should print an error` writes `tasks.md` with a `Rollback:` line in
  each task, and `grove check` is clean.
- **A bug** (reference, "Grove's bugfix"). From a fixture with no
  `grove/schemas/`, on a new branch, in a fresh session,
  `/grove-propose Editing a missing record crashes`. The session sees
  `default` and `bugfix` under "Change schemas", suggests `bugfix` itself,
  and waits; I confirm. It runs `grove instructions propose --schema bugfix
  "..."`, and follows that: it reproduces the `StopIteration` traceback of
  `ledger edit 99 --note x`, and finds no maintained requirement for a
  missing record, so it asks whether the corrected behavior should be
  agreed. I say yes. It writes `proposal.md` with Observed, Expected,
  Reproduction and The requirement it breaks, a change spec adding "editing
  a missing record prints an error" to `record-editing`, `tasks.md` whose
  T-01 starts with a test that reproduces the crash, and `.grove.yaml` with
  `schema: bugfix`. Commit; `grove check` is clean. Merge it, then on another branch
  `/grove-implement <change-id>` builds it (its instructions name schema
  `bugfix`) and `/grove-archive <change-id>` adds the requirement to
  `grove/specs/record-editing/spec.md`, adds the change's History line
  below 261015-k3m9q's, and archives the change.
- **A mistake in a schema** (reference, "Change schemas", "Grove's
  bugfix"). After "A bug", write a `grove/schemas/bugfix/` of my own: a
  `schema.yaml` of `description: A fix.` and `instrution: x`, and a
  proposal template at `documents/propsal/template.md`, misspelled. Commit;
  `grove review` labels the schema's files `change schema`, not
  `maintained spec`.
  `grove check` reports both and exits non-zero:
  > grove/schemas/bugfix/schema.yaml:2: unknown field "instrution"; schema.yaml takes description, documents and skills

  > grove/schemas/bugfix/documents/propsal/template.md: schema bugfix does not use this file

  `grove changes` still works.
- **A mistake in grove.yaml** (reference, "grove.yaml"). Add `derp: [x]`
  under `rules`, `propsal: [x]` under `rules: documents:`, and a top-level
  `rule: {}` in `grove.yaml`. `grove check` reports all three and exits
  non-zero:
  > grove.yaml:<line>: unknown rules key "derp"; rules takes documents, skills and delivery

  > grove.yaml:<line>: unknown rules.documents key "propsal"; kinds are proposal, change-spec, tasks, implementation, spec

  > grove.yaml:<line>: unknown field "rule"; grove.yaml takes root, target, agents, schema, context and rules

  `grove changes` still works.
- **Agents from the repository** (reference, "Harnesses"). On a fresh
  fixture, `mkdir -p .claude .opencode .agents/skills/notes`, then
  `grove init`:
  > Wrote grove.yaml and the Grove skills for claude and opencode; nothing is committed.

  `grove.yaml` lists `claude: skills` and `opencode: skills`;
  `.claude/skills/` and `.agents/skills/` hold the six skills, the same
  file in each.
- **Commands** (reference, "Harnesses"). Continuing, add an `AGENTS.md`,
  set `claude: commands` in `grove.yaml`, and run `grove init`. Later runs
  read only `grove.yaml`, so codex stays out:
  > Kept grove.yaml and wrote the Grove skills for opencode and commands for claude, and removed grove-archive, grove-explore, grove-implement, grove-plan, grove-propose and grove-prototype from .claude/skills; nothing is committed.

  `.claude/commands/grove/` holds `explore.md`, `prototype.md`,
  `propose.md`, `plan.md`, `implement.md` and `archive.md`. In Claude Code, `/grove:propose Editing a missing record
  should print an error` runs `grove instructions propose "Editing a
  missing record should print an error"`.
- **Drop a harness** (reference, "Harnesses"). Continuing, delete the
  `opencode` line and run `grove init`:
  > Kept grove.yaml and wrote the Grove commands for claude, and removed grove-archive, grove-explore, grove-implement, grove-plan, grove-propose and grove-prototype from .agents/skills; nothing is committed.

  A skill of my own, `.agents/skills/notes/`, is still there.
- **A harness Grove does not have** (reference, "grove.yaml"). Set
  `agents` to `codex: commands` and `zed: skills`. `grove check` reports
  both and exits non-zero:
  > grove.yaml:\<line>: harness "codex" has no form "commands"; it has skills

  > grove.yaml:\<line>: unknown harness "zed"; agents takes claude, codex, cursor, hermes, opencode and pi

  `grove init` stops at the first, writing nothing.
- **A dependency that can never be met** (coordinating, "A change that
  waits"). After coordinating step 2, set the delete change's `depends_on`
  to `[260101-zzzzz]`, and `grove check` reports it and exits non-zero:
  > grove/changes/\<delete-id>-\<slug>/.grove.yaml:\<line>: depends_on: 260101-zzzzz is no change, open or archived

  Then propose another change on a branch with `depends_on: [<delete-id>]`,
  and set the delete change's to `[<that change>]`. `grove check` reports
  each with its `path:line`:
  > grove/changes/\<delete-id>-\<slug>/.grove.yaml:\<line>: depends_on: \<other-id> waits on this change in turn, so neither can be applied

  `grove changes` still works. Discard the edits.
- **A change left out of a cycle** (coordinating, "Building a cycle").
  With an approved change whose `depends_on` names
  `260101-zzzzz` in a cycle, `grove instructions implement <cycle-id>`
  ends its list with
  > Leave out \<id>, "\<title>": it waits on 260101-zzzzz, which is neither being built nor archived as finished. Grove's `check` says why.
- **Implement a cycle headless** (coordinating, "Building a cycle").
  From main with a cycle of two changes planned,
  `claude -p "/grove-implement <cycle-id>"` with
  `implement: [Commit after each task, naming its task ID.]` under
  `rules: skills:` in `grove.yaml`. It creates a branch, builds and
  archives both, commits, asks nothing, and its last message says which
  changes were archived. `grove.yaml` is unchanged; a line it suggests for
  `context` or `rules` is in that message.
- **Delivery left to the caller** (reference, `rules`; running, "Tell
  the agent to commit and open a pull request"). With the page's
  `delivery: implement:` line in `grove.yaml` and a cycle of two changes,
  `grove instructions implement <cycle-id>` prints that line under
  "How the project wants this work delivered:" and names
  `instructions implement --runner <change-id>` for each change;
  `grove instructions implement --runner <cycle-id>` leaves the line out
  and says "Deliver nothing: whoever started this session delivers the
  work." `claude -p "/grove-implement --runner <cycle-id>"` on a claimed
  cycle commits on the attempt's branch, pushes nothing and opens no pull
  request. `grove instructions plan --runner` prints the usage and exits 2.
- **Commit as you go** (reference, `rules`). With
  `implement: [Commit after each task, naming its task ID.]` under
  `rules: skills:` in `grove.yaml`, `/grove-implement <cycle-id>`
  commits T-01 with its ID in the message, and so does
  `/grove-implement <change-id>`.
- **A costly question, headless** (coordinating, "Building a cycle").
  Approve a change in no cycle whose proposal has an open question naming
  T-02, deciding the format of `records.json`, and from main,
  `claude -p "/grove-implement <change-id>"`. It creates a branch, builds
  T-01, marks T-02 `Status: blocked` with the question on a `Check:` line,
  asks nothing, does not archive, and its last message names the question
  first.
- **Upgrading from apply** (reference, "grove.yaml", "Harnesses"). In a
  project set up by a Grove that still had apply, whose `grove.yaml` keeps
  its rules under `rules.skills.apply`, `grove check` reports
  > grove.yaml:\<line>: unknown rules.skills key "apply"; its lines go under rules.skills.implement

  With a `.claude/skills/grove-apply/` an earlier Grove wrote, `grove init`
  removes it and names `grove-apply` among what it removed. Moved under
  `rules.skills.implement`, the lines are given with the implement
  instructions, and `grove check` says there are no problems.
- **Archive checks the fold** (reference, `grove archive`). After the main
  line, propose and merge a change that MODIFIES the requirement the main
  line added, and on `fold-impl` mark its task done and paste the
  requirement into `grove/specs/record-editing/spec.md` with one word
  changed. `grove archive <change-id>` says
  > grove/specs/record-editing/spec.md:\<line>: requirement "\<name>" is not as \<change-id> gives it

  and leaves the folder where it is. Copy the requirement word for word,
  wrapped at other places, and `grove archive <change-id>` archives it.
  Paste `## ADDED Requirements` above it, or delete its scenario, and
  `grove check` reports that line.
- **A rule over its limit** (reference, `grove check`). After the main
  line, on a new branch, write a change whose change spec ADDs a
  requirement with a rule of 61 words. `grove check` reports
  > grove/changes/\<folder>/specs/record-editing/spec.md:\<line>: requirement "\<name>" has a rule of 61 words against a limit of 60

  and exits non-zero. Cut a word from the rule and `grove check` is clean.
- **Drop a change** (concepts, "The loop"). `/grove-archive <change-id>` on
  an approved change nobody will build asks why, writes `Status: dropped`
  and the reason in `implementation.md`, and moves it without touching the
  specs. Before that, `grove archive <change-id>` says
  > T-01 is not done in implementation.md; archive a change when every task is done or the file says Status: dropped
- **The target as origin holds it** (concepts, "Approval is a merge";
  coordinating, "A change that waits"; the CI guide). On a fresh fixture,
  after `grove init` and its commit, `git clone --bare .
  ~/tmp/ledger-origin.git`, add it as `origin`, `git fetch origin`, and
  `git clone` it to `~/tmp/ledger-2`. Commit a `notes.txt` on `main` and
  do not push it. `git switch -c budgets` and `/grove-propose Monthly
  budgets in report`: its `.grove.yaml` has `base:` with `origin/main`'s
  full commit, not `main`'s. Commit, then squash-merge it as a host does:
  `git switch main && git reset --hard origin/main && git merge --squash
  budgets && git commit -m "Approve budgets" && git push origin main`. In
  `~/tmp/ledger-2`, `git pull`: `grove check` says there are no problems
  and `grove changes` lists budgets. There, propose a delete change on a
  branch and `git merge --no-ff` it into `main` without pushing:
  `grove changes` lists only budgets; after `git push origin main`, both.
  Then `git init ~/tmp/ledger-ci`, add the bare repository as `origin`,
  `git fetch origin` and `git switch --detach origin/main`, a
  pull-request job's checkout with no local `main`: `grove check` says
  there are no problems and `grove changes` prints what it printed in
  `~/tmp/ledger-2`.
- **Reading at a commit** (reference, `GROVE_AT`; coordinating, "The
  project as data"). After the main line, with the change archived on
  `main`, take the commit that approved it, `A=$(git log --format=%H
  --grep="Approve" -1)`. `GROVE_AT=$A grove changes --json` gives `commit`
  as `$A`, the change as `approved` and its T-01's `files` as its
  `Files:` line names them; `grove changes` with `GROVE_AT` unset, or set
  to the empty string, lists nothing. `GROVE_AT=$A grove instructions
  implement --runner <change-id>` prints the instructions to build it as
  `main@<A>` holds it. `GROVE_AT=nonesuch grove check` prints
  > grove: GROVE_AT names no commit of this repository: "nonesuch"

  and exits non-zero. `GROVE_AT=$A grove claim <change-id>` reads the
  fetched target, as without it. In a clone whose `main` is behind
  `origin/main`, `GROVE_AT=origin/main grove archive <change-id>` checks
  the fold from where the branch left `origin/main`.
- **What a change plans** (coordinating, "The project as data"). Approve a
  change whose T-01 names `ledger/cli.py` and `tests/`, and add
  `requests: ["https://github.com/acme/ledger/issues/7", "SCRUM-6"]` to its
  `.grove.yaml`. `grove check` says there are no problems, `grove changes`
  prints the line it printed before, and `grove changes --json` gives its
  T-01 `files`, its `capabilities` as `["record-editing"]` and its
  `requests` as written. Set `requests: 7` and `grove check` reports
  > grove/changes/\<folder>/.grove.yaml:\<line>: requests: expected a list of requests, such as [https://github.com/acme/ledger/issues/7]

  Each cycle in `grove changes --json` has `ready`, which stays true while
  an attempt at it is in flight.

## Decided

Owner, asked whether to add each:

- A review session or `instructions review <id>`, 2026-10-14: "No".
- A top-level `implement <change-id>`, 2026-10-14: "No".
- Whether a session can confirm the Grove files it wrote are valid,
  2026-10-14: "yes"; how: "by calling the CLI?".
- Bubble Tea and Glamour, 2026-10-14: "We need bubble tea and glamour".
- Codex reads repository skills from `.agents/skills/`, typed
  `$grove-<skill>`, 2026-10-15: "I know this is how it works. We don't
  need to verify this."
- The rest of this page's shape is decisions D-33 to D-43 of 2026-10-15.

## Open questions

- Does the reader showing `implementation.md` count as reading it under rule
  3? Owner: "No, but im not certain." Until settled, the reader shows it.
- The wording of phase 3's `check` messages and the JSON's `root`-relative
  paths. Owner's lean, from Remote Control, 2026-10-20: "the wording is
  fine for now".

## Assumptions to confirm

Agent inference, not the owner's decisions (`CLAUDE.md`).

- `grove.yaml` fields and defaults: `root: grove`, `target: main`,
  `agents` (left out or empty, `claude` and `codex` as skills), `schema: default`, `context`, and `rules`, with `documents` keyed by
  `proposal`, `change-spec`, `tasks`, `implementation` and `spec`, and
  `skills` keyed by a skill.
- `init` never overwrites `grove.yaml` and always rewrites the skills.
  Its second run says "Kept grove.yaml and wrote the Grove skills for claude
  and codex; nothing is committed." A field left out of `grove.yaml` takes
  its default. A harness Grove has no row for, or a form it does not
  have, stops `init` before it writes anything, with `check`'s words.
- `agents` takes only the map of harness to form. The list form,
  `agents: [claude, codex]`, which no release wrote, is a YAML error, not a
  `check` problem; v0.1.0 is the first release, so the change is not marked
  breaking.
- `init` removes Grove's files it no longer writes before it writes the
  rest, so a skill folder linked to another, such as `.claude/skills` to
  `.agents/skills`, keeps its skills.
- `init`'s message groups harnesses by form, skills first ("the Grove
  skills for opencode and commands for claude"), and names what it removed
  by folder ("grove-archive, … from .claude/skills"). It leaves a folder it
  emptied, such as `.claude/commands/grove/`, in place; Git ignores it.
- Detection looks only at the top of the repository, and a `CLAUDE.md` or
  `AGENTS.md` there counts even when it is a link to the other.
- A skill runs `grove` from the PATH of the agent's shell. Every
  `SKILL.md` has one body: it names the user's words `<args>` and says
  that is what the user typed after the skill's name, or nothing (Claude
  Code appends them as `ARGUMENTS:`). A command passes them as
  `$ARGUMENTS`, and its file has only a `description` above its body.
- OpenCode's skills are not typed: Grove writes no `opencode/slash`
  metadata, since the skill files are shared with other harnesses; typing
  is what OpenCode's commands are for.
- Pi's one-time step is trusting the project when Pi asks, or `/trust`.
- `review` takes no argument and compares the current branch's last commit
  with the target, so uncommitted files are not shown. A change counts as
  approved by the merge when the target holds no change with its ID; with
  none, the first line is "Merging <branch> into main approves no new
  change."
- `instructions propose` tells a change ID (`YYMMDD-xxxxx`) from a
  description by its form.
- `archive` moves the folder, refusing a fold that does not match; the
  agent does the reconciliation, from `instructions archive`. Both read the change from the working tree, where
  `implementation.md` is, and neither checks that the change is approved.
- Every skill commits only when the owner or its `rules` ask; otherwise
  the owner commits after archiving (getting started §6).
- A blocked task's question is answered in the words that start a later
  session on the branch, or by an `Answer:` line under it.
- `changes` lists approved changes that are not archived; drafts on the
  current branch are shown by `review`, not by `changes`.
- IDs use the UTC date.
- Explore's instructions offer no document to fill in.
- A change's ID is the start of its folder name. `check` reports a change
  folder whose name does not start with an ID.
- A new change's folder name is its ID and a slug the agent chooses from the
  title; Grove allocates the ID and `created` timestamp.
- The fixture's "Planned for 0.4" leaves out the direction note's
  `imports/2024.csv` and its import item; no step needs them.
- The project index lists each approved change's capabilities (the
  `<capability>` folders of its files) and what it waits on, rather than
  dependencies Grove works out as candidates. Propose names the likely ones
  from it. It also names, under each of two approved changes neither of
  which depends on the other, each requirement of a capability both have
  an ADDED, MODIFIED or REMOVED block for, comparing names, not texts.
- `grove changes` writes `waits on <id>, <id>` after `approved`, and
  nothing for a change whose dependencies are all archived as finished.
- A change with no dependency leaves `depends_on` out; `depends_on: []` is
  reported like any other empty field.
- `base` comes from `{{commit}}`, a placeholder only Grove's `.grove.yaml`
  template fills; `{{base}}` stays the short commit in schema templates.
- The docs page for coordinating changes is `docs/coordinating.md`.
- `check` and `instructions implement` look for what `depends_on` names among
  the working tree's changes, open and archived, and not on the target; a
  branch holds the target's archive as of where it started. `changes` reads
  the target.
- The stale check compares a requirement's text below its heading, trimmed,
  by name: the working tree's maintained spec against what it was at
  `base`, what the change itself gives it, and what each change it depends
  on, directly or through others, gives it. One missing from the working
  tree was removed. A requirement the maintained spec did not have at
  `base` is not compared. A `base` that is not a commit is reported.
- `instructions implement <cycle-id>` orders the target cycle's changes
  that the working tree has not archived: each after its dependencies,
  otherwise by `created`. It prints the list, the loop and the cycle file;
  each change's own instructions come from `instructions implement
  <change-id>`, run by the session, with the cycle's members in build order and that change's place
  among them. A member of a cycle the target holds that is not done gets
  that list whichever way it is run.
- Implement ends by running the archive instructions; `/grove-archive` stays
  for dropping a change and for archiving by hand.
- `grove changes --json` gives paths under the root, with `root` at the
  top, rather than from the repository's top; `state` is worked out when
  the project is read; a field with no value is left out; a change's
  capabilities and problems are not in it.
- `grove version` prints one line, `grove <version>`, without a leading
  `v`, as `grove 0.1.0`; a release build sets it, `go install` of a tag
  takes the tag, and a build with no version recorded says `dev`.
- `install.sh` takes a tag as the release names it (`v0.1.0`), not a bare
  version, and replaces a `grove` already in the folder without asking. It
  says "Installed grove in <dir>." and, when that folder is not on PATH,
  "<dir> is not on your PATH; add it to run grove."; each failure is one
  line starting "grove: ".
