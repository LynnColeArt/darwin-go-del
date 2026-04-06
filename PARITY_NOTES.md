# Parity Notes

## Purpose

This is the living parity ledger for the Go port.

It tracks:

- which reference behaviors are already preserved
- which parts are approximated rather than matched
- which gaps still block a closer public-repo port
- which gaps are acceptable only as temporary scaffolding

Reference upstream:

- `https://github.com/jennyzzt/dgm`
- reference commit reviewed on 2026-04-05:
  `a565fd2d1dca504ef5104a7cc0f3bdc4ab9b4fd2`

Implementation upstream:

- `https://github.com/LynnColeArt/darwin-go-del.git`

## Current Status

Current implementation status is no longer design-only.

As of 2026-04-05:

- the Go port has a runnable archive loop
- parent selection, mutation proposal, candidate materialization, benchmark
  evaluation, and archive admission all exist
- the system law from the paper is partially preserved
- the public-repo execution shape is still materially simpler than upstream

Bottom line:

- system-law parity: partial and meaningful
- reference-repo parity: not yet close enough to call this a faithful public-repo port

## Executive Summary

The current Go implementation preserves the outer law of DGM better than a toy
prototype:

- archive-backed branching exists
- parent selection exists
- model-driven mutation exists
- benchmark-gated admission exists
- lineage and artifact capture exist

However, the reference implementation does something more specific than our
current loop:

- it chooses concrete benchmark entries to improve
- it diagnoses failure logs from prior benchmark runs
- it asks a coding agent to edit the DGM codebase itself using tools
- it evaluates the resulting self-modified agent on SWE-bench or Polyglot
- it archives successful descendants by run id

Our current loop now uses the tool-using coding-agent runtime during
self-improvement. The main mutation flow asks for a structured mutation
proposal, materializes a child snapshot, optionally applies a bounded bootstrap
patch, runs the coding agent across mounted mutable surfaces, emits a real diff
artifact, and then evaluates a simple command benchmark in the resulting
workspace.

That means:

- we are aligned on the control-law skeleton
- we are closer to the reference self-improvement mechanism
- we are not yet aligned on benchmark fidelity

## Reference Surfaces Reviewed

Primary files reviewed for this parity pass:

- `DGM_outer.py`
- `self_improve_step.py`
- `coding_agent.py`
- `coding_agent_polyglot.py`
- `llm_withtools.py`
- `prompts/self_improvement_prompt.py`
- `prompts/tooluse_prompt.py`
- `tools/bash.py`
- `tools/edit.py`
- `swe_bench/harness.py`
- `polyglot/harness.py`
- `utils/evo_utils.py`

## Axis 1: Outer Loop Parity

Reference behavior in `DGM_outer.py`:

- initialize archive from `initial` or continue a previous run
- choose parent commits from the archive using stochastic policies
- choose concrete self-improvement entries from benchmark outcomes
- run multiple self-improvement attempts in parallel
- filter children that failed to compile or fully evaluate
- update the archive
- append generation state into `dgm_metadata.jsonl`

Current Go status:

- archive exists and is durable in SQLite
- parent selection exists
- one-iteration and multi-iteration commands exist
- archive admission is explicit and benchmark-gated
- lineage is preserved

Exact matches:

- archive is a first-class system concept
- parent selection happens before mutation
- multiple admitted descendants may coexist
- archive update is explicit rather than implicit

Approximate matches:

- reference parent selection is stochastic and policy-switchable
- current Go selection is deterministic and score-based
- reference archive update can keep all compiled children or keep only better ones
- current Go archive update is an explicit admission decision using quality,
  novelty, safety, and frozen-surface checks

Current gaps:

- no `continue_from` equivalent yet
- no generation-level `dgm_metadata.jsonl` replay file
- no self-improvement worker pool or future timeout handling
- no benchmark-entry chooser derived from unresolved or empty-patch cases
- no compiled-child filter stage distinct from archive admission

Verdict:

- outer-loop law: preserved
- outer-loop behavior: still simplified versus reference

## Axis 2: Self-Improve Step Parity

Reference behavior in `self_improve_step.py`:

- load a concrete benchmark entry to improve
- diagnose prior run logs into a problem statement
- build a fresh Docker container for self-modification
- apply all ancestor patches in order
- commit the current repo state to get a clean base commit
- install requirements
- run `coding_agent.py` against the DGM repo itself
- copy back logs and `model_patch.diff`
- run SWE-bench or Polyglot evaluation on the modified agent
- optionally diagnose why the self-improvement helped

Current Go status:

- mutation prompt receives parent metadata and benchmark summary
- provider returns structured improvement metadata and optional patch set
- candidate is materialized into a snapshot workspace
- patch set is validated and may bootstrap the child
- a coding agent now executes the mutation over bounded self-improvement
  surfaces
