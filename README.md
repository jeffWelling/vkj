# vkj

[![Go Report Card](https://goreportcard.com/badge/github.com/jeffWelling/vkj)](https://goreportcard.com/report/github.com/jeffWelling/vkj)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Latest Release](https://img.shields.io/github/v/release/jeffWelling/vkj)](https://github.com/jeffWelling/vkj/releases/latest)

A CLI client for [Vikunja](https://vikunja.io) task management, designed primarily for AI agent consumption and secondarily for human use. Covers 22 resource groups with 100+ subcommands.

All output uses a structured JSON envelope by default, with deterministic exit codes, so agents can parse results without guessing. Humans can switch to `--output table` or `--output text` when working interactively.

## Installation

**From source (requires Go 1.21+):**

```bash
go install github.com/jeffWelling/vkj@latest
```

**From GitHub releases:**

Download the binary for your platform from the [releases page](https://github.com/jeffWelling/vkj/releases), then place it in your PATH.

**Build from source:**

```bash
git clone https://github.com/jeffWelling/vkj.git
cd vkj
make build
```

## Quick Start

### 1. Configure

Set your Vikunja server URL and API token. Choose one method:

**Environment variables (recommended for CI and agents):**

```bash
export VIKUNJA_URL=https://vikunja.example.com
export VIKUNJA_TOKEN=your-api-token
```

**Config file:**

```bash
vkj config init --url https://vikunja.example.com --token your-api-token
```

**Username/password login (stores a JWT session):**

```bash
vkj config init --url https://vikunja.example.com
vkj login --username alice --password secret
```

### 2. Verify connectivity

```bash
vkj server info
```

### 3. First commands

```bash
# List all projects
vkj project list

# Create a task
vkj task create --project-id 1 --title "Buy milk" --priority 2

# Get a task
vkj task get --id 42

# Update a task
vkj task update --id 42 --done true

# Move a task to trash (destructive operations require --confirm)
vkj task delete --id 42 --confirm
```

## Configuration

### Config file

Location: `~/.config/vkj/config.json`

```json
{
  "server_url": "https://vikunja.example.com",
  "token": "your-api-token",
  "default_output": "json",
  "timeout": 30,
  "skip_version_check": false,
  "log_level": "error",
  "audit_log": true
}
```

### Environment variables

| Variable | Purpose |
|----------|---------|
| `VIKUNJA_URL` | Server URL (overrides config file) |
| `VIKUNJA_TOKEN` | API token (overrides config file) |
| `NO_COLOR` | Disable color output when set to any value |

### Precedence

CLI flags > environment variables > config file > defaults.

Use the Vikunja server root as `server_url`; vkj appends `/api/v1` itself. A
legacy URL ending exactly in `/api/v1` is normalized to the root. Other
API-version suffixes are rejected to avoid mixed or doubled API paths.

Configuration and session files are stored with mode `0600`. Audit directories
use `0700` and audit files use `0600`.

## Output Format

### Success envelope

Every successful response wraps data in a JSON envelope:

```json
{
  "success": true,
  "data": {
    "id": 42,
    "title": "Buy milk",
    "done": false,
    "priority": 2
  },
  "meta": {
    "action": "created"
  }
}
```

List responses include pagination metadata:

```json
{
  "success": true,
  "data": [ ... ],
  "meta": {
    "total": 150,
    "page": 1,
    "per_page": 20,
    "total_pages": 8
  }
}
```

### Error envelope

Errors use the same structure with `success: false`:

```json
{
  "success": false,
  "error": {
    "code": "not_found",
    "message": "task 999 not found"
  }
}
```

### Exit codes

| Code | Meaning | Retryable |
|------|---------|-----------|
| 0 | Success | - |
| 1 | General error | No |
| 2 | Usage/validation error | No |
| 3 | Not found | No |
| 4 | Authentication failure | No |
| 5 | Conflict / already exists | No |
| 10 | Transient (rate limit, timeout) | Yes |
| 11 | Server error | Yes |

## Command Reference

### Core resources

| Resource | Subcommands | Description |
|----------|-------------|-------------|
| `task` | `list`, `get`, `create`, `update`, `delete`, `ensure`, `duplicate`, `position`, `read`, `labels`, `trash` | Tasks within projects |
| `project` | `list`, `get`, `create`, `update`, `delete`, `duplicate`, `ensure`, `users`, `trash` | Projects (top-level containers) |
| `label` | `list`, `get`, `create`, `update`, `delete`, `ensure` | Color-coded labels |
| `comment` | `list`, `get`, `create`, `update`, `delete` | Comments on tasks |
| `view` | `list`, `get`, `create`, `update`, `delete` | Project views (list, kanban, table, gantt) |
| `bucket` | `list`, `create`, `update`, `delete`, `ensure`, `move-task` | Kanban buckets within views |
| `filter` | `list`, `get`, `create`, `update`, `delete`, `ensure` | Saved filter presets |
| `attachment` | `list`, `upload`, `download`, `delete` | Task file attachments |
| `time-entry` | `list`, `get`, `create`, `update`, `delete` | Global, project, and task time entries |

### Collaboration

| Resource | Subcommands | Description |
|----------|-------------|-------------|
| `team` | `list`, `get`, `create`, `update`, `delete`, `add-member`, `remove-member` | Team management |
| `assignee` | `list`, `add`, `remove`, `bulk` | Task assignees |
| `share` | `list`, `get`, `create`, `delete` | Project link shares (v2.8 has no update route) |
| `share-user` | `list`, `add`, `update`, `remove` | Per-user project sharing |
| `share-team` | `list`, `add`, `update`, `remove` | Per-team project sharing |
| `reaction` | `list`, `add`, `remove` | Emoji reactions on tasks/comments |
| `webhook` | `list`, `create`, `update`, `delete`, `ensure` | Project webhooks |
| `relation` | `create`, `delete` | Task-to-task relations |
| `subscription` | `subscribe`, `unsubscribe` | Subscribe to projects/tasks |
| `notification` | `list`, `mark-read` | User notifications |

### System

| Resource | Subcommands | Description |
|----------|-------------|-------------|
| `server` | `info`, `version`, `schema` | Server info, version check, schema introspection |
| `config` | `init`, `show` | Configuration management |
| `token` | `list`, `create`, `delete` | API token management |
| `user` | `get`, `search`, `settings` | User info and settings |
| `login` / `logout` | - | JWT session management |
| `migration` | `csv`, `planka`, `ticktick`, `vikunja-file`, `wekan` | Vikunja 2.8 data migrators |
| `completion` | `bash`, `zsh`, `fish` | Shell completion scripts |

Each migration service supports `status` and `migrate`; CSV also supports
`detect` and `preview`.

For detailed flags and usage, run `vkj <resource> <command> --help`.

## AI Agent Usage

vkj is built for programmatic consumption. Key features for agents:

### Structured output

All output is JSON by default. Parse `success`, `data`, and `error.code` fields deterministically. Use `--quiet` to get only resource IDs, one per line.

### Schema introspection

Discover all available commands and their server availability:

```bash
vkj server schema
```

The schema output includes the full command tree, flags, mapped HTTP method/path,
and an `available`, `unavailable`, or `unknown` availability state. `unknown`
means the server did not provide enough route metadata; vkj does not guess.
Results are cached for 24 hours; use `--no-cache` to rebuild.

### Idempotent operations

The `ensure` verb provides create-or-update semantics. It matches on identity keys (e.g., title), creates if missing, updates if changed, and returns `"action": "unchanged"` if already in the desired state:

```bash
vkj task ensure --project-id 3 --title "Daily standup" --priority 1
vkj project ensure --title "Q1 Planning" --hex-color "#3498db"
```

### Dry run

Preview any mutation without making API calls:

```bash
vkj task create --project-id 3 --title "Test" --dry-run
```

### Safety gates

Destructive operations (`delete`, `remove`, `unsubscribe`) require `--confirm`:

```bash
vkj task delete --id 42 --confirm
```

### Field selection

Reduce output to specific fields:

```bash
vkj task list --fields id,title,done
```

### JSON input

Pass complex payloads via `--json` (inline or from stdin):

```bash
vkj task create --json '{"title":"Test","project_id":3,"priority":2}'
echo '{"title":"Test"}' | vkj task create --project-id 3 --json -
```

### Audit log

All mutations are logged locally with before/after snapshots at
`~/.config/vkj/audit/`. Token, password, secret, credential, authorization,
and API-key fields are recursively redacted. Disable per-call with
`--skip-audit-log`.

### Rich text

Vikunja v2.8 returns and accepts task descriptions and comments as HTML by
default, and vkj preserves that server default. Plain `--description`,
`--comment`, and JSON values are therefore HTML-capable strings, not implicitly
Markdown. Vikunja's Markdown representation requires the API's explicit
`format=markdown`/`X-Vikunja-Format` contract, which this CLI does not currently
expose.

### Example: Claude Code / MCP integration

```bash
# Discover capabilities
vkj server schema

# Create a project idempotently
vkj project ensure --title "Sprint 42"

# Bulk create tasks from JSON array
vkj task create --json '[
  {"title":"Task A","project_id":3},
  {"title":"Task B","project_id":3}
]'

# Check results
vkj task list --project-id 3 --fields id,title,done --quiet
```

## Global Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--output` | `-o` | `json` | Output format: `json`, `table`, `text` |
| `--fields` | | | Comma-separated list of fields to include |
| `--quiet` | `-q` | `false` | Output only IDs, one per line |
| `--token` | | | API token (overrides config and env) |
| `--url` | | | Server URL (overrides config and env) |
| `--timeout` | | `30` | Request timeout in seconds |
| `--insecure` | | `false` | Skip TLS certificate verification |
| `--json` | | | JSON payload for create/update (`-` reads stdin) |
| `--dry-run` | | `false` | Show what would be done without making API calls |
| `--confirm` | | `false` | Skip confirmation prompts on destructive operations |
| `--skip-version-check` | | `false` | Skip server version compatibility check |
| `--skip-audit-log` | | `false` | Disable audit log for this operation |
| `--log-file` | | | Path to log file |
| `--log-level` | | `error` | Log level: `error`, `warn`, `info`, `debug` |
| `--no-color` | | `false` | Disable color and ANSI escapes |

## Testing

### Unit tests

```bash
make test
```

### Integration tests

The integration target starts pinned Vikunja 2.8.0, injects an ephemeral JWT
only into the test process, runs both tagged suites, and tears the instance down:

```bash
make test-integration
```

Use `make test-setup` / `make test-teardown` only when you want to keep the
dedicated test instance running for manual investigation.

### E2E tests

E2E tests verify output format, error envelopes, and exit codes against a live server. They run as part of `make test-integration`.

### Workflow tests

Multi-step scenario tests that exercise full CRUD lifecycles across resource types. Also included in `make test-integration`.

## License

MIT -- see [LICENSE](LICENSE).
