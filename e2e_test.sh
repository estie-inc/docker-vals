#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

if ! docker vals docker-cli-plugin-metadata >/dev/null 2>&1; then
  echo "docker-vals plugin not installed. Run 'make install' first."
  exit 1
fi

TESTDIR=$(mktemp -d)
trap 'cd / && docker compose -f "$TESTDIR/compose.yaml" down 2>/dev/null; rm -rf "$TESTDIR"' EXIT

cat > "$TESTDIR/compose.yaml" <<'YAML'
services:
  secrets:
    provider:
      type: vals
      options:
        env:
          - "INJECTED_A=ref+echo://value-a"
          - "INJECTED_B=ref+echo://value-b"
          - "PLAIN_VAR=no-ref-plain"
          - "HAS_EQUALS=ref+echo://key=value=pair"

  app:
    image: registry.k8s.io/e2e-test-images/busybox:1.38.0-1
    depends_on:
      - secrets
    command: env
YAML

echo "=== Running docker compose up ==="
OUTPUT=$(cd "$TESTDIR" && docker compose up --abort-on-container-exit 2>&1)

FAIL=0
assert_env() {
  local key=$1 value=$2
  if echo "$OUTPUT" | grep -q "${key}=${value}"; then
    echo "[PASS] $key=$value"
  else
    echo "[FAIL] $key=$value not found in container env"
    FAIL=1
  fi
}

assert_absent() {
  local pattern=$1
  if echo "$OUTPUT" | grep -q "$pattern"; then
    echo "[FAIL] unexpected pattern found: $pattern"
    FAIL=1
  else
    echo "[PASS] $pattern correctly absent"
  fi
}

echo
echo "=== Assertions ==="

assert_env "INJECTED_A" "value-a"
assert_env "INJECTED_B" "value-b"
assert_env "PLAIN_VAR" "no-ref-plain"
assert_env "HAS_EQUALS" "key=value=pair"

assert_absent "SECRETS_INJECTED_A"
assert_absent "SECRETS_PLAIN_VAR"

echo
if [ "$FAIL" -ne 0 ]; then
  echo "=== E2E FAILED ==="
  echo "Full output:"
  echo "$OUTPUT"
  exit 1
fi
echo "=== E2E PASSED ==="
