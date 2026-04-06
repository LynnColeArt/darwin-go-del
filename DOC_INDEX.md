# Doc Index

## Purpose

This file is the navigation map for the planning and design surface of
`darwin-godel`.

## Recommended Read Order

1. [PROJECT_PLAN.md](/home/lynn/projects/darwin-godel/PROJECT_PLAN.md)
2. [CORE_ARCHITECTURE.md](/home/lynn/projects/darwin-godel/CORE_ARCHITECTURE.md)
3. [FIDELITY_TARGET.md](/home/lynn/projects/darwin-godel/FIDELITY_TARGET.md)
4. [PYTHON_TO_GO_MAP.md](/home/lynn/projects/darwin-godel/PYTHON_TO_GO_MAP.md)
5. [PROVIDER_CONTRACT.md](/home/lynn/projects/darwin-godel/PROVIDER_CONTRACT.md)
6. [SANDBOX_POLICY.md](/home/lynn/projects/darwin-godel/SANDBOX_POLICY.md)
7. [ARCHIVE_SCHEMA.md](/home/lynn/projects/darwin-godel/ARCHIVE_SCHEMA.md)
8. [BENCHMARK_BASELINE.md](/home/lynn/projects/darwin-godel/BENCHMARK_BASELINE.md)
9. [ALLOWED_DEVIATIONS.md](/home/lynn/projects/darwin-godel/ALLOWED_DEVIATIONS.md)
10. [PARITY_NOTES.md](/home/lynn/projects/darwin-godel/PARITY_NOTES.md)
11. [TASK_LIST.md](/home/lynn/projects/darwin-godel/TASK_LIST.md)
12. [AGENTS.md](/home/lynn/projects/darwin-godel/AGENTS.md)

## Document Roles

### Planning

- [PROJECT_PLAN.md](/home/lynn/projects/darwin-godel/PROJECT_PLAN.md)
  Overall scope, phases, milestones, and acceptance criteria.
- [TASK_LIST.md](/home/lynn/projects/darwin-godel/TASK_LIST.md)
  Checkbox task decomposition for the work.

### System Law

- [CORE_ARCHITECTURE.md](/home/lynn/projects/darwin-godel/CORE_ARCHITECTURE.md)
  Runtime authorities, state machine, mutation tiers, and source-touch
  boundary.
- [FIDELITY_TARGET.md](/home/lynn/projects/darwin-godel/FIDELITY_TARGET.md)
  Definition of what counts as a faithful port.
- [ALLOWED_DEVIATIONS.md](/home/lynn/projects/darwin-godel/ALLOWED_DEVIATIONS.md)
  What may differ from the reference upstream without breaking fidelity.

### Reference Alignment

- [PYTHON_TO_GO_MAP.md](/home/lynn/projects/darwin-godel/PYTHON_TO_GO_MAP.md)
  Maps the reference Python implementation into Go package responsibilities.
- [PARITY_NOTES.md](/home/lynn/projects/darwin-godel/PARITY_NOTES.md)
  Living ledger of parity status and intentional gaps.

### High-Risk Boundaries

- [PROVIDER_CONTRACT.md](/home/lynn/projects/darwin-godel/PROVIDER_CONTRACT.md)
  Local inference provider contract and normalization rules.
- [SANDBOX_POLICY.md](/home/lynn/projects/darwin-godel/SANDBOX_POLICY.md)
  Isolation, permissions, resource limits, and artifact capture.
- [ARCHIVE_SCHEMA.md](/home/lynn/projects/darwin-godel/ARCHIVE_SCHEMA.md)
  Durable record model for agents, lineage, runs, and archive decisions.
- [BENCHMARK_BASELINE.md](/home/lynn/projects/darwin-godel/BENCHMARK_BASELINE.md)
  First benchmark-path decision and rollout order.

### Repository Contract

- [AGENTS.md](/home/lynn/projects/darwin-godel/AGENTS.md)
  Alignment and entry contract for repository changes.

## Reference Upstreams

- Reference upstream: `https://github.com/jennyzzt/dgm`
- Implementation upstream: `https://github.com/LynnColeArt/darwin-go-del.git`
