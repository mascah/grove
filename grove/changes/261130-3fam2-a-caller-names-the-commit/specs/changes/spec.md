# Changes to changes

The changes that change 261130-3fam2 proposes to the requirements of
[changes](../../../../specs/changes/spec.md). This is future work: nothing
here describes the target branch until the change is implemented and the
maintained spec is reconciled.

"Print the project as data" stands as it is: these requirements add fields
to the object it describes and remove none.

## ADDED Requirements

### Requirement: Give what each change plans

When the owner runs `grove changes --json`, the system shall give each
task `files`, the paths its `Files:` line names in the order it names
them, and each change `capabilities`, the capabilities it has a change
spec for, sorted, leaving out either where there is none.

#### Scenario: Files and a capability

- GIVEN the target approves change C, whose T-01 names `ledger/cli.py` and
  `tests/`, with a change spec for `record-editing`
- WHEN the owner runs `grove changes --json`
- THEN C's T-01 has `files` `["ledger/cli.py", "tests/"]`, C's
  `capabilities` is `["record-editing"]`, and C's own `files` still lists
  its documents

#### Scenario: No change spec

- GIVEN the target approves change D, which has no change spec
- WHEN the owner runs `grove changes --json`
- THEN D has no `capabilities` key

### Requirement: Say whether a cycle is ready, whatever is claimed

When the owner runs `grove changes --json`, the system shall give each
cycle `ready`, true when the target as the command reads it holds it as a
buildable cycle (runs spec), whatever `grove/runs` records; and where
`ready` is false, the cycle's `verdict` shall say why.

#### Scenario: A buildable cycle in flight

- GIVEN buildable cycle K, and a record on `grove/runs` that names K, whose
  members the target does not hold archived
- WHEN the owner runs `grove changes --json`
- THEN K's `ready` is true and its `claimable` is false

#### Scenario: A stale plan

- GIVEN cycle M, whose member D changed on the target since M's plan
- WHEN the owner runs `grove changes --json`
- THEN M's `ready` is false, and its `verdict` says it is stale and names
  D

#### Scenario: A cycle done

- GIVEN cycle N, every member archived
- WHEN the owner runs `grove changes --json`
- THEN N's `ready` is false and its `verdict` says it is done

### Requirement: A change names the requests it answers

Where a change's `.grove.yaml` holds `requests`, a list of strings none of
them empty, the system shall accept it in `grove check` and give it as the
change's `requests` in `grove changes --json`, reading nothing else from
it; and `grove check` shall report a `requests` that is anything else.

#### Scenario: Two requests

- GIVEN the target approves change C, whose `.grove.yaml` holds `requests:
  ["https://github.com/acme/ledger/issues/7", "SCRUM-6"]`
- WHEN the owner runs `grove check` and `grove changes --json`
- THEN `grove check` reports nothing for the field, and C's `requests`
  holds those two strings in that order

#### Scenario: None

- GIVEN change D's `.grove.yaml` holds no `requests`
- WHEN the owner runs `grove changes --json`
- THEN D has no `requests` key

#### Scenario: Not a list

- GIVEN change E's `.grove.yaml` holds `requests: 7`
- WHEN the owner runs `grove check`
- THEN it reports the file at that line, saying `requests` expects a list
  of requests, and exits non-zero

#### Scenario: A request gates nothing

- GIVEN loose change C waits on nothing, no change is in flight, and C's
  `requests` names an issue that does not exist
- WHEN the owner runs `grove changes` and `grove claim <C>`
- THEN C's line is as it would be with no `requests`, and C is claimed
