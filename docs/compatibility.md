# Compatibility

`agentid-cli` uses its own semantic versioning and is not lockstepped to the main AgentID repository version.

Compatibility is expressed through the vendored public OpenAPI snapshot and tested command coverage:

- the CLI binds each release to a specific `api/public/openapi.json` snapshot
- the main AgentID repository remains responsible for generating and publishing the public contract
- breaking public API changes must be reflected upstream in OpenAPI, public docs, and compatibility notes before the CLI updates its snapshot

Until explicit server-version negotiation exists, this repository should document the tested OpenAPI revision in release notes and README updates.

