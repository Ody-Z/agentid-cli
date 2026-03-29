# Architecture

## Source of truth

The only public truth consumed by this repository is the committed AgentID public HTTP contract:

- OpenAPI snapshot: `AgentID/docs-site/public/openapi.json`
- Public error semantics: `AgentID/docs-site/errors.md`

This repository must not depend on internal Python service-layer code from the main AgentID repository.

## Internal layout

- `cmd/agentid`: process entrypoint
- `internal/cli`: command routing, flag parsing, human-readable rendering, exit-code mapping
- `internal/client`: thin REST client, request/response types, error classification
- `internal/config`: environment variables and global option resolution
- `internal/output`: JSON and text output helpers
- `api/public/openapi.json`: vendored public contract snapshot

## Design constraints

- The CLI is a consumer of the public runtime API, not a second implementation of server rules.
- Command behavior should stay thin and transport-oriented.
- JSON mode is contract-like and must remain stable for automation.
- Human-readable output can evolve, but it must remain concise and unambiguous.
- Public runtime scope is distinct from bootstrap and control-plane scope.

