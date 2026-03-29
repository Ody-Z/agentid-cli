#!/usr/bin/env bash
set -euo pipefail

SOURCE_REPO="${1:-${AGENTID_REPO_PATH:-/Users/odyzhou/Desktop/AgentID}}"
SOURCE_SPEC="${SOURCE_REPO}/docs-site/public/openapi.json"
TARGET_SPEC="$(cd "$(dirname "$0")/.." && pwd)/api/public/openapi.json"

if [[ ! -f "${SOURCE_SPEC}" ]]; then
  echo "source OpenAPI spec not found: ${SOURCE_SPEC}" >&2
  exit 1
fi

cp "${SOURCE_SPEC}" "${TARGET_SPEC}"
echo "synced ${TARGET_SPEC} from ${SOURCE_SPEC}"
