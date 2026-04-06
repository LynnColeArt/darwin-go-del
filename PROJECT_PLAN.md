# Darwin-Godel

## Goal

Build a faithful Go port of the public Darwin Gödel Machine (DGM) system described in:

- Paper: `https://arxiv.org/abs/2505.22954`
- Reference upstream: `https://github.com/jennyzzt/dgm`
- Implementation upstream: `https://github.com/LynnColeArt/darwin-go-del.git`

The port should preserve the original system's core behavior:

1. Maintain an archive of coding agents.
2. Sample an agent from the archive.
3. Use a foundation model to modify that agent into a new candidate agent.
4. Evaluate the candidate empirically on coding benchmarks.
5. Update the archive based on quality, novelty, and lineage.
6. Repeat under sandboxing and explicit safety controls.

This project is not a loose "DGM-inspired" experiment. It is a systems-faithful reimplementation with a Go control plane and a local inference provider.

## Scope

### In Scope

- A Go-first orchestration layer for the DGM outer loop.
- A faithful archive, lineage, mutation, evaluation, and selection workflow.
- A local provider adapter for model calls.
- Sandboxed execution for model-generated changes and benchmark runs.
- Replayable logs, run bundles, and archive metadata.
- A benchmark harness that starts faithful to the public DGM shape, even if the first runnable benchmark set is narrower than the full paper setup.

### Out of Scope For Initial Delivery

- Reproducing the exact paper scores on SWE-bench and Polyglot.
- Recreating every Python implementation detail line-for-line.
- Distributed execution across multiple machines.
- Full UI work.
- Experimental enhancements that materially change the original loop before the faithful baseline exists.

## Fidelity Targets

The implementation should preserve these properties from the paper and reference upstream repo:

- Empirical validation, not proof-based self-modification.
- Open-ended search through an archive of agents rather than single-path hill climbing.
- Agent self-improvement through code, prompt, tool, and workflow changes.
- Benchmark-gated acceptance into the archive.
- Sandbox-first execution of untrusted generated artifacts.
- Explicit run logging and lineage tracking.

The implementation may intentionally differ in these areas:

- Programming language: Go instead of Python.
- Provider backend: local inference provider instead of the original hosted-provider setup.
- Internal module boundaries, as long as behavior is preserved.
- Exact storage format, if the Go design yields cleaner replay and analysis.

## Working Assumptions

- The local inference provider exposes an OpenAI-compatible or near-compatible API surface.
- Docker is available for sandboxed evaluation.
- We can begin with a narrowed benchmark harness before attempting a full SWE-bench and Polyglot reproduction.
- Benchmark artifacts, prompts, and tool contracts should remain close to the reference upstream repo unless a deviation is necessary for the Go runtime.

## Architecture

### Top-Level Layout

```text
darwin-godel/
  cmd/dgm/
  internal/archive/
  internal/agent/
  internal/benchmark/
  internal/lineage/
  internal/mutate/
  internal/provider/
  internal/prompting/
  internal/runlog/
  internal/sandbox/
  internal/selection/
  internal/tools/
  internal/workspace/
  prompts/
  fixtures/
  docs/
```

### Core Runtime Components

`cmd/dgm`

- Main entrypoint.
- CLI for outer-loop execution, replay, archive inspection, and benchmark runs.

`internal/archive`

- Stores archive entries, parent-child relationships, benchmark summaries, novelty metadata, and replay pointers.
- Responsible for archive insertion policy and retrieval.

`internal/agent`

- Materializes an agent snapshot into a runnable workspace.
- Defines the coding-agent contract, tool access, prompt surfaces, and runtime settings.

`internal/mutate`

- Drives the self-improvement step.
- Builds mutation prompts, asks the provider for changes, applies edits, and emits a candidate agent bundle.

`internal/benchmark`

- Runs empirical validation against benchmark tasks.
- Produces normalized metrics and pass/fail outcomes.

`internal/sandbox`

- Creates isolated evaluation environments.
- Executes candidate agents and benchmarks in Docker.

`internal/provider`

- Wraps the local inference provider.
- Handles chat completions, tool-calling compatibility, retries, timeouts, and structured outputs.

`internal/selection`

- Chooses archive parents for mutation.
- Computes archive-admission decisions using quality and novelty policies.

`internal/lineage`

- Tracks ancestry, mutation reason, benchmark provenance, and replay metadata.

`internal/runlog`

- Writes JSONL or SQLite-backed run records, event traces, and artifact manifests.

## Data Model

### Agent Snapshot

Represents a single runnable coding agent version.

Fields should include:

- `agent_id`
- `parent_agent_id`
- `generation`
- `workspace_manifest`
- `prompt_bundle_version`
- `tool_bundle_version`
- `mutation_summary`
- `created_at`

### Archive Entry

Represents an accepted agent in the open-ended archive.

Fields should include:

- `archive_entry_id`
- `agent_id`
- `quality_score`
- `novelty_score`
- `selection_weight`
- `benchmark_summary`
- `lineage_path`

### Candidate Run

Represents one mutation-and-evaluation attempt.

Fields should include:

- `run_id`
- `parent_agent_id`
- `candidate_agent_id`
- `mutation_prompt_hash`
- `provider_response_hash`
- `sandbox_image`
- `benchmark_result`
- `archive_decision`

