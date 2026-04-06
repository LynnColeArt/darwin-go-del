# darwin-go-del

`darwin-go-del` is a Go control-plane port of the public Darwin Gödel Machine
(DGM) system.

Reference sources:

- paper: `https://arxiv.org/abs/2505.22954`
- reference repo: `https://github.com/jennyzzt/dgm`
- implementation repo: `https://github.com/LynnColeArt/darwin-go-del.git`

The project preserves the core DGM loop:

1. keep an archive of agents
2. select a parent from the archive
3. propose a bounded self-improvement
4. materialize and mutate a child agent
5. evaluate the child empirically
6. admit or reject the child based on quality, novelty, and safety

## Current Status

The repo is runnable today.

- SQLite-backed archive, lineage, and artifact records
- materialized child snapshots under `artifacts/runs/<run_id>/`
- structured provider adapter for an OpenAI-compatible local endpoint
- tool-using coding-agent runtime with `editor` and sandboxed `bash`
- mutation flow that now emits a real diff artifact
- benchmark-gated archive admission and replayable run artifacts

The biggest remaining gaps against the public reference repo are benchmark
fidelity, end-to-end sandboxed self-improvement, and git-style ancestor/base
commit replay. See [PARITY_NOTES.md](PARITY_NOTES.md).

## Requirements

- Go `1.25.4`
- Docker
- an OpenAI-compatible local inference endpoint

Default config assumptions:

- provider base URL: `http://127.0.0.1:11434/v1`
- sandbox image: `golang:1.25.4`
- benchmark command: `go test ./...`

Important environment variables:

- `DGM_PROVIDER_BASE_URL`
- `DGM_PROVIDER_MODEL`
- `DGM_MUTATION_MODEL`
- `DGM_CODING_MODEL`
- `DGM_SANDBOX_IMAGE`
- `DGM_BENCHMARK_COMMANDS`

`DGM_BENCHMARK_COMMANDS` accepts multiple commands separated by `;;`.

## Quick Start

```bash
go test ./...
go run ./cmd/dgm seed
go run ./cmd/dgm archive
go run ./cmd/dgm propose-candidate --parent-agent-id initial
go run ./cmd/dgm evaluate-candidate --run-id run_mutation_...
go run ./cmd/dgm evolve-once
```

Useful commands:

- `dgm seed`
- `dgm archive`
- `dgm materialize --agent-id initial`
- `dgm propose-candidate --parent-agent-id initial`
- `dgm coding-agent --run-id <run_id> --problem-statement "..."`
- `dgm evaluate-candidate --run-id <run_id>`
- `dgm evolve-once`
- `dgm evolve --iterations N`

## Layout

```text
cmd/dgm/              CLI entrypoint
internal/archive/     SQLite archive store and schemas
internal/benchmark/   benchmark runner interface and command harness
internal/codingagent/ tool-using coding-agent runtime
internal/mutate/      mutation proposal, execution, validation, and diffing
internal/provider/    local inference adapter
internal/sandbox/     Docker runner
fixtures/seed/        seed agent, prompt bundle, tool bundle, workspace fixture
artifacts/            run bundles and replay artifacts
```

## Project Docs

- [DOC_INDEX.md](DOC_INDEX.md)
- [PROJECT_PLAN.md](PROJECT_PLAN.md)
- [TASK_LIST.md](TASK_LIST.md)
- [CORE_ARCHITECTURE.md](CORE_ARCHITECTURE.md)
- [PARITY_NOTES.md](PARITY_NOTES.md)