- a diff artifact is emitted for the resulting child state
- candidate is evaluated
- proposal, evaluation, and admission artifacts are persisted

Exact matches:

- there is a distinct self-improvement attempt boundary
- parent state is observed before mutation
- candidate artifacts are preserved
- evaluation happens after mutation, not before

Approximate matches:

- reference uses diagnosis over concrete failed benchmark logs
- current Go uses direct mutation prompting over archive summary
- reference emits a full patch generated by a coding agent against a git base
  commit
- current Go emits a mutable-surface diff artifact over a materialized snapshot

Current gaps:

- no `diagnose_problem` stage
- no `diagnose_improvement` stage
- no ancestor patch-chain replay into a mutable self-modification workspace
- no self-modification of the Go control plane repository by a coding agent
- no git base-commit handling for candidate diffs
- no dependency reinstall or build step inside the candidate self-improve run

Verdict:

- this is the largest remaining parity gap
- current mutation is DGM-shaped, but not yet the same mechanism as the public repo

## Axis 3: Coding-Agent Parity

Reference behavior in `coding_agent.py` and `coding_agent_polyglot.py`:

- the self-improvement payload is executed by a coding agent, not a raw patch proposal
- the agent receives a problem statement, repo path, base commit, and test description
- the agent uses explicit tools through `llm_withtools.py`
- the final artifact is a git diff against the base commit

Current Go status:

- coding-task prompt rendering exists
- a coding-agent runtime exists and can execute a structured tool loop
- editor and bash tools exist behind a registry
- session artifacts can be persisted per run
- the mutation path now persists a diff artifact from the agent-run child state

Exact matches:

- a coding-task prompt contract exists
- a tool-using coding-agent runtime now exists

Approximate matches:

- current agent loop uses structured JSON tool actions rather than provider-native
  tool calls
- current runtime operates over a materialized workspace, not yet a git-based
  self-improve workspace with base-commit diffing

Current gaps:

- no chat-history artifact equivalent to `self_evo.md`
- no diff-versus-base-commit output
- no regression-test discovery or execution loop
- no separate SWE and Polyglot coding-agent variants

Verdict:

- coding-agent parity is partially implemented and now integrated into
  self-improvement, but still lacks repo-level diff and transcript fidelity

## Axis 4: Tool Surface Parity

Reference behavior in `llm_withtools.py`, `tools/bash.py`, `tools/edit.py`, and
`prompts/tooluse_prompt.py`:

- explicit tool registry
- model-specific tool schema conversion
- iterative tool-call loop
- bash and whole-file editor tools
- logged tool usage and tool results

Current Go status:

- provider adapter supports plain text and structured JSON generation
- a manual structured tool loop exists for the coding agent
- a tool registry exists
- bash and editor tools are exposed to the model
- tool session output is persisted

Exact matches:

- provider boundary is explicit
- malformed structured output fails closed
- iterative tool use now exists
- bash and whole-file editor tool surfaces now exist

Approximate matches:

- structured JSON mutation proposals act as a bounded alternative to tool use,
  but they are not equivalent to tool-driven coding sessions
- the current coding-agent loop uses structured JSON actions instead of
  provider-native tool calling
- the bash tool is sandboxed but stateless between calls, unlike the reference
  long-lived bash session

Current gaps:

- no tool schema conversion for provider-specific APIs
- no provider-native tool-call protocol yet
- no chat-history markdown log equivalent to the reference runtime
- no full tool-execution transcript shaped like the upstream agent logs

Verdict:

- tool parity is partially implemented but still lacks provider-native and
  transcript-level fidelity

## Axis 5: Provider Parity

Reference behavior in `llm.py` and `llm_withtools.py`:

- multiple provider families
- Claude tool calling
- OpenAI Responses API tool calling
- manual tool-use fallback prompt
- retry behavior tuned to provider rate limits and timeouts

Current Go status:

- OpenAI-compatible chat-completions adapter
- structured JSON parsing and validation
- retry support

Exact matches:

- explicit provider adapter
- structured-output validation
- hashed request and response artifacts

Approximate matches:

- current adapter normalizes only one provider family shape
- current structured output replaces real tool calls in mutation mode

Current gaps:

- no Claude parity
- no OpenAI Responses parity
- no tool-calling parity
- no manual tool-use prompt fallback

Verdict:

- provider parity is partial but acceptable for scaffolding
- provider parity is not yet close enough for a faithful reference port

## Axis 6: Benchmark Parity

Reference behavior in `swe_bench/` and `polyglot/`:

- real SWE-bench and Polyglot task evaluation
- per-instance dataset entries
- benchmark-specific container setup
- repeated evaluations
- shallow-to-deeper evaluation escalation
- evaluation reports tied to benchmark outcomes

