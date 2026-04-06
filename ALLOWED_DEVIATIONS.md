# Allowed Deviations

## Purpose

This document defines which differences from the reference upstream are allowed
in the Go port and which are not.

Without an explicit deviations policy, a port can drift accidentally while
still sounding "roughly faithful." This file exists to prevent that.

Reference upstream:

- `https://github.com/jennyzzt/dgm`

Implementation upstream:

- `https://github.com/LynnColeArt/darwin-go-del.git`

## Principle

Deviations are allowed when they improve implementation clarity or portability
without changing the system law.

Deviations are not allowed when they remove or weaken:

- benchmark-gated self-improvement
- archive-based branching search
- sandbox-first execution
- explicit authority boundaries

## Allowed Deviations

### 1. Language And Package Layout

Allowed:

- Go instead of Python
- different package boundaries
- explicit interfaces and typed records

Not allowed:

- collapsing distinct authorities into one opaque runtime blob

### 2. Storage Model

Allowed:

- SQLite as the canonical metadata store
- filesystem artifact bundles with explicit manifests

Not allowed:

- dropping replayable evidence
- making archive membership implicit

### 3. Provider Integration

Allowed:

- local provider adapter instead of the original provider setup
- normalized request and response handling
- explicit compatibility wrappers

Not allowed:

- hidden prompt rewriting that changes system law
- hidden provider fallback that changes model behavior without logs

### 4. Tool Registration

Allowed:

- explicit Go tool registration instead of Python dynamic imports

Not allowed:

- broad unbounded tool authority
- implicit execution of malformed tool calls

### 5. Benchmark Rollout

Allowed:

- staged benchmark rollout
- SWE-bench small subset first
- Polyglot deferred until after the first benchmark path is stable

Not allowed:

- replacing empirical benchmark evaluation with compile-only or heuristic-only
  admission

### 6. Candidate Materialization Strategy

Allowed:

- generational replacement through isolated workspaces
- explicit candidate snapshots

Not allowed:

- live in-place mutation of the running control plane as the default path

### 7. Logging And Artifact Format

Allowed:

- JSONL, SQLite, or other explicit typed logging formats
- stronger artifact manifests than the reference upstream

Not allowed:

- weaker observability than the reference design requires

## Disallowed Deviations

The following would count as fidelity-breaking changes:

- removing the archive
- last-version-only search with no branching archive
- admitting candidates without benchmark evidence
- default unsandboxed execution
- letting candidates mutate sandbox or governance policy in faithful-v1
- replacing explicit tool use with ambient unrestricted shell control
- discarding rejected-run evidence

## Gray Areas Requiring Explicit Review

These changes are not automatically allowed or forbidden. They require explicit
review and documentation:

- changing archive admission scoring materially
- changing parent-selection policy materially
- enabling network access in candidate sandboxes
- introducing review-agent or critic-agent subloops
- using AST-derived metrics as more than advisory signals

## Review Rule

If a proposed change affects:

- archive law
- benchmark authority
- sandbox permissions
- mutation tiers
- provider semantics

then the change must be documented before it is treated as an allowed deviation.

## Versioning Rule

If a deviation changes behavior meaningfully, it should be:

- documented here
- reflected in parity notes
- reflected in config or policy version identifiers where relevant

## Current Approved Deviations

At design-lock time, these deviations are explicitly approved:

1. Go implementation language
2. Go-native package split
3. SQLite-backed canonical metadata
4. local provider adapter
5. staged benchmark rollout beginning with SWE-bench small subset
6. explicit tool registration instead of Python dynamic import
7. generational self-improvement through candidate workspaces instead of live
   process surgery

Anything beyond that should be added here before being treated as normal.
