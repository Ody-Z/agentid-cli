# agentid-cli

`agentid-cli` is the standalone open-source CLI for the AgentID public runtime API.

This repository intentionally consumes the committed public OpenAPI contract produced by the main AgentID repository. It does not import internal Python code, reach into service-layer logic, or redefine server business rules locally.

## Scope

- Repository: standalone Go CLI with independent versioning
- Transport: `agent -> CLI -> Go client -> REST API`
- Contract source: vendored snapshot from `AgentID/docs-site/public/openapi.json`
- Auth: `AGENTID_AGNT_KEY` bearer token
- Default API base URL: `https://api.agent-id.dev`

The v1 runtime surface currently targets:

- `agent whoami`
- `email inbox list`
- `email message get`
- `email reply`
- `email send`
- `sms number`
- `sms messages`
- `sms wait-for-code`
- `wallet address`
- `wallet balance`
- `wallet policy`
- `wallet intents`
- `wallet send`

## Configuration

Global flags override environment variables.

| Setting | Env var | Default |
| --- | --- | --- |
| API base URL | `AGENTID_BASE_URL` | `https://api.agent-id.dev` |
| AGNT key | `AGENTID_AGNT_KEY` | none |
| Request timeout | `AGENTID_TIMEOUT` | `30s` |

`AGENTID_TIMEOUT` accepts Go durations like `45s` or bare integers interpreted as seconds.

## Usage

```bash
agentid agent whoami
agentid --json email inbox list --limit 10
agentid email message get msg_123
agentid email reply msg_123 --input reply.json
agentid email send --input send-email.json
agentid sms number
agentid sms wait-for-code --input -
agentid wallet address
agentid wallet balance
agentid wallet policy
agentid wallet intents --limit 10
agentid wallet send --input transfer.json
```

Commands that accept complex request bodies read JSON from `--input`. Use `--input -` to read from `stdin`.

When `--json` is set:

- success payloads are written as stable JSON to `stdout`
- structured errors are written as JSON to `stderr`
- no human-readable text is mixed into `stdout`

## Error model

The CLI preserves upstream HTTP status and `detail`, then adds a local machine-readable category:

- `config`
- `auth`
- `network`
- `timeout`
- `api-validation`
- `api`

Exit codes are stable:

| Exit code | Meaning |
| --- | --- |
| `0` | success |
| `1` | unexpected internal failure |
| `2` | usage error |
| `3` | configuration error |
| `4` | auth failure |
| `5` | API validation or request-shape failure |
| `6` | timeout |
| `7` | network failure |
| `8` | other API failure |

## Contract workflow

`api/public/openapi.json` is a vendored snapshot from the main AgentID repository.

To refresh it from a local checkout:

```bash
./tools/sync_openapi.sh /absolute/path/to/AgentID
```

The CLI should only depend on public contract artifacts and public error semantics. Any public API breaking change must land in the main repository with updated OpenAPI, docs, and compatibility notes before this repository consumes it.

## Development status

This repository ships a thin hand-written client first. OpenAPI-based code generation can be introduced later if the public surface becomes stable enough to justify it, but ergonomic command behavior and output shape remain hand-owned in this repo.
