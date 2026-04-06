# Python-To-Go Map

## Purpose

This document maps the reference Python DGM repository into the planned Go port.

Reference upstream repo:

- `https://github.com/jennyzzt/dgm`

Implementation upstream repo:

- `https://github.com/LynnColeArt/darwin-go-del.git`

The goal is not to transliterate each file line-for-line. The goal is to carry
forward each reference file's behavioral responsibility into a Go package whose
boundary matches the system law defined in [CORE_ARCHITECTURE.md](/home/lynn/projects/darwin-godel/CORE_ARCHITECTURE.md).

## Mapping Principles

### Preserve behavior, not syntax

If a Python file performs a system-critical role, the Go port must preserve
that role even if the code shape changes.

### Keep runtime law visible

Files responsible for proposal, execution, evaluation, archive updates, and
sandboxing should map to separate Go packages wherever practical.

### Separate runtime from support code

Not every upstream file belongs in the first runnable Go baseline. Some files
are analysis helpers, fixtures, or benchmark-specific wrappers.

## Top-Level Map

| Python source | Upstream role | Go destination | Port priority | Notes |
|---|---|---|---|---|
| `DGM_outer.py` | outer evolutionary loop, archive update, parent selection, run orchestration | `cmd/dgm`, `internal/selection`, `internal/archive`, `internal/runlog` | critical | this is the main behavioral spine of the system |
| `self_improve_step.py` | one self-improvement attempt from parent to evaluated child | `internal/mutate`, `internal/agent`, `internal/benchmark`, `internal/sandbox` | critical | this is the proposal-to-evaluation pipeline |
| `coding_agent.py` | coding agent runtime for SWE-bench style tasks | `internal/agent`, `internal/tools`, `internal/workspace` | critical | defines the agent execution contract |
| `coding_agent_polyglot.py` | coding agent runtime for Polyglot tasks | `internal/agent`, `internal/benchmark/polyglot` | high | probably a variant of the same agent contract |
| `llm.py` | model client creation and raw text responses | `internal/provider` | critical | becomes the provider adapter layer |
| `llm_withtools.py` | tool-calling orchestration and provider-specific message conversion | `internal/provider`, `internal/tools`, `internal/prompting` | critical | especially important if the local provider is only near-compatible |
| `test_swebench.py` | standalone benchmark execution CLI | `cmd/dgm`, `internal/benchmark/swebench` | medium | useful as a benchmark subcommand in Go |
| `prompts/` | mutation, diagnosis, tool-use, and task prompts | `prompts/`, `internal/prompting` | critical | prompt surfaces are part of the agent law |
| `tools/` | tool registry and tool implementations | `internal/tools` | critical | keep explicit and inspectable |
| `swe_bench/` | SWE-bench harness and report generation | `internal/benchmark/swebench` | critical | needed for paper-shape evaluation |
| `polyglot/` | Polyglot harness and dataset prep | `internal/benchmark/polyglot` | high | stage after first benchmark path if needed |
| `utils/evo_utils.py` | archive metadata helpers and evaluation aggregation | `internal/archive`, `internal/selection`, `internal/benchmark` | high | some functions become core packages, not a generic utils bucket |
| `utils/eval_utils.py` | report parsing and tie-break helpers | `internal/benchmark`, `internal/provider` | medium | tie-break logic may remain optional |
| `utils/docker_utils.py` | container build/run/copy/log helpers | `internal/sandbox` | critical | this is core to safe execution |
| `utils/git_utils.py` | diff/reset/patch operations | `internal/workspace` | high | important for candidate materialization |
| `utils/common_utils.py` | common file/json helpers | local helper packages only | low | avoid recreating a catch-all `utils` package if possible |
| `utils/swe_log_parsers.py` | benchmark log parsing | `internal/benchmark/swebench` | medium | map only what the benchmark path needs |
| `analysis/` | plotting and archive visualization | `docs/analysis` or later tools | low | not part of the initial runtime |
| `initial/`, `initial_polyglot/` | seed metadata and baseline performance | `fixtures/seed/` or archive seeding assets | high | these are fixtures, not runtime packages |
| `tests/` | tool and harness tests | package-local tests | high | required for parity and authority-boundary hardening |

## Runtime-Critical Files

These files define the system law most directly and should be treated as
first-class parity targets.

### `DGM_outer.py`

Observed responsibility:

- initializes the archive
- resumes prior runs
- selects self-improvement attempts
- runs multiple self-improvement jobs concurrently
- filters compiled/evaluable children
- updates the archive
- writes `dgm_metadata.jsonl`

