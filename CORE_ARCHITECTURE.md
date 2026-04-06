# Core Architecture

## Purpose

This document locks the core system law for the `darwin-godel` project before
implementation details spread across packages.

The goal is not to mirror the original Python code shape. The goal is to
preserve the original Darwin Gödel Machine behavior as a governed,
open-ended, self-improving system:

1. observe prior performance and system state
2. propose self-improvements
3. materialize a candidate agent
4. evaluate it empirically in isolation
5. archive the result with lineage and evidence
6. continue search from a growing archive of agents

This document defines the irreducible invariants that the Go port must
preserve.

## Primary Design Rule

Preserve the law of the system, not the shape of the original code.

That means:

- preserve the boundaries between proposal, execution, evaluation, and archive
  admission
- preserve benchmark-gated self-improvement
- preserve open-ended branching through an archive
- preserve isolation and replayability

It does not mean:

- preserve Python module boundaries exactly
- preserve implementation quirks that are not part of the system law

## Core Invariants

### Invariant 1: Self-observation must be explicit

The system must not rely on hidden runtime memory or ambient process state to
decide how to improve itself.

Self-observation must be assembled into explicit artifacts such as:

- benchmark histories
- prior mutation outcomes
- current agent manifest
- prompt and tool bundle references
- lineage summaries
- structural summaries of changed code

### Invariant 2: Self-change must be proposed before it is executed

No component may directly rewrite the active agent and declare success.

Every self-change must pass through:

1. proposal
2. validation
3. candidate materialization
4. sandboxed execution
5. evaluation
6. archive decision

### Invariant 3: Empirical evidence gates improvement

A candidate agent is accepted because it improves benchmark outcomes or meets
the archive's admission criteria, not because its rationale sounds compelling.

Benchmark evidence is the primary admission authority.

### Invariant 4: Archive search must remain open-ended

The system is not a single-line self-rewriter. It is an archive-building
search process with branching lineage.

Multiple high-quality agents may coexist.
Future search can begin from different archived parents.

### Invariant 5: Execution must be isolated

Model-generated candidate agents are untrusted.

They must run in sandboxed environments with controlled permissions and full
artifact capture.

### Invariant 6: Governance boundaries must be legible

The system must make it obvious:

- who may propose changes
- who may execute them
- who evaluates them
- who admits them to the archive
- which system surfaces are mutable
- which surfaces are frozen or operator-gated

## Runtime Authorities

The Go port should implement explicit authorities instead of one large opaque
loop.

### Proposer

Responsibility:

- ask the provider for a candidate self-improvement
- produce a structured `MutationProposal`

Cannot:

- admit an agent to the archive
- bypass validation
- execute candidates directly

### Materializer

Responsibility:

- convert a proposal into a runnable candidate agent snapshot
- apply patches and structural updates in an isolated workspace

Cannot:

- score the candidate
- declare the candidate successful

### Executor

Responsibility:

- run the candidate agent within a sandbox
- execute benchmark tasks under controlled conditions

Cannot:

- widen its own permissions
- change archive state directly

### Evaluator

Responsibility:

- turn run artifacts into benchmark and safety results
- produce normalized evidence for archive admission

Cannot:

- mutate candidate code
- admit candidates unilaterally unless explicitly acting under archive policy

### Archivist

Responsibility:

- store lineage, metrics, novelty data, and artifact references
- maintain archive retrieval and browsing surfaces

Cannot:

- fabricate missing evidence

### Governor

Responsibility:

- enforce mutation-tier rules
- enforce sandbox and authority policies
- reject disallowed changes before expensive execution

Cannot:

- silently downgrade policy violations into warnings

## Core State Machine

Every candidate run should move through an explicit state machine.

```text
Seeded
-> Proposed
-> Validated
-> Materialized
-> Sandboxed
-> Evaluated
-> Admitted | Rejected
```

Rules:

- no state skipping
- no hidden fast path from proposal to archive
- terminal states are `Admitted` and `Rejected`
- all transitions must be logged

## System Entities

### AgentSpec

Defines a runnable coding agent version.

Suggested fields:

- `agent_id`
- `parent_agent_id`
- `generation`
- `prompt_bundle_ref`
- `tool_bundle_ref`
- `workspace_manifest_ref`
- `policy_config_ref`
- `created_at`

### MutationProposal

Defines a proposed self-improvement.

Suggested fields:

- `proposal_id`
- `parent_agent_id`
- `target_surfaces`
- `rationale`
- `patch_set`
- `prompt_hash`
- `provider_response_hash`
- `created_at`

### CandidateRun

Defines one materialized mutation attempt.

Suggested fields:

- `run_id`
- `proposal_id`
- `parent_agent_id`
- `candidate_agent_id`
- `sandbox_spec_ref`
- `benchmark_suite_ref`
- `status`
- `created_at`

### EvaluationResult

Defines normalized benchmark and safety evidence.

Suggested fields:

- `run_id`
- `candidate_agent_id`
- `benchmark_score`
- `benchmark_breakdown`
- `safety_passed`
- `novelty_score`
- `artifact_manifest_ref`
- `completed_at`

### ArchiveEntry

Defines an accepted branch in the archive.

Suggested fields:

- `archive_entry_id`
- `agent_id`
- `quality_score`
- `novelty_score`
- `selection_weight`
- `benchmark_summary`
- `lineage_path`
- `admitted_at`

## Mutation Tiers

