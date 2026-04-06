# Sandbox Policy

## Purpose

This document defines the execution-isolation policy for `darwin-godel`.

The sandbox is not an optional implementation detail. It is a core safety
boundary of the system because Darwin Gödel Machine evaluates model-generated
code that may:

- be malformed
- damage local state
- widen its own permissions if given the chance
- behave destructively without being intentionally malicious

The policy below defines the minimum isolation guarantees required before
candidate agents are allowed to execute.

## Primary Rule

Untrusted candidate agents must run in isolated environments with explicit,
bounded permissions and full artifact capture.

No candidate run should be able to:

- mutate the host repository directly
- access undeclared host files
- silently use ambient network access
- hide what it executed or produced

## Threat Model

The baseline threat model assumes candidate agents may:

- execute arbitrary shell commands available inside the sandbox
- rewrite files in their candidate workspace
- consume excessive CPU, memory, disk, or time
- attempt to exfiltrate data if network access exists
- attempt to modify evaluator or benchmark inputs
- leave behind state that contaminates future runs

The sandbox policy is designed to contain those behaviors and make them
observable.

## Scope

This policy applies to:

- coding-agent execution
- benchmark execution
- candidate build and test steps
- any provider-directed tool use that touches a candidate workspace

This policy does not apply to:

- static document generation
- archive browsing
- offline analysis scripts that do not execute candidate code

## Isolation Goals

The sandbox must provide:

1. filesystem isolation
2. process isolation
3. permission isolation
4. deterministic-enough evaluation environments
5. replayable artifact capture

## Execution Modes

The runtime should distinguish between sandbox modes explicitly.

### Mode A: Build-And-Test

Use for:

- candidate compilation
- unit or integration tests
- lightweight benchmark steps

Expected permissions:

- candidate workspace read/write
- benchmark fixture access
- temporary working storage

### Mode B: Full Benchmark Evaluation

Use for:

- benchmark harness execution
- repeated evals
- benchmark-specific scripts

Expected permissions:

- everything in Mode A
- benchmark dataset inputs declared by the benchmark adapter

### Mode C: Analysis-Only

Use for:

- log parsing
- artifact aggregation
- report generation

Expected permissions:

- no candidate execution
- read-only access to run artifacts where possible

## Container Strategy

The initial implementation should use one Docker container per candidate run.

The runtime should:

1. create a fresh workspace for the candidate
2. mount or copy only the declared inputs
3. run the candidate and benchmark inside the container
4. collect artifacts
5. destroy the container

No candidate container should be reused as the base for another candidate run.

## Filesystem Policy

### Host Filesystem

The host filesystem is trusted.
The candidate container is untrusted.

Default rule:

- host files are not directly writable from the candidate container

### Candidate Workspace

Each candidate run must have its own isolated workspace.

Allowed contents:

- parent agent snapshot
- candidate-modified files
- benchmark task inputs
- temporary build outputs
- captured logs and reports

### Mount Policy

Default rule:

- mount the minimum necessary input directories
- prefer copying over broad bind mounts when feasible

Recommended mount classes:

- candidate workspace: writable
- benchmark fixtures: read-only
- persistent output artifact directory: controlled write target

Forbidden by default:

- home directory mounts
- whole-project root mounts
- docker socket mounts
- SSH key mounts
- credential file mounts

## Network Policy

Default rule:

- no outbound network access during candidate execution or benchmark evaluation

Reason:

- candidate agents should not fetch arbitrary dependencies or external data
- benchmark results should not depend on live internet state
- outbound network increases data exfiltration risk

Allowed exceptions:

- explicitly approved benchmark preparation steps outside candidate execution
- explicitly approved package or fixture preparation performed by trusted setup
  code, not by the candidate itself

If network access is ever enabled for a sandbox mode, it must be:

- mode-specific
- documented
- operator-visible
- denied by default

## Identity and Privilege Policy

Candidate containers should run with the least practical privilege.

Required rules:

- do not run privileged containers
- do not mount the Docker socket
- avoid root execution when the benchmark path permits a non-root user
- do not grant host namespace access

Forbidden by default:

- `--privileged`
- host PID namespace
- host network mode
- unrestricted capability adds

## Resource Limits

Each candidate run should enforce bounded resource usage.

Minimum limits to configure:

- wall-clock timeout
- CPU quota or CPU count
- memory limit
- disk/output size limit where practical
- process count limit where practical

Timeouts must terminate the run and mark the outcome explicitly as timed out.

## Environment Variable Policy

Default rule:

