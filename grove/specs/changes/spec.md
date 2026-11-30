# Changes

## Purpose

`grove changes` lists the approved changes the target holds and prints
them as data, and `grove archive` moves a finished or dropped change to
the archive. Owners reading what is approved, scripts reading the JSON,
and the archive skill rely on it. "In flight", "a loose change" and
"overlap" are as the [runs](../runs/spec.md) spec defines them.

## Boundaries

This covers `grove changes`, `grove changes --json`, the `requests`
field of a change's `.grove.yaml` and `grove archive`'s refusal of a
change that is neither finished nor dropped. How `grove
changes` shows a change's cycle belongs to
[cycles](../cycles/spec.md), "Show cycles"; checking the fold before
archiving belongs to [requirements](../requirements/spec.md).

## Requirements

### Requirement: List approved changes

When the owner runs `grove changes`, the system shall print one line for
each change the target holds that is not archived, giving its ID, its
title and `approved`, followed, when its `depends_on` names changes the
target does not hold archived as finished, by `waits on` and their IDs.

#### Scenario: A change that waits

- GIVEN the target approves changes A and B, B with `depends_on: [A]`,
  neither archived
- WHEN the owner runs `grove changes`
- THEN A's line ends `approved`, and B's line ends `approved  waits on A`

#### Scenario: Its dependency archived

- GIVEN the target holds A archived as finished and approves B with
  `depends_on: [A]`
- WHEN the owner runs `grove changes`
- THEN A has no line, and B's line names nothing it waits on

#### Scenario: A draft

- GIVEN change D is in the working tree and not in the target
- WHEN the owner runs `grove changes`
- THEN D has no line

### Requirement: Print the project as data

