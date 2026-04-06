# Archive Schema

## Purpose

This document defines the durable record model for `darwin-godel`.

The archive is not just a list of successful agents. It is the search memory of
the system. To preserve open-ended evolution, replayability, and benchmark
evidence, the Go port needs an explicit schema for:

- agents
- lineage
- mutation proposals
- candidate runs
- evaluation results
- archive entries
- artifact manifests
- archive decisions

This document defines those records and their relationships.

## Design Principles

### Append-Only Truth

Whenever practical, durable records should be append-only.

The system should prefer:

- new records for new attempts
- explicit decision records
- explicit lineage edges

The system should avoid:

- silently overwriting historical truth
- mutating away evidence after a run completes

### Archive Admission Is A Decision Record

Archive membership must be explicit.

An agent is not "in the archive" because it exists.
It is in the archive because there is an explicit admission decision backed by
evaluation evidence.

### Rejected Candidates Still Matter

Rejected candidates are part of the research history.

The runtime must preserve enough metadata to understand:

- what was proposed
- what ran
- what failed
- why it was rejected

### Filesystem Artifacts Complement The Database

Use a structured database for canonical metadata.
Use artifact bundles on disk for bulky outputs.

The database should store truth and pointers.
Artifact directories should store bulky evidence.

## Storage Strategy

Recommended baseline:

- SQLite for canonical records
- filesystem artifact bundles for prompts, patches, logs, reports, and
  candidate workspaces

SQLite is preferred initially because it is:

- easy to inspect
- replayable
- sufficient for a single-node baseline

## Core Entities

The schema should center around these durable entities.

### 1. AgentSpec

Represents a runnable coding-agent version.

This is the versioned agent object that can be selected as a future parent.

Suggested fields:

- `agent_id`
- `parent_agent_id`
- `generation`
- `prompt_bundle_ref`
- `tool_bundle_ref`
- `workspace_manifest_ref`
- `policy_config_ref`
- `created_from_proposal_id`
- `created_at`

Notes:

- `AgentSpec` existence does not imply archive admission
- an agent can exist as a candidate output without being admitted

### 2. LineageEdge

Represents ancestry between agents.

Suggested fields:

- `edge_id`
- `parent_agent_id`
- `child_agent_id`
- `proposal_id`
- `run_id`
- `relationship_type`
- `created_at`

Suggested `relationship_type` values:

- `mutation`
- `seed`

Notes:

- explicit edges are preferable to reconstructing lineage from ad hoc metadata

### 3. MutationProposal

Represents a proposed self-improvement before or during candidate
materialization.

Suggested fields:

- `proposal_id`
- `parent_agent_id`
- `target_surfaces_json`
- `rationale`
- `prompt_hash`
- `provider_response_hash`
- `proposal_text_ref`
- `created_at`

Notes:

- this record exists even if materialization later fails

### 4. CandidateRun

Represents one concrete materialization and evaluation attempt.

Suggested fields:

- `run_id`
- `proposal_id`
- `parent_agent_id`
- `candidate_agent_id`
- `sandbox_spec_ref`
- `benchmark_suite_ref`
- `status`
- `started_at`
- `completed_at`

Suggested `status` values:

- `proposed`
- `validated`
- `materialized`
- `sandboxed`
- `evaluated`
- `admitted`
- `rejected`
- `failed`

Notes:

- `CandidateRun` is the main execution record
- state transitions should be logged in a separate event log or transition log

### 5. EvaluationResult

Represents normalized benchmark and safety evidence.

Suggested fields:

- `evaluation_id`
- `run_id`
- `candidate_agent_id`
- `benchmark_score`
- `benchmark_breakdown_json`
- `safety_passed`
- `novelty_score`
- `artifact_manifest_id`
- `completed_at`

Notes:

- benchmark evidence should be normalized enough for archive policy decisions
- raw benchmark outputs should still live in artifact bundles

### 6. ArchiveEntry

Represents an admitted agent in the archive.

Suggested fields:

