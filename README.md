# agent-harness

A minimal AI agent harness in Go: one binary, a chat REPL, a pluggable
model provider, and a small set of tools (bash, read/write/edit file) the
model can call, with permission checks and resumable sessions. Built as a
portfolio project, not a product.

## Quickstart

```sh
go build -o bin/harness ./cmd/harness
cp harness.yaml.example harness.yaml   # edit endpoint/model/api_key_env
export ZAI_API_KEY=...                 # or whatever api_key_env names
./bin/harness -config harness.yaml
```

```
> list the files in this directory
[agent runs the bash tool, shows the output, then answers]
> /exit
```

No API key yet? `./bin/harness -list-sessions` runs with no network and no
config needed and just prints `no saved sessions`.

## Install

Requires Go 1.26+ (go.mod pins the exact toolchain via `GOTOOLCHAIN=auto`).

```sh
go build -o bin/harness ./cmd/harness
# or: make build
```

## Usage

Copy `harness.yaml.example` to `harness.yaml` and adjust it, e.g. for
Z.ai's Anthropic-compatible GLM endpoint:

```yaml
provider:
  name: anthropic
  endpoint: https://api.z.ai/api/anthropic
  model: glm-4.6
  api_key_env: ZAI_API_KEY

agent:
  max_steps: 20

tools:
  workspace_root: .
  bash_timeout_s: 30

permissions:
  allow:
    - "^git status"
  deny: []

sessions:
  dir: sessions
```

Set the API key named by `api_key_env` in the environment (never in the
config file or committed anywhere), then run:

```sh
export ZAI_API_KEY=...
./bin/harness -config harness.yaml
```

Type a message at the `>` prompt; `/exit` quits. The model can call tools
to inspect or change files under `tools.workspace_root` and run shell
commands there, subject to the permission checks below.

Flags: `-config <path>` (default `harness.yaml`), `-yes` (skip permission
prompts), `-session <id>` (resume), `-list-sessions` (list and exit).

## Architecture

```
cmd/harness            REPL: wires config, provider, tools, agent, session
   |
   v
internal/agent         Agent.Step(): model turn -> tool calls -> results -> model turn, until done or MaxSteps
   |                \
   v                 v
internal/provider     internal/tools        internal/permissions
  Provider interface    bash, read_file,       Policy.Decide() + Confirmer
  AnthropicClient        write_file, edit_file   (deny-list / allow / ask)
  (SSE streaming)        (confined to a
                          workspace root)
   ^
   |
internal/config        internal/session
  YAML + env vars         save/load/list conversations as JSON
```

- `internal/provider` — the `Provider` interface (`Send(ctx, Request,
  onTextDelta) (Response, error)`) and an `AnthropicClient` implementation
  that streams the Messages API over SSE and reconstructs text and
  tool-call content blocks from the event stream. Any Anthropic-compatible
  endpoint (Anthropic itself, Z.ai GLM, etc.) works through the same
  client — only the endpoint, model, and API key change.
- `internal/agent` — the `Agent` loop: send the conversation to the
  provider, and if it asks for tool calls, run them and feed the results
  back as a new turn, repeating until the model gives a final answer or
  `MaxSteps` is hit. `History()`/`SetHistory()` let `cmd/harness` save and
  resume a conversation. Tested against a scripted `fakeProvider`, no
  network needed.
- `internal/tools` — `bash` (timeout, runs in the workspace root, not a
  sandbox), `read_file`, `write_file`, `edit_file` (exact-match
  find/replace). All file paths are resolved against a workspace root and
  rejected if they would escape it (`..`, absolute paths). `bash`,
  `write_file`, and `edit_file` go through `internal/permissions` before
  they run.
- `internal/permissions` — decides whether an action (a shell command, or
  a file write/edit) may proceed: a built-in deny-list, then config
  allow/deny regexes, then (if neither matched) an interactive confirm.
- `internal/session` — saves a conversation's message history to
  `sessions/<id>.json` and lists/loads it back.
- `internal/config` — YAML file + environment variable overrides; the API
  key itself is read from an environment variable only, never from a file.
- `cmd/harness` — wires config, provider, tools, permissions, session, and
  agent into a REPL.

## Permissions

Before running `bash`, `write_file`, or `edit_file`, the harness checks the
action against a policy:

1. A small built-in deny-list always blocks a few things regardless of
   config or flags: `rm -rf /`, `mkfs`, `dd` to a device, shell fork
   bombs, and `curl|sh`-style pipes.
2. `permissions.deny` / `permissions.allow` in the config are regular
   expressions matched against the action (the shell command, or
   `write_file: path` / `edit_file: path`). Deny wins over allow.
3. Anything not covered by 1 or 2 prompts interactively (`allow "..."?
   [y/N]`), unless the harness was started with `-yes`, which approves
   everything except the built-in deny-list.

## Sessions

Every run has a session (a timestamp-based ID by default). After each
turn, the full conversation is saved as JSON under `sessions/<id>.json`
(configurable via `sessions.dir`).

```sh
./bin/harness -config harness.yaml                  # starts a new session
./bin/harness -config harness.yaml -list-sessions   # list saved sessions
./bin/harness -config harness.yaml -session <id>    # resume one
```

## Development

```sh
make build   # go build
make test    # go test ./...
make vet     # go vet ./...
make fmt     # gofmt -l . (fails nothing, just lists unformatted files)
make check   # vet + fmt + test
make cover   # test with coverage, print the total
make docker  # docker build -t agent-harness:local .
```

`internal/agent` and `internal/tools` are both over 70% statement coverage
(95% and 81% respectively as of the last check-in; run `make cover` for
current numbers).

`.github/workflows/ci.yml` runs `go vet`, `gofmt -l`, `go test ./...`,
`go build`, then a `docker build`, on push/PR.

The `Dockerfile` is a two-stage build: `golang:1.25-alpine` compiles a
static binary (`CGO_ENABLED=0`), the final image is `alpine:3.20` running
as a non-root user — about 23MB. Alpine (not `scratch`) is used
deliberately so the `bash` tool's `sh -c` has a shell to run.

## Known limitations (by design, for now)

No MCP client, no second provider. See the project plan for what's next.

## Status and roadmap

Working: provider interface with streaming, agent loop, tools, permissions, sessions, Docker, CI.
Not yet: MCP client and a second provider.

## License

MIT
