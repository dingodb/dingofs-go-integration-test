# Binary acceptance results design

## Intent

Formal cluster acceptance must answer a binary question: a case with a declared product contract passes or fails. Exploratory crash diagnostics remain useful, but they must not affect formal acceptance totals, completion, batch selection, or stop rules.

## Goals

- Exclude cases tagged `diagnostic` from the cluster-40 acceptance ledger and generated validation batches.
- Keep the diagnostic cases and their eight cache-mode groups runnable through a dedicated diagnostic suite.
- Make the combined formal crash suite contain only contract-bearing recovery cases.
- Report formal totals dynamically instead of embedding the historical 127-case count.

## Non-goals

- Do not convert unsynced-write observations into durability promises.
- Do not delete diagnostic definitions, execution code, reports, or evidence.
- Do not reinterpret historical `OBSERVED` results as `PASS`.

## Chosen approach

The acceptance ledger filters registered cases by the existing `diagnostic` tag. The formal `crash-boundaries-all` suite excludes diagnostic groups, while `crash-diagnostics-all` remains the explicit opt-in entry point. This preserves diagnostic capability without allowing `OBSERVED` to enter formal acceptance accounting.

## Alternatives considered

- Treat `OBSERVED` as `PASS`: rejected because no product contract was proven.
- Convert close-only and unsynced behavior into strict assertions: rejected because the test framework cannot invent persistence guarantees.

## Acceptance criteria

- The formal ledger contains 125 cases and neither diagnostic case ID.
- Formal ledger accounting remains exclusive and sums to its dynamic total.
- Generated batches contain no diagnostic case or diagnostic group.
- `crash-boundaries-all` has five strict recovery groups (one fdatasync and four fsync); `crash-diagnostics-all` retains all eight diagnostic groups.
- Existing diagnostic execution tests remain valid.
