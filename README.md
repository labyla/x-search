# xsearch

`xsearch` is a local Twitter/X research tool that works both as a normal command-line program for humans and as an agent-ready executable for AI agents.

Humans can build or install the binary and run it directly as `xsearch`. Agents can use the same executable by following the root [`SKILL.md`](SKILL.md), which describes how to map research requests to commands, handle JSON output, paginate results, and avoid exposing cookie secrets.

It is written in Go, built with Cobra, stores config at `~/.xsearch/config.json`, and prints JSON for every command, including errors and help output.

## Features

- Search Twitter/X posts.
- Search Twitter/X users.
- Fetch a post by ID.
- Import browser-exported cookies from a file or stdin.
- Page through search results with returned cursors.
- Keep command output machine-readable with JSON-only responses.
- Provide root `SKILL.md` guidance for AI agents using the same local executable.

## Humans And Agents

For human use, install or build the CLI and run commands such as:

```bash
xsearch search-posts "open source ai lang:en -filter:replies"
```

For agent use, keep the executable available as `xsearch` and point the agent at [`SKILL.md`](SKILL.md). The skill is not a separate implementation; it is operational guidance for using this same CLI safely and consistently.

## Optional OpenClaw Source Packets

`xsearch` remains the local cookie-session CLI for direct Twitter/X research.
If an agent is already running OpenClaw with TweetClaw installed, it can use
TweetClaw as a companion source-packet provider before returning to `xsearch`
for local investigation.

```bash
openclaw plugins install npm:@xquik/tweetclaw
openclaw plugins inspect tweetclaw --runtime --json
```

Use this path only when the user explicitly wants OpenClaw/TweetClaw in the
workflow. Keep TweetClaw credentials in OpenClaw plugin config, use `explore`
before live calls, and require approval for write-like, private, paid,
recurring, monitor, webhook, or account-scoped actions. Do not paste API keys,
signing keys, cookies, or raw account credentials into prompts, docs, issues,
or logs.

## Install From Source

Requirements:

- Go, using the version declared in `go.mod`.

Build the CLI from a checkout:

```bash
go build -o xsearch ./cmd/xsearch
```

Or install it into your Go binary path:

```bash
go install ./cmd/xsearch
```

After installing, confirm the CLI is available:

```bash
xsearch --help
```

## Configuration

Initialize the config file:

```bash
xsearch config init
```

The default config file is:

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

Show the current config:

```bash
xsearch config show
```

Set individual values:

```bash
xsearch config set network.proxy "127.0.0.1:1080:socks5"
xsearch config set network.user_agent "Mozilla/5.0 ..."
```

You can override the config path with `--config` or `XSEARCH_CONFIG`.

## Authentication

`xsearch` uses your own authenticated browser cookie session. Do not share or commit cookies.

Import cookies from a browser export file:

```bash
xsearch auth import-cookies /path/to/cookies.json
```

Import cookies from stdin:

```bash
cat /path/to/cookies.json | xsearch auth import-cookies -
```

Accepted cookie input formats:

- JSON object with a `cookies` array.
- Raw JSON array of cookie objects.
- Cookie header string such as `auth_token=...; ct0=...; twid=...`.

Imported cookies are stored as a Cookie header string in `auth.cookies`. Command output redacts cookie values.

Check auth configuration:

```bash
xsearch auth status
```

## Usage

Fetch a post by ID:

```bash
xsearch get-post "1234567890"
```

Search posts:

```bash
xsearch search-posts "open source ai lang:en -filter:replies"
```

Search users:

```bash
xsearch search-users "openai"
```

Fetch the next page by passing the returned `cursor_bottom` back with the same query:

```bash
xsearch search-posts "open source ai lang:en -filter:replies" --cursor "<cursor_bottom>"
xsearch search-users "openai" --cursor "<cursor_bottom>"
```

## Search Query Tips

`xsearch` passes your query string through to Twitter/X search. Quote shell arguments that contain spaces or operators.

Useful examples:

```text
(release OR update) (from:openai OR from:github) lang:en -filter:replies
(solana) -scam -giveaway (#sol OR #crypto) lang:en -filter:replies
(from:nasa OR from:spacex)
```

Common query parts:

- Words: `(word1 OR word2 OR ...)`
- Excluded words: `-word`
- Hashtags: `(#tag1 OR #tag2 OR ...)`
- Users: `(from:user1 OR from:user2)`
- Language: `lang:en`
- Exclude replies: `-filter:replies`

## JSON Output

Successful commands use this shape:

```json
{
  "ok": true,
  "data": {}
}
```

Errors use this shape:

```json
{
  "ok": false,
  "error": {
    "message": "...",
    "code": "..."
  }
}
```

Some errors may omit `code`.

## Security Notes

- Cookies are secrets. Do not paste real cookies into issues, logs, documentation, or commits.
- `config show`, `auth status`, and cookie import output do not reveal raw cookie values.
- If searches begin failing, your browser session may have expired or Twitter/X may be requiring fresh authentication.

## Development

Run tests:

```bash
go test ./...
```

Build the CLI:

```bash
go build ./cmd/xsearch
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for development guidelines.
