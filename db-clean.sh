#!/usr/bin/env bash
set -euo pipefail

# Deletes videos older than 30 days.
#
# Runs from cron, which inherits none of the shell's environment, so the .env
# beside this script is where the credentials come from. Nothing here is
# committed: .env is gitignored.
REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
if [[ -f "$REPO/.env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "$REPO/.env"
  set +a
fi

: "${YOUTUBE_NOTIFICATIONS_DB_USER:?not set (see .env.example)}"
: "${YOUTUBE_NOTIFICATIONS_DB_PASSWORD:?not set (see .env.example)}"
: "${YOUTUBE_NOTIFICATIONS_DB_NAME:?not set (see .env.example)}"

# MYSQL_PWD rather than -p: an argument is visible to anyone who can run ps.
printf 'use %s;\ndelete from video where publishedAt < now() - interval 30 DAY;\n' "$YOUTUBE_NOTIFICATIONS_DB_NAME" \
  | MYSQL_PWD="$YOUTUBE_NOTIFICATIONS_DB_PASSWORD" mysql -u "$YOUTUBE_NOTIFICATIONS_DB_USER"
