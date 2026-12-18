#!/usr/bin/env bash
# Deploy the latest main on the server (run as the app user, or `./mib deploy`
# from a development machine): pull, build, migrate, sync declarations, and
# (re)start the systemd user services mib-api (which also rates votes) and mib-web.
set -euo pipefail
APP=$(cd "$(dirname "$0")/../.." && pwd)
REPO="$APP/repo"
# A Bun matching development lives in the app folder (tools/bun), so the shared one is left alone.
export PATH="$APP/tools/bun/bin:/usr/local/go/bin:$HOME/.bun/bin:$PATH"
export XDG_RUNTIME_DIR="${XDG_RUNTIME_DIR:-/run/user/$(id -u)}"
[ -f "$APP/mib.env" ] || { echo "missing $APP/mib.env: run deploy/server-setup.sh with sudo first"; exit 1; }

cd "$REPO"
git fetch --quiet origin main
BEFORE=$(git hash-object deploy/deploy.sh)
git reset --quiet --hard origin/main
# Bash goes on reading the copy of this script it opened, so if the pull changed it,
# start again with the new one (once: the second run finds nothing to pull).
if [ "$(git hash-object deploy/deploy.sh)" != "$BEFORE" ] && [ -z "${MIB_DEPLOY_AGAIN:-}" ]; then
  echo "deploy.sh changed: running the new one"
  MIB_DEPLOY_AGAIN=1 exec bash "$REPO/deploy/deploy.sh"
fi
echo "main at $(git log --oneline -1)"

set -a; . "$APP/mib.env"; set +a
echo "· api"; (cd api && go build -o "$APP/bin/mib-api" ./cmd/api && go build -o "$APP/bin/mib-migrate" ./cmd/migrate)
echo "· migrate"; "$APP/bin/mib-migrate" -dir db/migrations
echo "· cli"; (cd cli && bun install --frozen-lockfile)
echo "· sync"; bun cli/src/main.ts sync
echo "· web"; (cd web && pnpm install --frozen-lockfile && pnpm build >/dev/null)

UNITS="$HOME/.config/systemd/user"
mkdir -p "$UNITS"
for f in deploy/systemd/*.service deploy/systemd/*.timer; do
  sed "s#@APP@#$APP#g; s#@BUN@#$(command -v bun)#g" "$f" > "$UNITS/$(basename "$f")"
done
# The separate Bun worker is gone: the API rates votes itself since v0.20.
if [ -f "$UNITS/mib-worker.service" ]; then
  systemctl --user disable --now --quiet mib-worker || true
  rm -f "$UNITS/mib-worker.service"
fi
systemctl --user daemon-reload
systemctl --user enable --quiet mib-api mib-web
# The daily database backup (deploy/backup.sh).
systemctl --user enable --now --quiet mib-backup.timer
systemctl --user restart mib-api mib-web
sleep 2
systemctl --user --no-pager --lines=0 status mib-api mib-web | grep -E "●|Active:"
systemctl --user list-timers mib-backup.timer --no-pager | sed -n 2p | awk '{print "next backup:", $1, $2, $3, $4}'
curl -fsS "http://${LISTEN}/api/health" >/dev/null && echo "api ok"
curl -fsS -o /dev/null "http://${HOST}:${PORT}/" && echo "web ok"
