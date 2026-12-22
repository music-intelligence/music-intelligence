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
# Sync checks benchmark/ against .data/catalog.json: bring that copy up to the database first,
# or a system whose model was added to the catalog since the last deploy is refused.
echo "· catalog"; bun cli/src/main.ts catalog pull
echo "· sync"; bun cli/src/main.ts sync
# The web app is built into a folder of its own while the running site keeps serving the
# last one; build/ is a link that moves to the new folder only when it is complete. The
# last release's hashed files are copied in, so pages opened before this deploy can still
# load the next part of the app. The three newest releases are kept.
echo "· web"
RELEASE="releases/$(date -u +%Y%m%d-%H%M%S)-$(git rev-parse --short HEAD)"
(
  cd web
  pnpm install --frozen-lockfile
  mkdir -p releases
  WEB_BUILD_OUT="$RELEASE" pnpm build >/dev/null
  if [ -d build/client/_app/immutable ]; then
    cp -Rn build/client/_app/immutable/. "$RELEASE/client/_app/immutable/"
  fi
  # The first time, build/ is still a plain folder: keep it as a release.
  if [ -d build ] && [ ! -L build ]; then mv build "releases/00000000-000000-before"; fi
  ln -sfn "$RELEASE" build.next && mv -T build.next build
  ls -1d releases/*/ | head -n -3 | xargs -r rm -rf
)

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
# One at a time, each back before the next stops. While one restarts (about a second),
# Caddy holds its requests and retries (lb_try_duration), so visitors see no error.
wait_up() { for _ in $(seq 1 50); do curl -fsS -o /dev/null "$1" && return 0; sleep 0.2; done; echo "$2 did not come back"; return 1; }
systemctl --user restart mib-api
wait_up "http://${LISTEN}/api/health" mib-api
systemctl --user restart mib-web
wait_up "http://${HOST}:${PORT}/" mib-web
systemctl --user --no-pager --lines=0 status mib-api mib-web | grep -E "●|Active:"
systemctl --user list-timers mib-backup.timer --no-pager | sed -n 2p | awk '{print "next backup:", $1, $2, $3, $4}'
curl -fsS "http://${LISTEN}/api/health" >/dev/null && echo "api ok"
curl -fsS -o /dev/null "http://${HOST}:${PORT}/" && echo "web ok"
