#!/usr/bin/env bash
set -euo pipefail

COMPOSE_DIR="$(cd "$(dirname "$0")" && pwd)"
BASE_URL="http://localhost:3456"
USERNAME="vkjtest"
PASSWORD="TestPassword123!"
EMAIL="vkjtest@test.local"

cleanup() {
  podman compose -f "$COMPOSE_DIR/docker-compose.yml" down -v
}

if [ "$#" -gt 0 ]; then
  trap cleanup EXIT
fi

echo "Starting Vikunja 2.8.0 test instance..."
podman compose -f "$COMPOSE_DIR/docker-compose.yml" up -d

echo "Waiting for Vikunja to become healthy..."
RETRIES=30
until curl -sf "$BASE_URL/api/v1/info" >/dev/null 2>&1; do
  RETRIES=$((RETRIES - 1))
  if [ "$RETRIES" -le 0 ]; then
    echo "ERROR: Vikunja did not become healthy in time." >&2
    exit 1
  fi
  sleep 2
done

REGISTER_HTTP_CODE="$(curl -s -o /dev/null -w "%{http_code}" \
  -X POST "$BASE_URL/api/v1/register" \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"$USERNAME\",\"password\":\"$PASSWORD\",\"email\":\"$EMAIL\"}")"

if [ "$REGISTER_HTTP_CODE" != "200" ] && [ "$REGISTER_HTTP_CODE" != "400" ]; then
  echo "ERROR: Unexpected register response: HTTP $REGISTER_HTTP_CODE" >&2
  exit 1
fi

LOGIN_RESPONSE="$(curl -sf \
  -X POST "$BASE_URL/api/v1/login" \
  -H "Content-Type: application/json" \
  -d "{\"long_token\":true,\"password\":\"$PASSWORD\",\"username\":\"$USERNAME\"}")"
JWT="$(printf '%s' "$LOGIN_RESPONSE" | jq -er '.token')"

if [ -z "$JWT" ]; then
  echo "ERROR: Login response did not contain a token." >&2
  exit 1
fi

echo "Vikunja test environment is ready at $BASE_URL."

if [ "$#" -gt 0 ]; then
  if env VIKUNJA_TEST_URL="$BASE_URL" VIKUNJA_TEST_TOKEN="$JWT" "$@"; then
    TEST_STATUS=0
  else
    TEST_STATUS=$?
  fi
  exit "$TEST_STATUS"
fi

echo "Run 'make test-integration' to execute integration and e2e suites with an ephemeral JWT."
