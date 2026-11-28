#!/usr/bin/env bash
# Regenerate the terminal recordings in docs/assets/ from media/*.tape,
# with the farmfa built from this checkout. Entry point: `make media`.
# Needs go, vhs, tmux and ssh-keygen: the Nix dev shell has them.
set -euo pipefail

cd "$(dirname "$0")/.."
for tool in go vhs tmux ssh-keygen; do
  command -v "$tool" >/dev/null || { echo "missing: $tool" >&2; exit 1; }
done

bin=$(mktemp -d)
# The tapes leave their oracle and tmux running when they fail halfway.
cleanup() {
  tmux -L farmfa-demo kill-server 2>/dev/null || true
  pkill -f 'farmfa server --bind-address 127.0.0.1:18089' || true
  rm -rf /tmp/farmfa-demo.*
}
trap 'cleanup; rm -rf "$bin"' EXIT

go build -o "$bin/farmfa" .
export PATH="$bin:$PATH"

tapes=("$@")
[ $# -gt 0 ] || tapes=(media/*.tape)
for tape in "${tapes[@]}"; do
  echo "vhs: $tape"
  vhs "$tape"
  cleanup
done
ls -lh docs/assets/*.gif
