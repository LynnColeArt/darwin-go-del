# AGENTS.md
Darwin-Godel — Alignment & Entry Contract

This repository assumes high-assurance review, including adversarial validation.
Code must remain defensible under scrutiny: explicit authority boundaries, fail-closed parsing, and visible failures.

This file defines alignment principles and hard invariants.
Implementation planning currently lives in the repo root. As the project grows,
detailed standards may move into `/docs/`.

This repository is a faithful Go port effort for Darwin Gödel Machine. The
highest-risk boundaries are provider interaction, candidate-agent mutation,
sandbox execution, benchmark evaluation, and archive admission.

## Core Beliefs

1. **Authority must be explicit.**
   Parsing, permissions, dispatch, and state mutation must be traceable and auditable.

2. **Fail closed, not open.**
   Invalid or ambiguous directives must not execute.

3. **Visible failure is safer than silent resilience.**
   Errors are telemetry. Do not silently repair or guess intent in authority paths.

4. **Clarity beats cleverness in execution paths.**
   Abstraction is allowed only when it lowers risk without obscuring boundaries.

5. **Security-critical code should stay minimal and boring.**

6. **Empirical improvement beats narrative improvement.**
   Candidate agents are accepted by benchmark evidence, not by persuasive
   summaries.

## Hard Invariants

- No placeholder behavior in production/runtime paths.
- No authority decisions hidden inside helper inference layers.
- No auto-repair of malformed directives in authority code.
- Schema -> permission -> dispatch must remain explicit and ordered.
- Changes to authority or execution boundaries require tests.
- No widening of sandbox, filesystem, provider, or network permissions without
  explicit review.
- No archive admission without preserved benchmark evidence and lineage
  metadata.

## Layering Rule

Parsing may be expressive.
Execution must be literal.

## On Ambiguity

If a requirement affects authority, parsing, permissions, or long-running state and is underspecified:

1. Pause.
2. Propose an interpretation.
3. Flag the ambiguity.
4. Proceed only after confirmation.

## Documentation

Detailed standards and procedures live in:

- `/PROJECT_PLAN.md`
- `/TASK_LIST.md`

Future detailed docs should cover:

- sandbox policy
- provider contract
- benchmark harness contract
- archive and lineage schema
- parity notes against the public DGM implementation

## Operational Notes

- Prefer Go-native tooling for new implementation work.
- Docker-based isolation should be treated as a core runtime dependency, not an
  optional convenience.
- If upstream Python assets are used for parity checks, keep them clearly
  separated from the Go control plane and do not let them become hidden runtime
  dependencies.