Go mapping:

- CLI entrypoint: `cmd/dgm`
- run coordinator: `internal/selection`
- archive updates: `internal/archive`
- metadata/event log: `internal/runlog`

Notes:

- the Python file mixes orchestration, archive heuristics, and persistence
  concerns in one place
- the Go port should separate those concerns, but the loop behavior must remain
  recognizable

### `self_improve_step.py`

Observed responsibility:

- constructs a single self-improvement attempt
- diagnoses problems
- invokes the coding agent
- runs benchmark harnesses
- writes per-run metadata
- coordinates Docker interactions

Go mapping:

- mutation orchestration: `internal/mutate`
- candidate agent materialization: `internal/agent`
- sandbox execution: `internal/sandbox`
- empirical evaluation: `internal/benchmark`

Notes:

- this file is effectively the candidate-run state machine in script form
- in the Go port, this should become a clearer pipeline with explicit
  transitions and typed records

### `coding_agent.py`

Observed responsibility:

- constructs the coding-agent task prompt
- runs the agent against a repo checkout
- saves diffs to `model_patch.diff`
- chooses the code model depending on self-improvement mode

Go mapping:

- agent snapshot and runtime contract: `internal/agent`
- repo workspace management: `internal/workspace`
- provider-backed coding run: `internal/provider`

Notes:

- the Go port should preserve the concept of a coding agent that edits a repo
  checkout and emits a patch artifact
- this is not just "one prompt file"; it defines the agent execution contract

### `llm.py`

Observed responsibility:

- selects a provider client by model family
- performs base text-generation calls
- handles retries and response extraction

Go mapping:

- `internal/provider`

Notes:

- this should become the canonical provider abstraction in Go
- model-family branching may shrink because this port will center on the local
  provider first

### `llm_withtools.py`

Observed responsibility:

- handles tool-calling requests
- converts tool schemas across provider formats
- detects tool-use in provider responses
- bridges provider-specific message history formats

Go mapping:

- provider tool-calling compatibility: `internal/provider`
- tool registry and invocation bridge: `internal/tools`
- prompt/message conversion: `internal/prompting`

Notes:

- this file is especially important if the local provider is only partially
  OpenAI-compatible
- preserve explicit tool-call handling and schema adaptation

## Benchmark Files

### `swe_bench/harness.py`

Upstream role:

- executes SWE-bench evaluation runs

Go mapping:

- `internal/benchmark/swebench`

Notes:

- do not hide benchmark logic behind generic helpers
- benchmark adapters should remain explicit because benchmark evidence is an
  admission authority

### `swe_bench/report.py`

Upstream role:

- produces evaluation summaries and reports

Go mapping:

- `internal/benchmark/swebench`
- possibly `internal/runlog` for normalized summaries

### `polyglot/harness.py`

Upstream role:

- executes Polyglot benchmark runs

Go mapping:

- `internal/benchmark/polyglot`

Notes:

- stage after the first benchmark path unless parity work requires it sooner

### `test_swebench.py`

Upstream role:

- standalone runner for benchmark evaluation

Go mapping:

- `cmd/dgm bench swebench`

## Prompt Assets

### `prompts/self_improvement_prompt.py`

Upstream role:

- builds prompts used to request self-improvement

Go mapping:

- `prompts/`
- `internal/prompting`

Notes:

- prompt content is part of the agent law and should not be casually rewritten

### `prompts/diagnose_improvement_prompt.py`

Upstream role:

- builds prompts used to analyze improvement attempts

Go mapping:

- `prompts/`
- `internal/prompting`

### `prompts/testrepo_prompt.py`

Upstream role:

- describes how to test or reason about a target repo

Go mapping:

- `prompts/`
- `internal/prompting`

### `prompts/tooluse_prompt.py`

Upstream role:

- builds system/tool-use prompts for the coding agent

Go mapping:

- `prompts/`
- `internal/prompting`

## Tooling Files

### `tools/__init__.py`

Upstream role:

- discovers and loads all tool modules dynamically

Go mapping:

- `internal/tools`

Notes:

- Go should prefer explicit tool registration over dynamic import
- preserve the explicit schema + function pairing

### `tools/bash.py`

Upstream role:

- long-lived bash execution tool with persistent shell state

Go mapping:

- `internal/tools/bash`

Notes:

- preserve persistent shell semantics only if they are part of the required
  agent contract
- this is security-sensitive and should stay boring

### `tools/edit.py`

Upstream role:

- whole-file view/create/edit tool

Go mapping:

- `internal/tools/edit`

Notes:

