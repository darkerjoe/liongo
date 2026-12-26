#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
COMPOSE_FILE="$REPO_ROOT/docker-compose.ci.yml"
JOB="test"
SKIP_DOCKER=0
SKIP_COVERAGE=0
KEEP_SERVICES=0

usage() {
  cat <<'EOF'
Usage: ops/ci/ci-local.sh [--job test|race|sqlserver|integration|all]
                          [--skip-docker] [--skip-coverage] [--keep-services]
                          [--compose-file FILE]

Environment overrides:
  LIONGO_MYSQL_DSN
  LIONGO_POSTGRES_DSN
  LIONGO_SQLSERVER_DSN
  LIONGO_S3_ENDPOINT / LIONGO_S3_BUCKET / LIONGO_S3_ACCESS_KEY / LIONGO_S3_SECRET_KEY
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --job) JOB="${2:?missing job}"; shift 2 ;;
    --skip-docker) SKIP_DOCKER=1; shift ;;
    --skip-coverage) SKIP_COVERAGE=1; shift ;;
    --keep-services) KEEP_SERVICES=1; shift ;;
    --compose-file) COMPOSE_FILE="${2:?missing compose file}"; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "unknown argument: $1" >&2; usage; exit 2 ;;
  esac
done

case "$JOB" in
  test|race|sqlserver|integration|all) ;;
  *) echo "invalid job: $JOB" >&2; exit 2 ;;
esac

cd "$REPO_ROOT"
export GOWORK=off

run_go() {
  echo
  echo "> go $*"
  go "$@"
}

module_guard() {
  echo
  echo "> module coordinate guard"
  local module tag major
  module="$(go list -m)"
  echo "module=${module}"
  tag="$(git tag --points-at HEAD 2>/dev/null | sort -V | tail -1 || true)"
  if [[ "$tag" =~ ^v([0-9]+)\. ]]; then
    major="${BASH_REMATCH[1]}"
    if [[ "$major" -ge 2 && "$module" != */v"$major" ]]; then
      echo "tag $tag requires module path suffix /v$major" >&2
      exit 1
    fi
    if [[ "$major" -lt 2 && "$module" == */v* ]]; then
      echo "v0/v1 tag $tag must not use a /vN module path" >&2
      exit 1
    fi
  fi
  if [[ "$module" == */v* ]]; then
    if grep -R --include='*.go' -n 'github.com/darkerjoe/liongo/' . | grep -v "$module/"; then
      echo "import path does not match module path" >&2
      exit 1
    fi
  else
    if grep -R --include='*.go' -n 'github.com/darkerjoe/liongo/v' .; then
      echo "unexpected /vN import on v0/v1 module path" >&2
      exit 1
    fi
  fi
}

external_smoke() {
  echo
  echo "> external module smoke"
  local tmp
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' RETURN
  (
    cd "$tmp"
    export GOWORK=off
    go mod init smoke >/dev/null
    go mod edit -require=github.com/darkerjoe/liongo@v0.40.2
    go mod edit "-replace=github.com/darkerjoe/liongo=$REPO_ROOT"
    cat > main.go <<'EOF'
package main

import (
    "github.com/darkerjoe/liongo"
    "github.com/darkerjoe/liongo/core"
)

func main() {
    _ = liongo.Options{}
    _ = core.Reply{}
}
EOF
    go mod tidy
    go build ./...
  )
}

coverage_gate() {
  if [[ "$SKIP_COVERAGE" == "1" ]]; then
    echo
    echo "> coverage gate skipped"
    return
  fi
  echo
  echo "> coverage gate"
  local pkgs total
  pkgs="$(go list ./... | grep -v '/dev/examples/' | grep -v '/dev/bench' | grep -v '/cmd/')"
  rm -f coverage.out
  # shellcheck disable=SC2086
  # shellcheck disable=SC2086
  go test $pkgs -coverprofile coverage.out -count=1 -timeout 300s
  total="$(go tool cover -func=coverage.out | awk '/^total:/ {gsub("%", "", $3); print $3}')"
  if [[ -z "$total" ]]; then
    echo "coverage total not found" >&2
    exit 1
  fi
  echo "total coverage: ${total}%"
  awk -v total="$total" 'BEGIN {exit !(total < 60)}' && {
    echo "coverage ${total}% is below 60%" >&2
    exit 1
  }
  rm -f coverage.out
}

