# Fidelity Target

## Purpose

This document defines what "faithful port" means for `darwin-godel`.

Reference inputs:

- Paper: `https://arxiv.org/abs/2505.22954`
- Reference upstream repo: `https://github.com/jennyzzt/dgm`
- Reference upstream commit pinned during design work:
  `a565fd2d1dca504ef5104a7cc0f3bdc4ab9b4fd2`

Implementation upstream:

- `https://github.com/LynnColeArt/darwin-go-del.git`

The goal is to preserve the behavioral law of Darwin Gödel Machine while
porting the implementation into a Go-native control plane.

## Core Definition

The Go port counts as faithful when it preserves all of the following:

1. an archive of agent variants
2. parent selection from that archive
3. model-driven self-improvement proposals against an agent
4. candidate materialization into an isolated runnable agent snapshot
5. empirical benchmark-based evaluation of the candidate
6. archive admission based on explicit policy and evaluation evidence
7. preserved lineage and replayable run artifacts

If any of those are missing, the system may be DGM-inspired, but it is not yet
a faithful DGM port.

## Must-Match Behaviors

### 1. Outer Evolutionary Loop

The system must:

- maintain an archive
- select parents from the archive
- generate candidate self-improvements
- evaluate candidates empirically
- update the archive explicitly

This is the primary behavior to preserve from `DGM_outer.py`.

### 2. Self-Improve Attempt Pipeline

The system must preserve the same conceptual step shape as
`self_improve_step.py`:

- observe parent state
- construct a self-improvement prompt or proposal context
- generate a candidate change
- materialize the candidate
- run evaluation
- capture metadata and artifacts

### 3. Coding-Agent Contract

The system must preserve the concept of a coding agent that:

- receives a problem description
- operates on a repo checkout or candidate workspace
- uses explicit tools
- emits a patch or changed workspace

This is the key behavior preserved from `coding_agent.py`.

### 4. Tool-Using Agent Interaction

The system must preserve explicit tool use, not free-form shell authority.

At minimum:

- tool schemas remain explicit
- tool calls are validated
- tool execution is logged
- malformed tool calls fail closed

### 5. Empirical Validation

The system must preserve benchmark-gated admission.

Candidate improvement is determined by evaluation evidence, not by:

- self-reported improvement summaries
- LLM preference alone
- compile success alone

### 6. Open-Ended Archive Search

The system must preserve branching search over an archive, not collapse into a
single sacred trunk of versions.

Multiple admitted candidates may coexist and become future parents.

### 7. Sandbox-First Safety

The system must preserve isolated execution of model-generated candidate code.

This is required by both the paper's safety posture and the public repo's use
of Docker-backed evaluation.

## Acceptable Port Differences

These differences are allowed while still remaining faithful:

- Go instead of Python
- different internal package boundaries
- SQLite-backed canonical metadata instead of JSON files as the primary store
- a local provider adapter in place of the original provider stack
- staged benchmark rollout, beginning with a narrower faithful path before full
  breadth
- explicit tool registration instead of Python dynamic imports

These are implementation differences, not behavioral differences.

## Non-Negotiable Boundaries

These changes would break fidelity if introduced into the baseline:

- removing the archive
- replacing benchmark-gated admission with narrative or self-scored admission
- running candidates unsandboxed by default
- letting the live control plane rewrite itself in place
- collapsing branching search into last-version-only iteration
- hiding provider normalization or tool-execution behavior inside ambiguous
  helpers

## Faithfulness Levels

### Faithful-v0

Definition:

- design-lock complete
- package boundaries defined
- no runnable outer loop yet

Purpose:

- planning milestone only

### Faithful-v1

Definition:

- one benchmark path operational
- real archive exists
- parent selection works
- model-driven candidate generation works
- candidates are sandboxed
- archive admission is benchmark-gated

Purpose:

- first meaningful faithful implementation

### Faithful-v2

Definition:

- prompt and tool parity tightened against reference upstream
- broader benchmark coverage
- stronger replay and parity analysis

Purpose:

- closer behavioral alignment and research usability

## Reference Upstream Priority

When paper wording and public code structure feel slightly different, priority
for implementation decisions should be:

1. preserve the paper's system law
2. preserve the reference upstream loop behavior
3. preserve concrete prompt/tool/eval surfaces where practical

That ordering exists to prevent accidental fidelity to implementation quirks
that are not part of the core system.

## First Faithfulness Acceptance Test

The system should not be called faithful-v1 until it can demonstrate:

1. a seed agent admitted into the archive
2. explicit parent selection from the archive
3. a provider-generated candidate proposal
4. candidate materialization in an isolated workspace
5. benchmark execution in a sandbox
6. an explicit archive decision backed by persisted evaluation evidence
7. replayable lineage and artifacts for the run

## Known Initial Gaps

At design-lock time, the expected initial gaps are:

- benchmark breadth
- prompt parity completeness
- deeper Polyglot parity
- side-by-side equivalence checks against the reference implementation

Those gaps are acceptable during early implementation as long as the system law
above remains intact.
