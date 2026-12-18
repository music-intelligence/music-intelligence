#!/usr/bin/env bash
# Database backups, compressed with zstd. The systemd timer mib-backup runs this daily;
# `./mib backup` runs it on the server now, `./mib backup list` lists, `./mib backup pull`
# copies the newest to this machine.
#   backup.sh            dump the database to $BACKUP_DIR/mib-<UTC time>.dump.zst, then prune
#   backup.sh list       list the backups, newest first
#   backup.sh restore F  restore F into $DATABASE_URL (asks first; replaces what is there)
# Settings, from <app>/mib.env when it exists, else the environment:
#   DATABASE_URL, BACKUP_DIR (default <app>/data/backups), BACKUP_KEEP_DAYS (default 14),
#   BACKUP_ZSTD_LEVEL (default 19).
# A dump is pg_dump's custom format (so pg_restore can restore one table) with its own
# compression off, then zstd at a high level with long-distance matching, which beats
# pg_dump's built-in compression. Restore by hand:
#   zstd -dc mib-….dump.zst | pg_restore --clean --if-exists --no-owner -d "$DATABASE_URL"
set -euo pipefail
APP=$(cd "$(dirname "$0")/../.." && pwd)
if [ -f "$APP/mib.env" ]; then set -a; . "$APP/mib.env"; set +a; fi
: "${DATABASE_URL:?DATABASE_URL is not set}"
DIR=${BACKUP_DIR:-$APP/data/backups}
KEEP=${BACKUP_KEEP_DAYS:-14}
LEVEL=${BACKUP_ZSTD_LEVEL:-19}
mkdir -p "$DIR"; chmod 700 "$DIR"

case "${1:-}" in
list)
  ls -1t "$DIR"/mib-*.dump.zst 2>/dev/null | while read -r f; do
    printf '%s  %s\n' "$(du -h "$f" | cut -f1)" "$(basename "$f")"; done
  exit ;;
restore)
  F=${2:?which backup? (backup.sh list)}; [ -f "$F" ] || F="$DIR/$F"; [ -f "$F" ] || { echo "no backup $2"; exit 1; }
  zstd -tq "$F"
  read -r -p "Replace the database at ${DATABASE_URL%%\?*} with $(basename "$F")? Type yes: " ok
  [ "$ok" = yes ] || { echo "not restored"; exit 1; }
  zstd -dc "$F" | pg_restore --clean --if-exists --no-owner --single-transaction -d "$DATABASE_URL"
  echo "restored $(basename "$F")"; exit ;;
"") ;;
*) echo "usage: backup.sh [list | restore <file>]"; exit 2 ;;
esac

NAME="mib-$(date -u +%Y-%m-%dT%H%MZ).dump.zst"
TMP="$DIR/.$NAME.part"
trap 'rm -f "$TMP"' EXIT
START=$(date +%s)
pg_dump -Fc -Z0 --no-owner -d "$DATABASE_URL" | zstd -q -"$LEVEL" -T0 --long=27 -o "$TMP"
zstd -tq --long=27 "$TMP"
chmod 600 "$TMP"; mv "$TMP" "$DIR/$NAME"; trap - EXIT
echo "backup $NAME: $(du -h "$DIR/$NAME" | cut -f1) in $(( $(date +%s) - START ))s"

# Keep $KEEP days, but never fewer than the newest 3.
ls -1t "$DIR"/mib-*.dump.zst | tail -n +4 | while read -r f; do
  if [ -n "$(find "$f" -mtime +"$KEEP")" ]; then rm -f "$f"; echo "pruned $(basename "$f")"; fi
done
