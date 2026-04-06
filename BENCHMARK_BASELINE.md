# Benchmark Baseline

## Purpose

This document decides the first benchmark path for the faithful baseline.

The benchmark path matters because benchmark evidence is an admission authority
in Darwin Gödel Machine. This is not a secondary integration detail.

## Decision

The first faithful benchmark path will be SWE-bench-style evaluation, not
Polyglot.

Initial rollout order:

1. SWE-bench small subset
2. SWE-bench medium subset
3. broader SWE-bench path as the harness stabilizes
4. Polyglot path after the first benchmark path is reliable

## Why SWE-Bench First

### Reason 1: It is the primary path in the public runtime spine

The reference upstream centers `coding_agent.py`, `self_improve_step.py`, and
`DGM_outer.py` around a SWE-bench-shaped workflow. Polyglot exists, but it is a
secondary variant rather than the main behavioral trunk.

### Reason 2: It matches the coding-agent contract most directly

SWE-bench-style tasks fit the core DGM pattern:

- receive an issue or problem statement
- edit a repo
- run evaluation
- score improvement

That is exactly the contract we need for faithful-v1.

### Reason 3: It keeps parity understandable

If we start with SWE-bench-style evaluation first, we can compare our first
working loop more directly against the reference upstream structure.

### Reason 4: It reduces split-brain implementation early

Trying to build both SWE-bench and Polyglot on day one would dilute effort
across:

- two dataset paths
- two harness variants
- two benchmark reporting surfaces

That is not the best use of early implementation time.

## What "SWE-Bench-Style" Means Here

For faithful-v1, the benchmark path should preserve these properties:

- task input is a coding problem tied to a repository
- the agent modifies code in a workspace
- evaluation is empirical and automated
- task-level and summary-level results are persisted
- benchmark outcomes feed archive admission

The initial Go port does not need to reproduce full paper-scale benchmark
coverage immediately, but it does need to preserve this shape.

## Staged Rollout

### Stage A: Small Subset Baseline

Goal:

- prove the end-to-end DGM loop with a bounded task set

Requirements:

- stable dataset fixture or task list
- sandboxed candidate execution
- normalized benchmark result type
- archive admission based on benchmark outcome

Success criteria:

- one full outer-loop iteration can run against the small subset

### Stage B: Medium Subset Expansion

Goal:

- verify that the same benchmark contract scales beyond the tiny baseline

Requirements:

- stable task batching
- reproducible reporting
- artifact capture under longer runs

Success criteria:

- multiple iterations can run without redesigning the benchmark interface

### Stage C: Broader SWE-Bench Path

Goal:

- move from a proof-of-loop benchmark path toward a research-usable path

Requirements:

- stronger harness reliability
- better timeout and failure handling
- reproducible comparison reporting across archived agents

## Polyglot Policy

Polyglot is not dropped. It is staged.

Polyglot should enter after the first benchmark path already works because:

- it is easier to reason about parity once one benchmark path is stable
- it avoids splitting the first implementation pass
- it still fits naturally under the same `internal/benchmark` abstraction later

## Benchmark Harness Requirements

The first benchmark adapter must provide:

- stable suite identifier
- explicit task list selection
- sandbox execution contract
- normalized task-level result records
- normalized summary result record
- artifact capture for failures

## Normalized Result Shape

The benchmark layer should emit a common result type that includes at least:

- `suite_name`
- `task_count`
- `resolved_count`
- `unresolved_ids`
- `resolved_ids`
- `empty_patch_ids` where applicable
- `accuracy_score`
- `artifact_manifest_ref`

This keeps archive policy decoupled from benchmark-specific raw files.

## Deferred Items

These are intentionally deferred until after the first faithful benchmark path:

- Polyglot support
- full-breadth benchmark coverage
- deeper benchmark-family comparisons
- multi-benchmark archive scoring

## Non-Goals For The First Benchmark Pass

The first pass does not need to:

- reproduce exact paper numbers
- maximize throughput
- support every benchmark switch the Python repo has
- support all benchmark families simultaneously

It does need to preserve the benchmark's role as empirical gatekeeper.

## Implementation Consequence

The first benchmark package to build should be:

- `internal/benchmark/swebench`

And the first benchmark CLI surface should look roughly like:

- `dgm bench swebench`
- `dgm evolve --benchmark swebench-small`

## Decision Summary

The first faithful benchmark path is SWE-bench-style, starting with the small
subset.

That is the committed baseline for faithful-v1.