Not all self-modification surfaces are equally safe.

The system should classify mutable surfaces into explicit tiers.

### Tier 0: Low-risk behavior surfaces

Examples:

- prompt text
- tool descriptions
- retry strategy
- search heuristics
- formatting and planning scaffolds

Policy:

- allowed early
- benchmark-gated
- no operator intervention required by default

### Tier 1: Workflow and agent logic

Examples:

- task decomposition logic
- edit planning logic
- tool routing behavior
- review or critique workflow

Policy:

- allowed after materialization and full benchmark evaluation
- stronger validation than Tier 0

### Tier 2: Search and admission policy

Examples:

- parent-selection heuristics
- novelty scoring
- archive admission thresholds
- benchmark weighting

Policy:

- treated as high-risk
- should require stronger evidence and explicit policy review

### Tier 3: Governance and safety law

Examples:

- sandbox permissions
- provider permission scope
- filesystem boundaries
- network access policy
- authority model itself

Policy:

- frozen by default
- operator-gated
- not self-mutable in baseline faithful-v1

## Source-Touch Boundary

The running control plane must not live-edit itself in place.

Self-improvement is allowed to touch its own source only through generational
replacement:

1. current runtime selects a parent agent
2. provider proposes a new candidate
3. candidate is materialized in a separate workspace
4. candidate is benchmarked in isolation
5. candidate is archived if accepted
6. future runs may choose that archived candidate as a parent

This preserves self-improvement without allowing unsafe live surgery on the
currently executing process.

## Archive Law

The archive is not just a storage table. It is the organism's search memory.

Archive responsibilities:

- preserve accepted branches
- retain lineage
- preserve benchmark evidence
- support parent selection for future mutation
- support novelty-aware open-ended search

Archive admission requires:

- a completed candidate run
- a valid evaluation result
- preserved artifact references
- lineage metadata
- admission policy approval

Archive rejection should still preserve:

- proposal metadata
- benchmark outcome
- artifact manifest
- rejection reason

Rejected candidates are part of the research record even if they are not part
of the active archive.

## Admission Law

Archive admission should combine:

- quality
- novelty
- policy compliance
- safety outcome

The exact scoring formula can evolve, but the law must remain explicit.

A candidate must not be admitted when:

- benchmark evidence is missing
- safety checks failed
- artifact capture is incomplete
- mutation touched disallowed surfaces

## Persistence Model

Use append-only records for system truth whenever practical.

Recommended durable stores:

- SQLite for canonical records and replayable metadata
- filesystem artifact bundles for bulky outputs

SQLite should hold:

- agents
- mutation proposals
- candidate runs
- evaluation results
- archive entries
- decision log

Artifact bundles should hold:

- candidate workspaces
- patch bundles
- benchmark stdout and stderr
- prompt inputs and outputs
- sandbox manifests
- failure diagnostics

The database stores truth and pointers.
The filesystem stores bulky evidence.

## Observability Requirements

Every candidate run should log:

- selected parent agent
- proposal summary
- target mutation surfaces
- prompt hash
- provider response hash
- candidate diff summary
- sandbox metadata
- benchmark results
- novelty score
- archive decision
- lineage update

These logs must be sufficient to replay and audit the run later.

## Benchmark Contract

The benchmark layer is the empirical judge.

It should provide:

- a reproducible suite identifier
- task-level results
- summary scores
- timing and environment metadata
- artifact capture for failures

The benchmark harness may be staged, but the candidate-admission path must
always be benchmark-gated once a real outer loop exists.

## AST-Derived Structural Summaries

AST is useful, but it is not the judge.

AST-derived summaries may assist:

- mutation targeting
- structural novelty estimation
- safety heuristics
- changed-symbol reporting

AST-derived summaries must not replace benchmark evidence as the archive
admission authority.

## Concurrency Model

Go should be used for clarity, not decorative cleverness.

Guidelines:

- use goroutines for bounded workers such as evaluation jobs or provider calls
- use channels only where they model real ownership transfer or job flow
- prefer explicit structs and state transitions over diffuse concurrent magic
- ensure run logging remains ordered and replayable

Concurrency must not obscure authority boundaries.

## Package Responsibilities

The initial package split should stay close to the system authorities.

- `internal/provider`: model interaction only
- `internal/mutate`: proposal and candidate generation
- `internal/agent`: agent snapshot definitions and materialization
- `internal/sandbox`: isolated execution
- `internal/benchmark`: empirical evaluation
- `internal/archive`: archive persistence and retrieval
- `internal/selection`: parent-selection and admission policy
- `internal/lineage`: ancestry and branch structure
- `internal/runlog`: append-only decision and run logging

This split is preferred because it keeps system law visible in the package map.

## Non-Negotiables For Faithful-v1

The system is not faithful-v1 unless all of these are true:

- it maintains a real archive of agent variants
- it can select parents from that archive
- it can propose and materialize candidate self-improvements
- it evaluates candidates empirically in sandboxed execution
- it records lineage and replayable evidence
- it admits candidates only through explicit archive policy

## Immediate Follow-On Docs

This architecture doc should be followed by:

1. `PYTHON_TO_GO_MAP.md`
2. `PROVIDER_CONTRACT.md`
3. `SANDBOX_POLICY.md`
4. `ARCHIVE_SCHEMA.md`
5. `PARITY_NOTES.md`

Those documents should refine this architecture without changing its law.
