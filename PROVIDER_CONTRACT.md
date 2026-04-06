# Provider Contract

## Purpose

This document defines the contract between the `darwin-godel` Go control plane
and the local inference provider used for:

- self-improvement proposal generation
- coding-agent execution
- diagnosis and analysis prompts
- optional tie-break or review passes

The provider layer is not just a transport adapter. It is a parity-critical
boundary because upstream DGM relies on foundation-model behavior for both
mutation and coding-agent action.

This document exists to make that boundary explicit, testable, and replaceable.

## Design Goal

The Go port should depend on a stable internal provider interface, not on raw
vendor APIs.

Provider-specific quirks must be normalized at the adapter boundary so that the
rest of the system can reason in terms of:

- text generation
- structured generation
- tool-calling
- retries
- timeouts
- transcript capture

## Working Assumption

The initial local provider is assumed to be OpenAI-compatible or close enough
to adapt behind a compatibility layer.

If the local provider differs materially from the OpenAI Chat Completions or
Responses APIs, the adapter must:

- normalize those differences explicitly
- log the normalization behavior
- avoid leaking provider-specific semantics into the rest of the runtime

## Primary Responsibilities

The provider layer must support four responsibilities.

### 1. Text Generation

Support plain prompt-to-text responses for:

- diagnosis prompts
- mutation prompts
- analysis prompts

### 2. Structured Generation

Support generation of machine-parsable outputs when the runtime requires:

- mutation proposals
- diagnosis summaries
- benchmark-analysis summaries

### 3. Tool-Calling

Support the coding agent's ability to invoke explicit tools such as:

- bash execution
- file editing
- future workspace or benchmark tools

### 4. Transcript Preservation

Support replayable capture of:

- request payload
- model identifier
- normalized tool schema
- response payload
- retries and failures

## Non-Responsibilities

The provider layer must not:

- make archive admission decisions
- silently repair malformed runtime state
- widen tool permissions
- mutate agent source directly
- hide provider failures behind fake success objects

## Required Capabilities

### Capability A: Model Selection

The adapter must support explicit model selection.

Minimum fields:

- `model_name`
- `base_url`
- `api_key` or equivalent token source
- optional provider-specific headers

### Capability B: Timeout Control

Each request must support caller-controlled timeout configuration.

Timeout behavior must be visible in logs and surfaced as a typed failure.

### Capability C: Retry Behavior

The adapter may retry on transient failures such as:

- rate limits
- transport timeouts
- temporary upstream unavailability

Retries must be:

- bounded
- logged
- explicit in run artifacts

Retries must not be used to conceal deterministic schema failures.

### Capability D: Structured Output Validation

When a call expects structured output, the adapter must validate:

- required fields exist
- JSON parses successfully
- top-level shape matches the expected contract

Malformed output must surface as an error or a retryable parse failure,
depending on policy.

### Capability E: Tool Schema Support

The adapter must support explicit tool schema registration for tool-using
agent calls.

If the local provider does not natively support structured tools, the adapter
may emulate tool-calling through prompt conventions, but only if:

- the emulation is explicit
- tool calls are still validated before execution
- malformed tool requests fail closed

## Request Classes

The runtime should expose a small set of provider request classes.

### GenerateText

Use for:

- diagnosis prompts
- narrative reasoning prompts
- analysis summaries

Suggested fields:

- `system_prompt`
- `messages`
- `model`
- `temperature`
- `max_output_tokens`
- `timeout`

### GenerateStructured

Use for:

- mutation proposals
- diagnosis JSON
- benchmark-analysis JSON

Suggested fields:

- all `GenerateText` fields
- `schema_name`
- `expected_fields`
- `strict_json`

### GenerateWithTools

Use for:

- coding-agent loops
- tool-using repository interactions

Suggested fields:

- all `GenerateText` fields
- `tools`
- `tool_choice_policy`
- `parallel_tool_calls`

## Response Classes

The provider adapter should normalize responses into explicit internal shapes.

### TextResponse

Suggested fields:

- `content`
- `model`
- `finish_reason`
- `raw_response_hash`
- `usage`

### StructuredResponse

Suggested fields:

- `raw_text`
- `parsed_json`
- `model`
- `finish_reason`
- `raw_response_hash`
- `usage`

### ToolResponse

Suggested fields:

- `assistant_text`
- `tool_calls`
- `model`
- `finish_reason`
- `raw_response_hash`
- `usage`

## Tool-Calling Contract

Tool-calling must remain explicit and auditable.