Current Go status:

- one command benchmark path exists
- evaluation is sandboxed and artifacted
- benchmark score feeds archive admission

Exact matches:

- empirical evaluation gates archive admission
- benchmark artifacts are persisted

Approximate matches:

- current benchmark is a command suite over the materialized workspace, not a
  dataset-driven benchmark harness

Current gaps:

- no SWE-bench harness
- no Polyglot harness
- no per-instance benchmark selection
- no shallow-to-medium evaluation expansion
- no repeated evaluation support

Verdict:

- benchmark law is preserved
- benchmark reference parity is not implemented yet

## Axis 7: Sandbox Parity

Reference behavior:

- self-improvement happens inside Docker
- benchmark evaluation happens inside benchmark-specific Docker environments
- model-generated code is never trusted on the host by default

Current Go status:

- benchmark execution is sandboxed through Docker
- mutation application and candidate materialization still happen on the host

Exact matches:

- benchmark execution is isolated
- artifact capture exists for sandbox runs

Approximate matches:

- only the evaluation phase is sandboxed today

Current gaps:

- self-improvement is not yet sandboxed end-to-end
- no containerized self-modification workspace
- no benchmark-specific environment images

Verdict:

- safety posture is partially preserved
- full sandbox parity still requires moving mutation execution into isolation

## Axis 8: Archive, Lineage, and Metadata Parity

Reference behavior:

- archive is an in-memory list of run ids backed by `metadata.json` and
  `dgm_metadata.jsonl`
- parentage is tracked by `parent_commit`
- patch ancestry is replayed through ancestor patch files

Current Go status:

- archive entries, decisions, proposals, runs, evaluations, artifacts, and
  lineage edges are stored in SQLite
- lineage paths are stored explicitly
- selection records are stored explicitly

Exact matches:

- archive and lineage are durable
- child-parent relationships are explicit

Approved differences:

- SQLite metadata is a better control-plane store than loose JSON files
- richer archive records are acceptable under `ALLOWED_DEVIATIONS.md`

Current gaps:

- no `dgm_metadata.jsonl` style generation snapshot
- no direct replay of ancestor patch stacks into candidate workspaces

Verdict:

- archive semantics are preserved
- metadata format is intentionally improved rather than matched

## What Already Matches Well

The following are now genuinely present in the Go port:

- archive-backed search over descendants
- explicit parent selection
- model-mediated self-improvement proposals
- candidate materialization into a separate workspace
- tool-using mutation execution over bounded self surfaces
- diff artifacts for mutated children
- benchmark-gated archive admission
- replayable artifacts for mutation and evaluation
- multi-iteration outer loop execution

## Gaps That Still Block A Closer Public-Repo Port

These are the main blockers:

1. No task-entry diagnosis loop from benchmark failures.
2. No real SWE-bench or Polyglot evaluation path.
3. No end-to-end self-improvement inside a sandboxed container.
4. No ancestor patch replay into the live self-modification workspace.
5. No base-commit diff artifact from the coding-agent runtime.
6. No benchmark-entry chooser grounded in concrete unresolved failures.

## Faithful-v1 Decision

Decision for this repo today:

- not yet faithful-v1 relative to the public reference repo

Reason:

- the current system law is strong enough to be DGM-shaped
- and the self-improvement mechanism still runs against a materialized snapshot
  rather than the actual Darwin Go-Del repo with base-commit replay
- and the benchmark path is still a local command benchmark rather than a
  reference benchmark harness

## Required Before Calling The Port Faithful-v1

The minimum additional work should be:

1. Move from mutable-surface diff artifacts to base-commit diffs against a
   replayable self-improvement workspace.
2. Add at least one reference-style benchmark path, preferably SWE-bench first.
3. Move self-improvement execution into a sandboxed candidate environment, not
   just the post-mutation evaluation.
4. Add benchmark-entry selection and failure-diagnosis context so mutations are
   grounded in concrete evaluation failures.
5. Replay ancestor modifications in candidate self-improvement runs so descent
   actually composes like the reference system.

## Approved Early Gaps

These gaps remain acceptable for the current scaffold phase only:

- single-provider adapter
- simplified deterministic parent selection
- SQLite metadata instead of JSONL as the canonical store
- command benchmark instead of SWE-bench or Polyglot

These are acceptable only as temporary scaffolding, not as the final claim of a
faithful public-repo port.

## Next Implementation Slice

The most leverage-heavy next slice is:

- move the self-improvement run into a sandboxed, replayable mutation workspace
  with ancestor replay and base-commit diffing

Why:

- it closes the remaining tooling gap against `self_improve_step.py`
- it keeps the mutation law honest before the benchmark surface expands
- it sets up cleaner SWE-bench integration afterward
