#!/usr/bin/env bash
set -euo pipefail

COMPOSE_DIR="$(cd "$(dirname "$0")" && pwd)"
BASE_URL="http://localhost:3456"
USERNAME="vkjtest"
PASSWORD="TestPassword123!"
EMAIL="vkjtest@test.local"

echo "Starting Vikunja test instance..."
podman-compose -f "$COMPOSE_DIR/docker-compose.yml" up -d

echo "Waiting for Vikunja to become healthy..."
RETRIES=30
until curl -sf "$BASE_URL/api/v1/info" > /dev/null 2>&1; do
  RETRIES=$((RETRIES - 1))
  if [ "$RETRIES" -le 0 ]; then
    echo "ERROR: Vikunja did not become healthy in time."
    exit 1
  fi
  sleep 2
done
echo "Vikunja is healthy."

# Register test user (idempotent — 400 means user already exists)
echo "Registering test user..."
REGISTER_HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" \
  -X POST "$BASE_URL/api/v1/register" \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"$USERNAME\",\"password\":\"$PASSWORD\",\"email\":\"$EMAIL\"}")

if [ "$REGISTER_HTTP_CODE" = "200" ]; then
  echo "User registered successfully."
elif [ "$REGISTER_HTTP_CODE" = "400" ]; then
  echo "User already exists, proceeding."
else
  echo "ERROR: Unexpected register response: HTTP $REGISTER_HTTP_CODE"
  exit 1
fi

# Login to get JWT
echo "Logging in..."
LOGIN_RESPONSE=$(curl -sf \
  -X POST "$BASE_URL/api/v1/login" \
  -H "Content-Type: application/json" \
  -d "{\"long_token\":true,\"password\":\"$PASSWORD\",\"username\":\"$USERNAME\"}")

JWT=$(echo "$LOGIN_RESPONSE" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)

if [ -z "$JWT" ]; then
  echo "ERROR: Failed to extract JWT from login response."
  echo "Response: $LOGIN_RESPONSE"
  exit 1
fi
echo "Login successful."

# Create an API token with full permissions
echo "Creating API token..."
TOKEN_RESPONSE=$(curl -sf \
  -X PUT "$BASE_URL/api/v1/tokens" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $JWT" \
  -d '{
    "title": "vkj-test-token",
    "permissions": {
      "projects": ["read_write"],
      "tasks": ["read_write"],
      "teams": ["read_write"],
      "labels": ["read_write"]
    }
  }')

API_TOKEN=$(echo "$TOKEN_RESPONSE" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)

if [ -z "$API_TOKEN" ]; then
  echo "ERROR: Failed to extract API token."
  echo "Response: $TOKEN_RESPONSE"
  exit 1
fi

echo ""
echo "=== Test Environment Ready ==="
echo "VIKUNJA_TEST_URL=$BASE_URL"
echo "VIKUNJA_TEST_TOKEN=$API_TOKEN"
echo ""
echo "To use in your shell:"
echo "  export VIKUNJA_TEST_URL=$BASE_URL"
echo "  export VIKUNJA_TEST_TOKEN=$API_TOKEN"

export VIKUNJA_TEST_URL="$BASE_URL"
export VIKUNJA_TEST_TOKEN="$API_TOKEN"