When the owner runs `grove changes --json`, the system shall print one
JSON object, the project value `grove serve` answers `/api/project` with
(serve spec, "The project value"): `root`, `target`, `commit` (the
target's full commit), `read` (the time of the read), `specs` (the
maintained specs), `changes`: every change the target holds, archived
ones included, each with `id`, `path` (its main document under `root`),
`title`, `created`, `description`, `schema`, `depends_on`, `base`,
`state` (`approved`, `archived`, or `dropped` for a change archived
without being built), `waits_on` (what `depends_on` names that is not
archived as finished), `tasks`, each task with `id`, `title` and `status`
(its `Status:` line in `implementation.md`), `cycle` (the cycle not done
that lists it), `ready` (approved and waiting on nothing), for a loose
change and no other `claimable` (whether `grove claim` given its ID
would record an attempt now) and `verdict` (one sentence saying that it
would, or why not, as the serve spec's "Readiness of each change in no
cycle" gives it), and `files` (its documents under `root`), leaving out
a field that has no value; and `cycles`, `branches`, `runs`, `history`
and `problems` as the serve spec gives them for `/api/project`.

#### Scenario: One approved, one archived

- GIVEN the target approves B, with `depends_on: [A]` and one task, and
  holds A archived with its one task `Status: done`
- WHEN the owner runs `grove changes --json`
- THEN `changes` holds B with `state` `approved` and `waits_on` absent,
  and A with `state` `archived`, its `path` under `changes/archive/`, and
  its task's `status` `done`

#### Scenario: A dropped change

- GIVEN the target holds change C archived with `implementation.md` saying
  `Status: dropped`
- WHEN the owner runs `grove changes --json`
- THEN C's `state` is `dropped`

#### Scenario: No implementation yet

- GIVEN the target approves C, whose `implementation.md` is not on the
  target, and C has no `description`
- WHEN the owner runs `grove changes --json`
- THEN C's tasks have no `status`, and C has no `description` key

#### Scenario: Cycles and attempts

- GIVEN the target holds cycle K, marked `unattended`, listing approved
  changes A and B, B with `depends_on: [A]`, and `origin/grove/runs`,
  fetched, holds a record naming K from host H
- WHEN the owner runs `grove changes --json`
- THEN `cycles` holds K with its members A then B and a verdict that it is
  in flight, B's `cycle` is K, B has no `claimable` key, and `runs` holds
  the record with H and `in_flight` true

#### Scenario: A change in no cycle

- GIVEN the target approves C, which no cycle lists and which waits on
  nothing, and no change is in flight
- WHEN the owner runs `grove changes --json`
- THEN C's `ready` is true, its `claimable` is true and its `verdict`
  says `grove claim <C's ID>` would claim it

#### Scenario: A change in flight

- GIVEN `origin/grove/runs`, fetched, holds a record naming loose change
  C from host H, and the target does not hold C archived
- WHEN the owner runs `grove changes --json`
- THEN C's `ready` is true, its `claimable` is false and its `verdict`
  says it is in flight, naming the attempt and H

#### Scenario: A branch with work

- GIVEN branch `build-B` from the target holds B's `implementation.md`
  with T-01 `Status: done`, and the target approves B
- WHEN the owner runs `grove changes --json`
- THEN `branches` holds a row naming `build-B` with B in progress and T-01
  done

#### Scenario: The same value as the page

- GIVEN `grove serve` running in the checkout
- WHEN the owner runs `grove changes --json` and asks the server for
  `/api/project`
- THEN the two objects are equal but for `read`

### Requirement: Archive only a finished or dropped change

When the agent or the owner runs `grove archive <change-id>`, the system
shall refuse, naming the first task that is not done, unless the change's
`implementation.md` gives every task in `tasks.md` `Status: done` or says
`Status: dropped`; otherwise it shall move the change's folder to
`changes/archive/` under the root and commit nothing.

#### Scenario: A task not done

- GIVEN change C's `tasks.md` has T-01 and T-02, and its
  `implementation.md` gives T-01 `Status: done` and T-02 `Status: blocked`
- WHEN `grove archive C` runs
- THEN C's folder does not move, and Grove says T-02 is not done in
  `implementation.md`

#### Scenario: Every task done

- GIVEN every task of C is `Status: done` in its `implementation.md`
- WHEN `grove archive C` runs
- THEN C's folder is under `changes/archive/`, Grove says so and that
  nothing is committed, and `git status` shows the move uncommitted

#### Scenario: A dropped change

- GIVEN C's `implementation.md` says `Status: dropped`, and no task is
  done
- WHEN `grove archive C` runs
- THEN C's folder moves to `changes/archive/`

### Requirement: Show what is undecided and blocked

When the owner runs `grove changes`, the system shall end the line of a
change whose main document's "Open questions" section holds anything
once HTML comments are removed, other than "None" with an optional
period in any case, with `open questions`, and the line of a change whose
`implementation.md` on the target gives tasks `Status: blocked` with
their IDs and `blocked`, each after what the line says today and two
spaces; and when the owner runs `grove changes --json`, it shall give
each change that has open questions `open_questions`, the section's text
without its HTML comments.

#### Scenario: Questions and a blocked task

- GIVEN the target approves change C, whose proposal's "Open questions"
  says "Should IDs be six digits? Blocks T-02.", and whose
  `implementation.md` gives T-01 `Status: done` and T-02 and T-04
  `Status: blocked`
- WHEN the owner runs `grove changes`
- THEN C's line ends `approved  open questions  T-02, T-04 blocked`
- WHEN the owner runs `grove changes --json`
- THEN C's `open_questions` is "Should IDs be six digits? Blocks T-02."

#### Scenario: None

- GIVEN the target approves change D, whose proposal's "Open questions"
  holds the template's HTML comment and "None."
- WHEN the owner runs `grove changes` and `grove changes --json`
- THEN D's line ends `approved`, and D has no `open_questions` key

#### Scenario: Blocked only on a branch

- GIVEN the target approves change B with no `implementation.md`, and
  branch `build-b` holds B's `implementation.md` with T-02
  `Status: blocked`
- WHEN the owner runs `grove changes` on the target's checkout
- THEN B's line names no blocked task

#### Scenario: Waiting and in a cycle

- GIVEN the target approves C, with `depends_on: [A]` and A not archived,
  listed by cycle K, and C's proposal has an open question
- WHEN the owner runs `grove changes`
- THEN C's line ends `waits on A  in cycle K  open questions`

## Known discrepancies

None recorded.

## Open questions

None.

## History

- [261023-338jz](../../changes/archive/261023-338jz-plain-docs-exact-specs/) Plain docs, exact specs
- [261108-7grt3](../../changes/archive/261108-7grt3-the-project-as-json/) The project as JSON
- [261108-cns75](../../changes/archive/261108-cns75-show-what-is-undecided-and-blocked/) Show what is undecided and blocked
- [261122-7vht2](../../changes/archive/261122-7vht2-claim-a-change-by-name/) Claim a change by name, and more than one piece of work at once
