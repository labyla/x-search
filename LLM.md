# LLM.md

Agent-facing guidance for working on `xsearch`, a Go/Cobra CLI for retrieving Twitter/X posts and users with a user-provided authenticated cookie session.

## Project Shape

This repository is the Go module `github.com/labyla/x-search`.

- Root package: Twitter/X request, parsing, and domain logic.
- `cmd/xsearch/main.go`: minimal CLI entrypoint; it should only call the CLI package.
- `internal/cli`: all Cobra command wiring, config handling, JSON output, auth status, cookie import, and command tests.
- `utils/`: shared HTTP, JSON, map, OS, and string helpers.
- `skills/x-twitter-research/SKILL.md`: agent workflow for using the built `xsearch` CLI for research tasks.

Do not prepare this project for GitHub unless explicitly asked. Do not add `README.md`, `CONTRIBUTING.md`, release builds, badges, packaging, or publication metadata as drive-by work.

## Supported CLI Surface

Document and preserve these commands:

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

The CLI uses Cobra. Help must work at every command level and output JSON.

## Output Contract

All CLI output must be JSON, including errors and help output. Do not add plain-text command output.

Success output uses:

```json
{
  "ok": true,
  "data": {}
}
```

Error output uses:

```json
{
  "ok": false,
  "error": {
    "message": "..."
  }
}
```

Some errors also include an error `code`; preserve existing codes and avoid changing them casually.

## Config Contract

The default config path is exactly:

```text
~/.xsearch/config.json
```

Expand `~` with `os.UserHomeDir()`. Do not move config back to platform-specific directories such as `os.UserConfigDir()`. Existing `XSEARCH_CONFIG` and `--config` overrides may remain.

The config schema is:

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

Keep `auth.cookies` as a string. It stores a Cookie header value such as `auth_token=...; ct0=...; twid=...`. Do not change it to an array or object.

`config init` must create the config directory with `0700` permissions and the config file with `0600` permissions.

## Authentication And Cookies

Authentication is supplied by the user's own browser cookie session. Treat cookies as secrets.

- Never print raw cookies in command output, tests, logs, docs examples, or failure messages.
- Continue redacting cookies in all config/auth output.
- `auth import-cookies <path>` accepts browser-export JSON or a Cookie header string and stores a redacted string in `auth.cookies`.
- `auth import-cookies -` reads from stdin.
- Browser-export JSON may be an object with a `cookies` array or a raw array of cookie objects.
- Imported JSON cookies should be converted to `name=value; name=value` form, including only non-empty names and values and preferring `x.com` or `twitter.com` domains when a domain exists.

## Query Building Guidance

When implementing or documenting research workflows, map structured user constraints into one Twitter/X search query string. Join non-empty blocks with one space in this order:

1. words block
2. negative words block
3. hashtags block
4. from-users block
5. language block
6. replies filter block

Use these formats:

- Words: `(word1 OR word2 OR ...)`
- Negative words: `-word`
- Hashtags: `(#tag1 OR #tag2 OR ...)`; add `#` automatically when building from raw tag names.
- From users: `(from:user1 OR from:user2 OR ...)`; use lowercase usernames without `@`.
- Language: append as-is, usually `lang:en`.
- Exclude replies: append `-filter:replies`; include replies by omitting this block.

Practical examples:

```text
(release OR update) (from:openai OR from:github) lang:en -filter:replies
(solana) -scam -giveaway (#sol OR #crypto) lang:en -filter:replies
(from:nasa OR from:spacex)
```

Quote shell arguments that contain spaces or operators:

```bash
xsearch search-posts "(release OR update) (from:openai OR from:github) lang:en -filter:replies"
```

## Search Command Mapping And Pagination

Map user requests to existing commands:

- Search posts or tweets: `xsearch search-posts <query>`
- Search accounts/users: `xsearch search-users <query>`
- Fetch a specific post/tweet by ID: `xsearch get-post <post_id>`

Search responses include `cursor_top` and `cursor_bottom`. To fetch more results for the same query, pass the returned bottom cursor back with `--cursor`:

```bash
xsearch search-posts "open source ai lang:en" --cursor "<cursor_bottom>"
xsearch search-users "openai" --cursor "<cursor_bottom>"
```

Keep the query unchanged while paginating. Use `cursor_bottom` for the next page in normal forward pagination. Preserve JSON-only output and do not hide or rename cursor fields.

## Development Commands

- `go test ./...`: run all tests. Some root tests may use live-style X.com auth fixtures or require network access.
- `go test ./internal/cli`: run deterministic CLI tests.
- `go test -run TestBuildQuery`: run the deterministic query-building test.
- `go build ./cmd/xsearch`: compile the CLI.
- `gofmt -w <files>`: format changed Go files.
- `go mod tidy`: only after changing imports or dependencies.

## Coding Guidance

- Keep `cmd/xsearch/main.go` minimal.
- Put CLI behavior in `internal/cli`.
- Match the existing small, direct Go style.
- Use Cobra for command structure.
- Preserve JSON-only output.
- Avoid broad refactors of core request logic when changing CLI/docs.
- Do not add new commands unless explicitly requested and supported by implementation.
- Do not change Twitter/X request logic unless necessary for the requested behavior.

## Testing Guidance

Prefer deterministic tests for CLI command wiring, JSON output, config handling, cookie parsing/import, and query construction.

For live-network behavior, document required cookies, network access, and any skipped tests in the final response. Do not commit real credentials or browser-export cookie files.