- `archive_entry_id`
- `agent_id`
- `evaluation_id`
- `quality_score`
- `novelty_score`
- `selection_weight`
- `benchmark_summary_json`
- `lineage_path_json`
- `admitted_at`

Notes:

- `ArchiveEntry` is the searchable/admissible search-memory object
- an agent should not be sampled as a parent unless it has an archive entry

### 7. ArchiveDecision

Represents the explicit outcome of archive review for a candidate run.

Suggested fields:

- `decision_id`
- `run_id`
- `candidate_agent_id`
- `decision`
- `reason`
- `policy_version`
- `decided_at`

Suggested `decision` values:

- `admit`
- `reject`

Notes:

- archive admission is a decision record, not an implied side effect

### 8. ArtifactManifest

Represents the set of filesystem artifacts associated with a run.

Suggested fields:

- `artifact_manifest_id`
- `run_id`
- `root_path`
- `prompt_input_path`
- `prompt_output_path`
- `workspace_snapshot_path`
- `patch_bundle_path`
- `stdout_path`
- `stderr_path`
- `benchmark_report_path`
- `metadata_path`
- `created_at`

Notes:

- the manifest is the bridge between canonical metadata and bulky disk outputs

### 9. SelectionRecord

Represents parent selection for a new proposal cycle.

Suggested fields:

- `selection_id`
- `selected_agent_id`
- `archive_entry_id`
- `selection_policy`
- `selection_score_json`
- `run_group_id`
- `selected_at`

Notes:

- parent selection should be explicit for replay and analysis

## Suggested Relational Layout

The SQLite schema should likely include these tables:

- `agent_specs`
- `lineage_edges`
- `mutation_proposals`
- `candidate_runs`
- `evaluation_results`
- `archive_entries`
- `archive_decisions`
- `artifact_manifests`
- `selection_records`
- `transition_log`

## Recommended Primary Keys

Use stable opaque identifiers rather than relying on implicit row IDs.

Recommended key fields:

- `agent_id`
- `proposal_id`
- `run_id`
- `evaluation_id`
- `archive_entry_id`
- `decision_id`
- `artifact_manifest_id`
- `selection_id`

## Entity Relationships

### Parent To Proposal

One parent agent can have many mutation proposals.

Relationship:

- `agent_specs.agent_id -> mutation_proposals.parent_agent_id`

### Proposal To Candidate Run

One proposal can produce one or more concrete runs if retried or materialized in
different execution contexts.

Relationship:

- `mutation_proposals.proposal_id -> candidate_runs.proposal_id`

### Candidate Run To Evaluation

One candidate run should have zero or one final normalized evaluation result.

Relationship:

- `candidate_runs.run_id -> evaluation_results.run_id`

### Candidate Run To Decision

One candidate run should have zero or one archive decision.

Relationship:

- `candidate_runs.run_id -> archive_decisions.run_id`

### Decision To Archive Entry

An `admit` decision may create one archive entry.

Relationship:

- `archive_decisions.decision_id -> archive_entries.evaluation_id` indirectly
  through the evaluation record

### Agent To Archive Entry

One agent may have zero or one active archive entry in the baseline design.

Relationship:

- `agent_specs.agent_id -> archive_entries.agent_id`

## Transition Log

Because candidate runs move through a state machine, the database should
preserve transition history.

Suggested fields:

- `transition_id`
- `run_id`
- `from_status`
- `to_status`
- `reason`
- `created_at`

This provides a replayable record of:

- proposal creation
- validation success or failure
- materialization success or failure
- sandbox execution outcome
- evaluation completion
- archive admission or rejection

## Lineage Representation

Lineage should be preserved in two forms:

### Edge Form

Use `lineage_edges` for precise parent-child relationships.

This is canonical.

### Path Summary Form

Store a compact lineage path or ancestry summary in `archive_entries` for fast
inspection and analysis.

This is derived and may be recomputed.

## Archive Admission Law In Schema Terms

