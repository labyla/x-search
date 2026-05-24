# Contributing

Thanks for helping improve `xsearch`.

This project is a Go/Cobra CLI for retrieving Twitter/X information using a user-provided authenticated cookie session. Keep changes small, testable, and aligned with the existing command contract.

## Development Setup

Use the Go version declared in `go.mod`.

Run the full test suite:

```bash
go test ./...
```

Run focused CLI tests:

```bash
go test ./internal/cli
```

Build the CLI:

```bash
go build ./cmd/xsearch
```

Format changed Go files:

```bash
gofmt -w <files>
```

Run `go mod tidy` only when changing imports or dependencies.

## Project Layout

- `cmd/xsearch/main.go`: minimal executable entrypoint.
- `internal/cli`: Cobra commands, config, auth import, JSON output, and CLI tests.
- Root Go package: Twitter/X request, parsing, and domain logic.
- `utils/`: shared helpers.
- `LLM.md`, `AGENTS.md`, `CLAUDE.md`, and `SKILL.md`: agent-facing guidance.

## CLI Contract

Preserve the existing command structure unless a change is explicitly requested:

- `xsearch config init`
- `xsearch config show`
- `xsearch config set <key> <value>`
- `xsearch auth status`
- `xsearch auth import-cookies <path>`
- `xsearch auth import-cookies -`
- `xsearch get-post <post_id>`
- `xsearch search-posts <query>`
- `xsearch search-posts <query> --cursor <cursor>`
- `xsearch search-users <query>`
- `xsearch search-users <query> --cursor <cursor>`

All command output must remain JSON, including errors and help output.

## Config Contract

Default config path:

```text
~/.xsearch/config.json
```

Schema:

```json
{
  "auth": {
    "cookies": ""
  },
  "network": {
    "proxy": "",
    "user_agent": ""
  }
}
```

Keep `auth.cookies` as a string containing a Cookie header value. Do not change it to a JSON array or object.

`config init` should create the config directory with `0700` permissions and the config file with `0600` permissions.

## Security Rules

Cookies are secrets.

- Do not commit real cookies or browser-export cookie files.
- Do not print raw cookies in command output, test logs, examples, errors, or documentation.
- Keep cookie values redacted in config/auth output.
- Use fake placeholder values in tests and docs.

## Testing Guidance

Prefer deterministic tests for:

- Cobra command wiring.
- JSON output shapes.
- Error codes.
- Config path and permissions.
- Cookie import and redaction.
- Search query and pagination behavior.

Root-package tests may include live-style Twitter/X behavior and can require a valid authenticated session or network access. Keep new tests deterministic unless live behavior is the purpose of the change.

## Documentation Changes

Keep public documentation accurate for implemented behavior only. Do not document future commands, release binaries, package managers, or CI workflows before they exist.

Agent-facing docs belong in the existing agent guidance files. User-facing docs belong in `README.md` and `CONTRIBUTING.md`.

## Pull Request Checklist

Before submitting a change:

- Run `gofmt` on changed Go files.
- Run relevant tests, preferably `go test ./...`.
- Confirm JSON output remains JSON-only.
- Confirm no raw cookies or credentials were added.
- Mention any tests skipped because they require network access or live Twitter/X authentication.
