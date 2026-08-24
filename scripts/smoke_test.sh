#!/usr/bin/env bash
# smoke_test.sh — end-to-end smoke test for the semver dependency resolver.
#
# Starts the real server on port 8080, exercises the health check and the
# core publish/resolve/yank loop, then cleans up the process and temp data
# via a trap.
set -euo pipefail

PORT=8080
BASE="http://127.0.0.1:${PORT}"
WORKDIR="$(mktemp -d)"
DB_PATH="${WORKDIR}/resolver.db"
SERVER_PID=""

cleanup() {
  if [[ -n "${SERVER_PID}" ]] && kill -0 "${SERVER_PID}" 2>/dev/null; then
    kill "${SERVER_PID}" 2>/dev/null || true
    wait "${SERVER_PID}" 2>/dev/null || true
  fi
  rm -rf "${WORKDIR}"
}
trap cleanup EXIT

echo "==> building server binary"
go build -o "${WORKDIR}/resolver" ./cmd/server

echo "==> starting server (db=${DB_PATH})"
PORT="${PORT}" DB_PATH="${DB_PATH}" "${WORKDIR}/resolver" &
SERVER_PID=$!

# Wait for the server to become ready.
for _ in $(seq 1 50); do
  if curl -fsS "${BASE}/healthz" >/dev/null 2>&1; then
    break
  fi
  sleep 0.1
done

echo "==> health check"
health="$(curl -fsS "${BASE}/healthz")"
if [[ "${health}" != '{"status":"ok"}' ]]; then
  echo "unexpected health response: ${health}" >&2
  exit 1
fi
echo "    health = ${health}"

echo "==> publishing B 1.2.0"
curl -fsS -X POST "${BASE}/v1/packages/b/versions" \
  -H 'Content-Type: application/json' \
  -d '{"version":"1.2.0"}' >/dev/null

echo "==> publishing A 1.0.0 (depends on B ^1.0.0)"
curl -fsS -X POST "${BASE}/v1/packages/a/versions" \
  -H 'Content-Type: application/json' \
  -d '{"version":"1.0.0","dependencies":[{"package_name":"b","constraint":"^1.0.0"}]}' >/dev/null

echo "==> resolving A"
resolve="$(curl -fsS -X POST "${BASE}/v1/resolve" \
  -H 'Content-Type: application/json' \
  -d '{"package_name":"a","constraint":"^1.0.0"}')"
echo "    resolve = ${resolve}"
# The resolved tree must select b 1.2.0.
if ! echo "${resolve}" | grep -q '"package_name":"b"'; then
  echo "resolve did not include dependency b" >&2
  exit 1
fi
if ! echo "${resolve}" | grep -q '"version":"1.2.0"'; then
  echo "resolve did not select b 1.2.0" >&2
  exit 1
fi

echo "==> lockfile for A"
lockfile="$(curl -fsS -X POST "${BASE}/v1/lockfile" \
  -H 'Content-Type: application/json' \
  -d '{"package_name":"a","constraint":"^1.0.0"}')"
if ! echo "${lockfile}" | grep -q '"package_name":"b"'; then
  echo "lockfile did not include b" >&2
  exit 1
fi

echo "==> report for A"
report="$(curl -fsS -X POST "${BASE}/v1/report" \
  -H 'Content-Type: application/json' \
  -d '{"package_name":"a","constraint":"^1.0.0"}')"
if ! echo "${report}" | grep -q '"reason":"highest_stable"'; then
  echo "report did not include a highest_stable selection" >&2
  exit 1
fi

echo "==> batch resolve"
batch="$(curl -fsS -X POST "${BASE}/v1/batch" \
  -H 'Content-Type: application/json' \
  -d '{"roots":[{"package_name":"a","constraint":"^1.0.0"}]}')"
if ! echo "${batch}" | grep -q '"package_name":"b"'; then
  echo "batch resolve did not include b" >&2
  exit 1
fi

echo "==> search packages"
search="$(curl -fsS "${BASE}/v1/search/packages?query=a&page=1&per_page=10")"
if ! echo "${search}" | grep -q '"total":1'; then
  echo "search packages total != 1: ${search}" >&2
  exit 1
fi

echo "==> search versions"
searchv="$(curl -fsS "${BASE}/v1/search/versions?state=active&per_page=100")"
if ! echo "${searchv}" | grep -q '"total":2'; then
  echo "search versions total != 2: ${searchv}" >&2
  exit 1
fi

echo "==> yanking B 1.2.0"
curl -fsS -X POST "${BASE}/v1/packages/b/versions/1.2.0/yank" \
  -H 'Content-Type: application/json' \
  -d '{"actor":"smoke"}' >/dev/null

echo "==> resolving A again (expect no candidate for B)"
set +e
status="$(curl -sS -o /dev/null -w '%{http_code}' -X POST "${BASE}/v1/resolve" \
  -H 'Content-Type: application/json' \
  -d '{"package_name":"a","constraint":"^1.0.0"}')"
set -e
if [[ "${status}" != "409" ]]; then
  echo "expected 409 after yanking B, got ${status}" >&2
  exit 1
fi
echo "    resolve after yank returned 409 (constraint conflict) as expected"

echo "==> smoke test passed"
