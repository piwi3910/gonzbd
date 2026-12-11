#!/usr/bin/env bash
# Smoke test for deploy/docker-compose.yml: bring the stack up from the image,
# wait until it is ready, hit the UI, take an online backup the documented way,
# restart, stop gracefully, then tear everything down.
#
#   docker build -t gonzbd:local . && deploy/compose-smoke.sh
#
# Environment: GONZBD_IMAGE (default gonzbd:local), GONZBD_PORT (default: the
# first free port from 38080).
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
export GONZBD_IMAGE=${GONZBD_IMAGE:-gonzbd:local}
port_free() { ! (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null; }
if [ -z "${GONZBD_PORT:-}" ]; then
	GONZBD_PORT=38080
	until port_free "$GONZBD_PORT"; do GONZBD_PORT=$((GONZBD_PORT + 1)); done
fi
export GONZBD_PORT
project=gonzbd-smoke-$$
dc() { docker compose -p "$project" -f "$here/docker-compose.yml" "$@"; }
base=http://127.0.0.1:$GONZBD_PORT
pass='smoke-test-password'
setup_body="{\"username\":\"admin\",\"password\":\"$pass\"}"

cleanup() {
	status=$?
	if [ "$status" -ne 0 ]; then
		echo "--- smoke test FAILED (exit $status); container state and logs follow" >&2
		dc ps -a >&2 || true
		dc logs --no-color --tail 80 >&2 || true
	fi
	dc down -v --remove-orphans >/dev/null 2>&1 || true
	exit "$status"
}
trap cleanup EXIT

step() { echo "==> $*"; }
fail() {
	echo "FAIL: $*" >&2
	exit 1
}
code() { curl -s -o /dev/null -w '%{http_code}' "$@"; }
setup() { code -X POST "$base/api/v1/auth/setup" -H "Origin: $base" -H 'Content-Type: application/json' -d "$setup_body"; }

wait_ready() {
	for _ in $(seq 1 60); do
		[ "$(code "$base/healthz/ready")" = 200 ] && return 0
		sleep 1
	done
	fail "$base/healthz/ready did not return 200 within 60s"
}

step "up (image $GONZBD_IMAGE, port $GONZBD_PORT)"
dc up -d --wait --wait-timeout 90

step "health endpoints"
[ "$(code "$base/healthz/live")" = 200 ] || fail "live is not 200"
[ "$(code "$base/healthz/startup")" = 200 ] || fail "startup is not 200"
wait_ready
curl -fsS "$base/healthz/ready"
echo

step "web UI"
html=$(curl -fsS "$base/")
case $html in
*'<div id="root"'*) ;;
*) fail "GET / did not return the UI shell" ;;
esac

step "container hardening"
cid=$(dc ps -q gonzbd)
[ "$(docker inspect -f '{{.HostConfig.ReadonlyRootfs}}' "$cid")" = true ] || fail "root filesystem is not read-only"
[ "$(docker inspect -f '{{.Config.User}}' "$cid")" = 65532:65532 ] || fail "not running as 65532:65532"

step "create the admin account and take an online backup"
[ "$(setup)" = 200 ] || fail "first-run setup failed"
dc exec -T -e GONZBD_BACKUP_PASSWORD="$pass" gonzbd \
	/usr/local/bin/gonzbd backup -url http://127.0.0.1:8080 -o /config/smoke-backup.tar.gz
tmp=$(mktemp -d)
dc cp gonzbd:/config/smoke-backup.tar.gz "$tmp/b.tar.gz"
tar -tzf "$tmp/b.tar.gz" | sort | tr '\n' ' ' | grep -q 'gonzbd.db manifest.json' || fail "backup archive lacks gonzbd.db and manifest.json"
rm -rf "$tmp"

step "restart keeps state and becomes ready again"
dc restart gonzbd
wait_ready
[ "$(setup)" = 409 ] || fail "admin account was lost across a restart"

step "graceful stop"
dc stop gonzbd
[ "$(docker inspect -f '{{.State.ExitCode}}' "$cid")" = 0 ] || fail "gonzbd did not exit 0 on SIGTERM"

step "down"
dc down -v --remove-orphans
trap - EXIT
echo "compose smoke test passed"