- preserve the explicit command schema and validation behavior
- later enhancements can add richer editing, but the initial contract should be
  explicit

## Utility Files

The upstream repo uses a broad `utils/` bucket. The Go port should split these
behaviors into domain packages instead of creating an all-purpose helper dump.

### `utils/evo_utils.py`

Observed responsibility:

- load DGM metadata
- reconstruct patch ancestry
- aggregate evaluation performance
- decide whether a child counts as compiled/evaluable

Go mapping:

- archive log parsing: `internal/archive`
- patch ancestry resolution: `internal/lineage`
- benchmark aggregation: `internal/benchmark`
- compiled/evaluable predicate: `internal/selection`

### `utils/eval_utils.py`

Observed responsibility:

- parse test reports from agent transcripts
- derive report scores
- use an LLM tie-breaker for close candidates

Go mapping:

- transcript/report parsing: `internal/benchmark`
- optional tie-break path: `internal/provider`

Notes:

- tie-breaking is secondary to benchmark evidence and may be phased in later

### `utils/docker_utils.py`

Observed responsibility:

- build images
- run containers
- copy files in/out
- log container output
- clean up existing containers

Go mapping:

- `internal/sandbox`

Notes:

- this is a direct parity target because sandboxing is part of the paper's
  safety posture

### `utils/git_utils.py`

Observed responsibility:

- diff/reset/apply patch behavior around repo checkouts

Go mapping:

- `internal/workspace`

### `utils/common_utils.py`

Observed responsibility:

- generic file and JSON loading

Go mapping:

- local helper functions near their owning packages

Notes:

- avoid a `pkg/utils` dumping ground unless a helper is truly cross-cutting

### `utils/swe_log_parsers.py`

Observed responsibility:

- repo-specific SWE log parsing

Go mapping:

- `internal/benchmark/swebench`

## Non-Runtime Files

### `analysis/`

Role:

- plotting, progress visualization, archive visualization

Go mapping:

- not part of the initial runtime
- later candidate: `cmd/dgm analyze` or external scripts

### `initial/` and `initial_polyglot/`

Role:

- seed baseline metadata and performance records

Go mapping:

- `fixtures/seed/`
- archive seeding assets

Notes:

- these are important for parity and initialization, but they are not runtime
  packages

### `tests/`

Role:

- validates tools and runtime behavior

Go mapping:

- Go package-local `_test.go` files

Notes:

- authority boundaries and safety-critical tools should have direct tests before
  mutation logic is considered trustworthy

## Proposed Go Package Layout

This is the recommended target layout after mapping the upstream behavior:

```text
cmd/dgm/

internal/archive/
internal/agent/
internal/benchmark/
internal/benchmark/swebench/
internal/benchmark/polyglot/
internal/lineage/
internal/mutate/
internal/provider/
internal/prompting/
internal/runlog/
internal/sandbox/
internal/selection/
internal/tools/
internal/tools/bash/
internal/tools/edit/
internal/workspace/
```

## Priority Order For Porting

### First-wave parity targets

These should be mapped into Go before adding novel features:

1. `DGM_outer.py`
2. `self_improve_step.py`
3. `coding_agent.py`
4. `llm.py`
5. `llm_withtools.py`
6. `tools/`
7. `utils/docker_utils.py`
8. one benchmark path, ideally `swe_bench/`

### Second-wave parity targets

1. `coding_agent_polyglot.py`
2. `polyglot/`
3. `utils/eval_utils.py`
4. `analysis/`

## Known Implementation Consequences

### Consequence 1: `DGM_outer.py` should not stay monolithic

The Python outer loop is compact but mixes:

- archive policy
- parent selection
- run coordination
- metadata persistence

The Go port should split those responsibilities while preserving loop behavior.

### Consequence 2: benchmark logic is not a helper concern

Because benchmark evidence governs archive admission, the benchmark harness must
be treated as a first-class subsystem.

### Consequence 3: provider adaptation is a core parity surface

The local provider is not just an implementation detail. If the provider differs
from the upstream assumptions, the Go adapter must compensate explicitly and log
all normalization behavior.

### Consequence 4: avoid a generic `utils` package

The upstream repo uses `utils/` for convenience. The Go port should instead put
helpers inside the domain packages that own the behavior, so authority
boundaries remain visible.

## Follow-On Docs

This mapping should feed directly into:

- `PROVIDER_CONTRACT.md`
- `ARCHIVE_SCHEMA.md`
- `SANDBOX_POLICY.md`
- `PARITY_NOTES.md`

Those docs should refine the package behaviors without changing the mapping law.
