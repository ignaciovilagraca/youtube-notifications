#!/usr/bin/env bash
set -euo pipefail

# Pulls the latest code and runs one search.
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

cd "$REPO"
# A stalled SSH connection to GitHub once hung git pull for hours, so ssh drops
# a silent connection within a minute and the search runs with the local code.
GIT_SSH_COMMAND="ssh -o ConnectTimeout=20 -o ServerAliveInterval=15 -o ServerAliveCountMax=3" \
  git pull || echo "git pull failed; running the local code"
go run main.go