## Core Loop

The Go port should implement this loop explicitly:

1. Select a parent agent from the archive.
2. Materialize the parent agent into a candidate workspace.
3. Ask the provider to propose self-improvements.
4. Apply and validate the candidate changes structurally.
5. Run the candidate in a sandbox against coding benchmarks.
6. Compute quality and novelty scores.
7. Decide whether to insert the candidate into the archive.
8. Persist all lineage, logs, prompts, and benchmark artifacts.

## Phased Delivery

### Phase 0: Design Lock

Objective:

- Lock the fidelity boundary before code grows.

Deliverables:

- Project plan.
- Task list.
- Package map from the reference Python repo to Go modules.
- Agent snapshot schema and archive schema.
- Safety model and sandbox policy.

Exit Criteria:

- We agree on the minimum definition of "faithful port."
- The local provider integration assumptions are documented.

### Phase 1: Control Plane Skeleton

Objective:

- Build a runnable Go project with no fake architecture.

Deliverables:

- `go.mod`
- CLI skeleton
- Config loading
- Archive storage
- Run logging
- Basic agent snapshot model

Exit Criteria:

- The CLI can create a seed archive and record runs.
- The storage model is replayable.

### Phase 2: Provider and Agent Runtime

Objective:

- Make the system capable of generating candidate agents from a parent agent.

Deliverables:

- Provider client
- Prompting layer
- Self-improve step orchestration
- Candidate workspace materialization

Exit Criteria:

- The system can produce a candidate agent artifact from a parent agent using the local provider.

### Phase 3: Sandboxed Benchmark Harness

Objective:

- Replace mock validation with real empirical evaluation.

Deliverables:

- Docker sandbox runner
- Benchmark task adapter
- Normalized benchmark metrics
- Artifact capture for failures

Exit Criteria:

- A candidate agent can be evaluated automatically in isolation and produce a reproducible benchmark report.

### Phase 4: Open-Ended Archive Behavior

Objective:

- Make the system genuinely Darwinian rather than single-trajectory.

Deliverables:

- Parent selection policy
- Archive-admission policy
- Novelty scoring
- Branching lineage tree

Exit Criteria:

- Multiple branches can coexist in the archive and be selected for future mutation.

### Phase 5: Faithfulness Hardening

Objective:

- Close the gap with the reference DGM implementation.

Deliverables:

- Prompt and tool parity review
- Benchmark-contract review
- Replay compatibility checks
- Side-by-side run comparisons against the reference Python implementation where feasible

Exit Criteria:

- We can explain each remaining divergence from the reference DGM repo and why it exists.

### Phase 6: Optional Enhancements

Objective:

- Add improvements after the faithful baseline exists.

Candidate Enhancements:

- AST-derived structural summaries for novelty and safety heuristics
- richer archive analytics
- parallel worker pool
- benchmark-family expansion
- review-agent or critic-agent subloops

Exit Criteria:

- Enhancements remain optional layers, not substitutes for the faithful baseline.

## Safety Model

The system must assume model-generated code can be destructive or malformed.

Required protections:

- Docker-based execution isolation
- explicit workspace boundaries
- restricted filesystem mounts
- network policy decisions documented and configurable
- full artifact capture for every run
- default-deny behavior on malformed candidate bundles

## Benchmark Strategy

Initial benchmark strategy should be staged:

1. Start with a small local coding benchmark harness that preserves the same validation shape as DGM.
2. Add a faithful SWE-bench-style path once the sandbox, provider, and archive loop are stable.
3. Add Polyglot-style reproduction only after the first benchmark path is reliable.

This keeps the loop honest without blocking the whole project on benchmark integration complexity.

## Observability

Every run should emit:

- selected parent
- mutation input summary
- provider request and response hashes
- candidate diff summary
- sandbox execution metadata
- benchmark score breakdown
- archive decision
- lineage updates

Run bundles should be replayable.

## Risks

### Risk: False Fidelity

We might preserve names but accidentally change the behavior.

Mitigation:

- Treat the paper abstract and reference upstream repo loop as the source of truth.
- Write explicit parity notes for each subsystem.

### Risk: Benchmark Integration Dominates the Schedule

The evaluation stack may be the longest pole.

Mitigation:

- Stage benchmark support.
- Keep interfaces stable so benchmark backends can improve without rewriting the loop.

### Risk: Local Provider Differences

Tool calling, output formatting, or latency may differ from the original setup.

Mitigation:

- Normalize through a provider adapter.
- Log all structured-output failures and retry behavior.

### Risk: Unsafe Candidate Execution

Generated agents can damage local state if isolation is weak.

Mitigation:

- Build sandboxing early.
- Make unsafe execution impossible by default.

## Acceptance Criteria For V1

The first meaningful version is complete when:

- A seed agent can be inserted into the archive.
- The outer loop can select a parent, generate a candidate, evaluate it, and record the result.
- The system can maintain multiple archive branches with lineage.
- Benchmark gating is real, sandboxed, and reproducible.
- The major remaining gaps versus the public DGM repo are known and documented.

## Immediate Next Step

Produce a detailed task list with checkboxes, ordered by dependency and grouped by phase, then begin Phase 0 and Phase 1 implementation from that list.
