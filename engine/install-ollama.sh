#!/usr/bin/env bash
set -euo pipefail

# aizen engine setup — idempotent. Installs ollama if missing, pulls the model ladder.
MINIMAL="${AIZEN_MINIMAL:-0}"

if ! command -v ollama >/dev/null 2>&1; then
  echo "==> installing ollama (MIT) ..."
  curl -fsSL https://ollama.com/install.sh | sh
else
  echo "==> ollama already present: $(command -v ollama)"
fi

pull() {
  local m="$1"
  if ollama list 2>/dev/null | awk '{print $1}' | grep -qx "$m"; then
    echo "==> $m already pulled, skipping"
  else
    echo "==> pulling $m"
    ollama pull "$m"
  fi
}

pull nomic-embed-text
pull qwen2.5-coder:7b
if [ "$MINIMAL" != "1" ]; then
  pull qwen2.5-coder:14b
  pull qwen2.5:32b
fi
echo "==> done"
echo "==> upgrade models (optional, pull on demand): qwen3.6-coder, gemma4, glm4-flash"
echo "==> see: aizen engine list"