An agent is eligible for parent selection only if all of these are true:

- `agent_specs` record exists
- `candidate_runs` record reached a terminal state
- `evaluation_results` record exists
- `archive_decisions.decision == "admit"`
- `archive_entries` record exists

If any of those are missing, the agent is not part of the searchable archive.

## Seed Agent Handling

The upstream DGM repo has `initial/` and `initial_polyglot/` metadata.

The Go port should seed the archive through explicit records rather than by
special-casing a folder name forever.

Recommended seed behavior:

- create a seed `AgentSpec`
- create a seed `ArchiveEntry`
- create a seed `SelectionRecord` only when that seed is actually selected

If `initial` remains a human-readable fixture directory, it should still map to
normal archive records in SQLite.

## Artifact Manifest Format

The artifact manifest should point to a run-local artifact root.

Recommended directory shape:

```text
artifacts/
  <run_id>/
    prompt_input.json
    prompt_output.json
    candidate.diff
    workspace_manifest.json
    stdout.txt
    stderr.txt
    benchmark_report.json
    sandbox_metadata.json
    run_metadata.json
```

The manifest record should point to these files explicitly rather than forcing
callers to reconstruct paths heuristically.

## Suggested Indices

Recommended indices for the SQLite baseline:

- `archive_entries(agent_id)`
- `archive_entries(selection_weight)`
- `candidate_runs(parent_agent_id)`
- `candidate_runs(candidate_agent_id)`
- `candidate_runs(status)`
- `mutation_proposals(parent_agent_id, created_at)`
- `lineage_edges(parent_agent_id)`
- `lineage_edges(child_agent_id)`
- `selection_records(selected_agent_id, selected_at)`

## Query Patterns To Support

The schema should make these queries easy:

### Query A: Select parents from archive

Need:

- quality
- novelty
- selection weight
- lineage depth

### Query B: Reconstruct ancestry of an archive entry

Need:

- parent chain
- proposal lineage
- benchmark outcomes per generation

### Query C: Inspect all failed children of a parent

Need:

- rejected candidate runs by parent agent
- reasons for rejection
- artifact pointers

### Query D: Compare archive branches

Need:

- benchmark summaries
- novelty summaries
- lineage paths

## Mutation And Governance Surfaces

The archive schema is a Tier 2 governance surface and partially a Tier 3
surface because changes to archive semantics can alter the organism's search
law.

Therefore:

- schema changes must be explicit
- admission-law changes must be versioned
- historical records must remain interpretable

## Migration Policy

The baseline schema should prefer additive migrations.

Guidelines:

- add new tables or fields rather than rewriting history
- version policy decisions explicitly
- do not mutate old archive decisions to match new rules

If a scoring formula changes, create new records or policy-versioned
interpretations rather than rewriting prior results in place.

## Required Tests

The archive layer should not be trusted until it has tests for:

- seed archive initialization
- agent insertion
- lineage edge insertion
- candidate run lifecycle recording
- archive decision recording
- admitted agent selection eligibility
- rejected candidate preservation
- artifact manifest linkage

## Initial Implementation Guidance

Recommended package ownership:

- `internal/archive`: `ArchiveEntry`, `ArchiveDecision`, selection-facing reads
- `internal/lineage`: `LineageEdge`, ancestry reconstruction
- `internal/runlog`: `CandidateRun`, `TransitionLog`, `ArtifactManifest`
- `internal/agent`: `AgentSpec`
- `internal/mutate`: `MutationProposal`
- `internal/benchmark`: `EvaluationResult`

This keeps storage concerns aligned with runtime authorities.

## Baseline Fields Required Before Coding

Before Phase 1 implementation begins, these record definitions should be locked:

- `AgentSpec`
- `MutationProposal`
- `CandidateRun`
- `EvaluationResult`
- `ArchiveEntry`
- `ArchiveDecision`
- `ArtifactManifest`
- `LineageEdge`

These are the minimum schema objects needed to build a faithful and replayable
outer loop.
