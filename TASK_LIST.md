# Darwin-Godel Task List

## Status Key

- `[ ]` not started
- `[x]` done

## Phase 0: Design Lock

- [x] Create an initial project plan.
- [x] Create an initial decomposed task list.
- [x] Define the exact fidelity target against the reference DGM repo and paper.
- [x] Write a Python-to-Go module mapping for the reference repo.
- [x] Document the local inference provider contract and required capabilities.
- [x] Document the sandbox threat model and default safety policy.
- [x] Decide the first benchmark path for the faithful baseline.
- [x] Define the archive schema and lineage schema.
- [x] Define the candidate run schema and artifact manifest format.
- [x] Write a short "allowed deviations" note so future changes do not quietly drift from the original system.

## Phase 1: Go Project Skeleton

- [x] Create `go.mod` and the initial CLI entrypoint.
- [x] Add a config loader for provider, sandbox, archive, and benchmark settings.
- [x] Add a structured logger and JSONL run-log writer.
- [x] Create the initial package layout under `internal/`.
- [x] Define Go types for `AgentSnapshot`, `ArchiveEntry`, and `CandidateRun`.
- [x] Add archive persistence, preferably SQLite-backed for replayability.
- [x] Add fixture loading for prompts and seed-agent definitions.
- [x] Add a seed command that creates the initial archive state.
- [x] Add a replay command that prints a prior run bundle.
- [x] Add a smoke test covering archive initialization and run logging.

## Phase 2: Provider Integration

- [x] Implement the provider interface.
- [x] Implement the local provider adapter.
- [x] Add timeout, retry, and structured-output validation logic.
- [x] Add prompt rendering utilities for mutation and coding-agent calls.
- [x] Add request and response hashing for reproducibility.
- [x] Add a provider dry-run command for connectivity checks.
- [x] Add tests for malformed model output and retry behavior.

## Phase 3: Agent Snapshot and Mutation Loop

- [x] Define the on-disk layout for a runnable agent snapshot.
- [x] Implement parent-agent materialization into a candidate workspace.
- [x] Implement mutation prompt construction from the parent agent state.
- [x] Implement candidate patch application and structural validation.
- [x] Persist mutation summaries and parent-child lineage.
- [x] Add a command that generates a candidate agent without evaluating it.
- [x] Add tests for candidate materialization and validation failures.

## Phase 4: Sandboxed Evaluation

- [x] Implement Docker sandbox creation.
- [x] Implement restricted workspace mounts and output capture.
- [x] Define the benchmark runner interface.
- [x] Implement the first benchmark adapter.
- [x] Normalize benchmark output into a common result type.
- [x] Capture stdout, stderr, exit status, timing, and artifact paths.
- [x] Persist full benchmark reports into run bundles.
- [x] Add tests for sandbox startup, timeout handling, and failed runs.

## Phase 5: Archive Admission and Open-Ended Search

- [x] Implement parent selection from the archive.
- [x] Implement archive insertion rules.
- [x] Implement quality scoring from benchmark output.
- [x] Implement novelty scoring for archive diversity.
- [x] Implement lineage-path persistence and archive browsing.
- [x] Add a command that runs one full outer-loop iteration.
- [x] Add a command that runs multiple iterations with configurable limits.
- [x] Add tests that verify multiple branches can coexist and be re-selected.

## Phase 6: Faithfulness Review Against Public DGM

- [x] Review the reference repo file-by-file and map each major behavior to the Go port.
- [x] Compare the Go outer loop against `DGM_outer.py`.
- [x] Compare the Go self-improvement flow against `self_improve_step.py`.
- [x] Compare the coding-agent contract against `coding_agent.py`.
- [x] Compare prompt assets and tool surfaces against the reference repo.
- [x] Write a `PARITY_NOTES.md` document listing exact matches, approximations, and known gaps.
- [x] Decide which missing behaviors are required before calling the port faithful-v1.

## Phase 7: Benchmark Expansion

- [ ] Add a SWE-bench-style evaluation path.
- [ ] Add dataset preparation docs for that path.
- [ ] Add artifact capture for benchmark-instance-specific failures.
- [ ] Add a Polyglot-style evaluation path if still required for parity.
- [ ] Add multi-benchmark summary reporting across archive entries.

## Phase 8: Hardening and Observability

- [ ] Add archive inspection commands.
- [ ] Add run-diff and lineage-diff utilities.
- [ ] Add benchmark trend reporting over generations.
- [ ] Add cleanup and retention policies for run artifacts.
- [ ] Add crash-safe resume support for interrupted outer-loop runs.
- [ ] Add configuration validation for provider, Docker, and benchmark prerequisites.

## Phase 9: Optional Enhancements After Faithful Baseline

- [ ] Add AST-derived structural summaries for changed files.
- [ ] Use structural summaries as novelty and safety hints, not as acceptance criteria.
- [ ] Add reviewer or critic passes for candidate validation.
- [ ] Add parallel worker execution for candidate evaluation.
- [ ] Add richer archive analytics and plots.

## Suggested Execution Order

- [ ] Finish all remaining Phase 0 items.
- [ ] Complete Phase 1 and Phase 2 before attempting full benchmark wiring.
- [ ] Complete Phase 3 and Phase 4 before tuning archive policies.
- [ ] Complete Phase 5 before claiming DGM behavior is present.
- [ ] Complete Phase 6 before claiming the port is faithful.
