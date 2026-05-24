# xsearch

`xsearch` is a local Go CLI for retrieving Twitter/X posts and users with a user-provided authenticated cookie session.

It is built with Cobra, stores config at `~/.xsearch/config.json`, and prints JSON for every command, including errors and help output.

## Features

- Search Twitter/X posts.
- Search Twitter/X users.
- Fetch a post by ID.
- Import browser-exported cookies from a file or stdin.
- Page through search results with returned cursors.
- Keep command output machine-readable with JSON-only responses.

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
