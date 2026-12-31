# lomocon

Local model consult: one bounded, tool-free request to an OpenAI-compatible Chat Completions server. No model or endpoint is built in. There are no runtime dependencies beyond the Go binary and your system's TLS trust store.

## Build and run

```sh
go test ./...
go build -o "$HOME/.local/bin/lomocon" .

export CONSULT_BASE_URL=https://your-server.example/v1
export CONSULT_MODEL=vendor/model
lomocon notes.md 'What was decided? One line per person.' --section Decisions
```

| Setting | Meaning |
| --- | --- |
| `CONSULT_BASE_URL` | Required API base, including any `/v1` or deployment prefix. The CLI appends `/chat/completions`. `--base-url` overrides it. |
| `CONSULT_MODEL` | Required provider model ID. `--model` overrides it. |
| `CONSULT_API_KEY` | Optional bearer token. Supply it in the environment, not as a command-line argument or a committed file. Use HTTPS for nonlocal endpoints. |
| `CONSULT_REQUEST_OPTIONS` | Optional JSON object for `chat_template_kwargs`, `reasoning_effort`, `temperature`, `max_tokens`, or `max_completion_tokens`. By default no vendor-specific options are sent. |

For Qwen on vLLM, the tested request override is:

```sh
export CONSULT_REQUEST_OPTIONS='{"chat_template_kwargs":{"enable_thinking":false}}'
```

Unset it when switching to a provider that doesn't support it. If the provider requires `max_completion_tokens` instead of `max_tokens`, set `CONSULT_REQUEST_OPTIONS='{"max_completion_tokens":768}'`. Supply only documents you're authorized to send to the chosen endpoint. This is a Chat Completions client, not an adapter for unrelated API protocols.

## Workflow

- `--section 'Exact heading'` sends just one Markdown or `[Bracket]` section, including Markdown subsections, not the whole input.
- `--require 'literal'` is repeatable and checks case-insensitive inclusion, not factual correctness. `--creative` allows one labeled original suggestion.
- `--seconds 20` is the default elapsed budget. It covers the HTTP exchange and response-body read. There are no application retries, redirects, agent tools, or fallback providers. Timeout cancels the client request.
- JSON goes to stdout. Exit `0` = `OK`, `1` = `ERROR`, `2` = `INCOMPLETE`, `124` = `TIMED_OUT`. Treat only `OK` as an answer to review. On timeout, finish the user task directly rather than automatically retrying.

When the provider reports both counts, `OK` and `INCOMPLETE` results include `usage.prompt_tokens` and `usage.completion_tokens`. Missing, partial, negative or malformed counts are omitted, not estimated. An absent `usage` field does **not** mean zero work. Count incomplete attempts too. `seconds` is elapsed client time, not GPU time.

For extraction, name the output fields and their order. For example, ask for `[file, operation, error, line_number]` as a JSON array, then compare the values to that line in the original file. A successful response is not a diagnosis. Prefer ordinary search when the exact strings are known.

The tests use a local HTTP server; they don't need credentials or an inference endpoint.

## Commit attribution

Commits created by the S0nder agent carry an `Agent: S0nder` trailer. The trailer identifies the agent's contribution; the Git signature identifies the signing key. To list S0nder commits:

```sh
git log --grep='^Agent: S0nder$'
```