gofmt_check() {
  echo
  echo "> gofmt check"
  local files
  files="$(gofmt -l .)"
  if [[ -n "$files" ]]; then
    echo "$files" >&2
    exit 1
  fi
}

test_job() {
  run_go mod download
  module_guard
  run_go build ./...
  run_go vet ./...
  run_go test ./... -count=1 -timeout 300s
  external_smoke
  coverage_gate
  gofmt_check
}

race_job() {
  export CGO_ENABLED=1
  run_go test -race . ./core/... ./ddd/... ./internal/... ./mvc/... ./orm/... -count=1 -timeout 600s
}

sqlserver_job() {
  run_go test ./internal/db/sqlserver ./internal/authz/mysql -count=1 -timeout 300s
}

integration_job() {
  run_go test ./internal/filesystem/s3 -count=1 -timeout 300s
}

services_for_job() {
  case "$JOB" in
    test|race) echo "mysql postgres" ;;
    sqlserver) echo "sqlserver" ;;
    integration) echo "minio" ;;
    all) echo "mysql postgres sqlserver minio" ;;
  esac
}

docker_compose() {
  docker compose -f "$COMPOSE_FILE" "$@"
}

started=0
cleanup() {
  if [[ "$started" == "1" && "$KEEP_SERVICES" == "0" ]]; then
    echo
    echo "Stopping CI services..."
    docker_compose down || true
  fi
}
trap cleanup EXIT

if [[ "$SKIP_DOCKER" == "0" ]]; then
  if ! command -v docker >/dev/null 2>&1; then
    echo "docker is not available; use --skip-docker with existing services and DSNs" >&2
    exit 1
  fi
  services="$(services_for_job)"
  echo "Starting CI services: ${services}"
  # shellcheck disable=SC2086
  docker_compose up -d --wait $services
  started=1

  case " $services " in
    *" mysql "*) export LIONGO_MYSQL_DSN="${LIONGO_MYSQL_DSN:-root@tcp(127.0.0.1:13306)/godevelop?charset=utf8mb4&parseTime=true&loc=UTC}" ;;
  esac
  case " $services " in
    *" postgres "*) export LIONGO_POSTGRES_DSN="${LIONGO_POSTGRES_DSN:-postgres://postgres:postgres@127.0.0.1:15432/postgres?sslmode=disable}" ;;
  esac
  case " $services " in
    *" sqlserver "*) export LIONGO_SQLSERVER_DSN="${LIONGO_SQLSERVER_DSN:-sqlserver://sa:Liongo%21Passw0rd2026@127.0.0.1:11433?database=master&encrypt=disable}" ;;
  esac
  case " $services " in
    *" minio "*)
      export LIONGO_S3_ENDPOINT="${LIONGO_S3_ENDPOINT:-http://127.0.0.1:19000}"
      export LIONGO_S3_BUCKET="${LIONGO_S3_BUCKET:-liongo-test}"
      export LIONGO_S3_ACCESS_KEY="${LIONGO_S3_ACCESS_KEY:-minio}"
      export LIONGO_S3_SECRET_KEY="${LIONGO_S3_SECRET_KEY:-minio123}"
      ready=0
      for _ in $(seq 1 60); do
        if curl -fsS http://127.0.0.1:19000/minio/health/live >/dev/null 2>&1; then
          ready=1
          break
        fi
        sleep 1
      done
      if [[ "$ready" != "1" ]]; then
        docker_compose logs minio
        echo "MinIO did not become ready" >&2
        exit 1
      fi
      ;;
  esac
else
  echo "Docker startup skipped; using existing service environment/DSNs."
fi

case "$JOB" in
  test) test_job ;;
  race) race_job ;;
  sqlserver) sqlserver_job ;;
  integration) integration_job ;;
  all)
    test_job
    race_job
    sqlserver_job
    integration_job
    ;;
esac

echo
echo "Local CI job '$JOB' passed."