The adapter must normalize tool definitions into an internal shape such as:

- `name`
- `description`
- `input_schema`

The adapter must normalize tool calls into an internal shape such as:

- `call_id`
- `tool_name`
- `arguments`

Rules:

- unknown tool names must fail closed
- invalid tool arguments must fail closed
- the adapter must not auto-execute malformed tool calls
- all tool call requests and tool call results must be captured in logs

## Provider Normalization Rules

Different providers may vary in:

- tool schema format
- output token field names
- finish reasons
- conversation message shape
- response IDs
- tool call envelopes

The adapter must normalize those differences into stable internal semantics.

Examples of normalization:

- map provider-specific tool schema fields to one internal schema format
- map finish reasons to a bounded internal enum
- map response payloads to canonical hashes for replay
- map tool-call payloads to typed internal calls

Normalization must be deterministic and logged.

## Determinism and Replay

The provider adapter must preserve enough information for run replay and audit.

At minimum, every provider call should persist:

- request timestamp
- request class
- selected model
- normalized prompt payload hash
- normalized tool schema hash if tools are used
- raw response hash
- parse status
- retry count
- final error if any

If the upstream provider returns token usage or request IDs, those should be
captured as well.

The system should not assume perfect determinism from the provider, but it must
preserve sufficient metadata to understand what happened.

## Error Classes

The adapter should classify failures into explicit categories.

### TransportError

Examples:

- connection refused
- DNS failure
- TLS failure

### TimeoutError

Examples:

- client timeout
- provider timeout

### RateLimitError

Examples:

- token or request throttling

### SchemaError

Examples:

- invalid JSON
- missing required fields
- malformed tool call envelope

### PermissionError

Examples:

- missing API key
- unauthorized model access

### ProviderCapabilityError

Examples:

- requested tool-calling on a provider that cannot support it
- requested structured output mode not supported by the adapter

These errors should be surfaced upward without ambiguity.

## Retry Policy

Suggested initial policy:

- retry `TransportError`, `TimeoutError`, and `RateLimitError`
- do not silently retry `SchemaError` more than a small bounded number of times
- do not retry `PermissionError` or `ProviderCapabilityError`

All retries must be visible in the run record.

## Model Roles

The runtime may use different model roles for different tasks.

Suggested logical roles:

- `mutation_model`
- `coding_agent_model`
- `diagnosis_model`
- `review_model`

These roles should map to actual model names in config rather than being
hard-coded into business logic.

## Safety Requirements

The provider layer is a high-risk boundary because it can generate proposals
that eventually become executable artifacts.

Required safety properties:

- no implicit tool execution
- no silent schema downgrade
- no hidden provider fallback to a different model unless configured
- no hidden prompt rewriting that changes system law

If the adapter must inject compatibility prompts or wrappers, those wrappers
must be:

- explicit
- versioned
- logged

## Observability Requirements

Every provider call should emit enough information to answer:

- which model was used
- for which run and candidate
- with which prompt class
- with which retry behavior
- with what parse outcome
- with what tool-call outcome if any

Provider logs should be linked to candidate runs and archive entries through
stable identifiers.

## Configuration Surface

The provider config should include at least:

- `base_url`
- `api_key_env`
- `default_model`
- `mutation_model`
- `coding_agent_model`
- `diagnosis_model`
- `timeout_seconds`
- `max_retries`
- `supports_native_tools`
- `supports_strict_json`

Optional fields:

- `organization`
- `headers`
- `temperature_defaults`
- `token_limit_overrides`

## Required Tests

The provider layer should not be considered trustworthy until it has tests for:

- plain text generation path
- structured generation path
- tool-calling path
- malformed JSON handling
- malformed tool call handling
- retry-on-timeout behavior
- no-retry on auth failure
- canonical hashing of requests and responses

## Initial Implementation Guidance

The first Go implementation should expose one internal provider interface and
one concrete local-provider adapter.

Recommended internal package:

- `internal/provider`

Recommended first implementation pieces:

1. request and response types
2. config loader
3. OpenAI-compatible adapter
4. structured-output validator
5. tool schema normalizer
6. logging and hashing hooks
7. adapter tests

## Known Open Questions

These should be resolved once the exact local provider is pinned down:

- whether the provider supports native tool-calling
- whether it supports strict JSON or schema-constrained generation
- whether it uses Chat Completions, Responses, or a custom surface
- whether request IDs and token usage are available
- whether parallel tool calls are supported or should be disabled

Until those are answered, the Go port should assume the narrowest safe
contract and explicitly widen only after verification.