- candidate containers receive only explicitly approved environment variables

Allowed classes:

- benchmark configuration variables
- runtime metadata variables that do not reveal secrets

Forbidden by default:

- host API keys
- personal tokens
- cloud credentials
- SSH_AUTH_SOCK
- provider credentials unless a specific trusted flow requires them

The coding agent should not receive provider credentials for runtime
sub-requests unless the architecture explicitly requires in-sandbox inference,
which is not the baseline design.

## Tool Policy Inside The Sandbox

Tools exposed to the coding agent must be explicit and bounded.

Baseline tool classes:

- shell execution
- whole-file editing
- workspace inspection

Rules:

- tool schemas must remain explicit
- unknown tools fail closed
- malformed tool calls fail closed
- all tool inputs and outputs are logged

The sandbox does not grant extra tool authority beyond what the control plane
has registered.

## Benchmark Integrity Policy

The candidate must not be able to redefine the benchmark's scoring logic during
evaluation unless the benchmark adapter explicitly allows that as part of the
candidate workspace.

Preferred default:

- benchmark harness code is trusted and outside the mutable candidate surface
- benchmark tasks and scoring scripts are read-only inputs

If a benchmark path requires mutable benchmark-local code, that boundary must
be documented explicitly and treated as a high-risk surface.

## Artifact Capture

Every candidate run must emit a replayable artifact bundle.

At minimum, capture:

- candidate workspace manifest
- proposal metadata
- normalized prompt and response hashes
- container image or spec reference
- stdout
- stderr
- exit status
- benchmark reports
- diff or patch bundle
- timeout or crash indicators

Artifact capture must happen for both admitted and rejected candidates.

## Logging Requirements

The sandbox layer must log:

- run ID
- candidate agent ID
- container/image ID or spec reference
- mount layout summary
- network mode
- resource limits
- command entrypoints
- exit status
- cleanup outcome

Failures during setup, execution, copy, or cleanup must be explicit.

## Cleanup Policy

After each run, the runtime must:

- stop the container
- remove the container
- remove temporary mutable workspace copies unless they are preserved as
  artifacts
- preserve declared artifacts only

Partial cleanup failure is a visible error and must be logged.

The system must not quietly ignore failed cleanup if residual state could
contaminate future runs.

## Determinism And Reproducibility

The sandbox cannot guarantee perfect determinism for all language ecosystems,
but it must preserve a stable enough environment for comparison.

Required recorded fields:

- container image reference
- benchmark suite reference
- resource limits
- network mode
- mounted input manifests
- run timestamp

Where possible, benchmark dependencies should be prebuilt into images or staged
by trusted setup steps, not fetched live during candidate execution.

## Failure Classes

The sandbox layer should surface at least these failure classes:

### SetupFailure

Examples:

- image missing
- mount preparation failure
- workspace copy failure

### ExecutionFailure

Examples:

- process exit with non-zero status
- shell command failure
- benchmark command failure

### TimeoutFailure

Examples:

- wall-clock limit exceeded

### ResourceFailure

Examples:

- OOM kill
- disk quota exceeded

### CleanupFailure

Examples:

- container removal failed
- artifact copy failed

These classes should be preserved in run records and not collapsed into one
generic error string.

## Mutation-Tier Interaction

Sandbox policy is a Tier 3 governance surface from
[CORE_ARCHITECTURE.md](/home/lynn/projects/darwin-godel/CORE_ARCHITECTURE.md).

Therefore:

- candidates must not be allowed to self-modify sandbox permissions in
  faithful-v1
- any sandbox-policy changes require explicit operator review
- benchmark success must not override sandbox-policy violations

## Required Tests

The sandbox implementation should not be trusted until it has tests for:

- workspace isolation
- read-only benchmark fixture protection
- no accidental host write-through
- timeout enforcement
- cleanup execution
- artifact capture on both success and failure
- denied network behavior, if network is disabled

## Initial Implementation Guidance

Recommended package:

- `internal/sandbox`

Recommended first implementation pieces:

1. sandbox config struct
2. container spec builder
3. workspace staging logic
4. run executor
5. artifact collector
6. cleanup manager
7. typed sandbox error values

## Baseline Policy For Faithful-v1

Until explicitly widened, the baseline faithful-v1 sandbox policy is:

- one fresh container per candidate run
- candidate workspace isolated from host repo
- benchmark fixtures mounted read-only
- no outbound network during candidate execution
- no host secrets in environment
- no privileged container features
- full artifact capture for every run

That is the minimum acceptable floor for executing model-generated candidate
agents in this project.
