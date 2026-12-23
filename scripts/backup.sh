#!/usr/bin/env bash
set -euo pipefail
umask 077

PROJECT_DIR="${SWAPMESH_PROJECT_DIR:-/opt/swapmesh}"
PROJECT_NAME="${SWAPMESH_PROJECT_NAME:-$(basename "$PROJECT_DIR")}"
BACKUP_DIR="${SWAPMESH_BACKUP_DIR:-/var/backups/swapmesh}"
RETENTION_DAYS="${SWAPMESH_RETENTION_DAYS:-14}"
VOLUME="${SWAPMESH_TRACKING_VOLUME:-${PROJECT_NAME}_swap-tracking}"
PREFIX="${SWAPMESH_BACKUP_PREFIX:-swapmesh-data}"
STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
ARCHIVE_NAME="${PREFIX}-${STAMP}.tgz"
ARCHIVE_PATH="${BACKUP_DIR}/${ARCHIVE_NAME}"

if ! docker volume inspect "$VOLUME" >/dev/null 2>&1; then
  echo "backup error: Docker volume not found: $VOLUME" >&2
  exit 1
fi

mkdir -p "$BACKUP_DIR"
chmod 700 "$BACKUP_DIR"

docker run --rm \
  -v "${VOLUME}:/data:ro" \
  -v "${BACKUP_DIR}:/backup" \
  alpine:3.21 \
  sh -c 'tar czf "/backup/$1" -C /data .' _ "$ARCHIVE_NAME"

chmod 600 "$ARCHIVE_PATH"

DRILL_DIR="$(mktemp -d)"
cleanup() {
  rm -rf "$DRILL_DIR"
}
trap cleanup EXIT

docker run --rm \
  -v "${BACKUP_DIR}:/backup:ro" \
  -v "${DRILL_DIR}:/restore" \
  alpine:3.21 \
  sh -c 'tar xzf "/backup/$1" -C /restore && find /restore -type f | grep -q .' _ "$ARCHIVE_NAME"

if [ "$RETENTION_DAYS" -gt 0 ]; then
  find "$BACKUP_DIR" -maxdepth 1 -type f -name "${PREFIX}-*.tgz" \
    -mtime "+${RETENTION_DAYS}" -delete
fi

ARCHIVE_SIZE="$(du -h "$ARCHIVE_PATH" | cut -f1)"
echo "swapmesh backup ok: ${ARCHIVE_PATH} (${ARCHIVE_SIZE}), restore drill ok"
