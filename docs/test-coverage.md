# Test Coverage Matrix

This matrix is aligned to the public runtime docs at `docs.agent-id.dev` and the vendored OpenAPI snapshot at `api/public/openapi.json`.

| Route | CLI surface | Status |
| --- | --- | --- |
| `GET /v1/agents/me` | `agent whoami` | implemented and fully tested |
| `GET /v1/email/inbox` | `email inbox list` | implemented and fully tested |
| `GET /v1/email/messages/{message_id}` | `email message get` | implemented and fully tested |
| `POST /v1/email/send` | `email send` | implemented and fully tested |
| `GET /v1/sms/number` | `sms number` | implemented and fully tested |
| `GET /v1/sms/messages` | `sms messages` | implemented and fully tested |
| `POST /v1/sms/wait-for-code` | `sms wait-for-code` | implemented and fully tested |
| `GET /v1/wallet/balance` | `wallet balance` | implemented and fully tested |
| `POST /v1/wallet/send` | `wallet send` | implemented and fully tested |
| `POST /v1/email/reply/{message_id}` | not yet exposed | docs-covered CLI gap |
| `GET /v1/wallet/address` | not yet exposed | docs-covered CLI gap |
| `GET /v1/wallet/policy` | not yet exposed | docs-covered CLI gap |
| `GET /v1/wallet/intents` | not yet exposed | docs-covered CLI gap |

The skipped parity tests in `internal/cli/parity_test.go` keep the documented gaps visible without breaking CI.
