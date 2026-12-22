#!/usr/bin/env bash
# Prepare the PyTorch environment for Ruach Studio's 256 chain (the decoder it
# recommends for YuE2-RS-FTW-4.6B v2 on an NVIDIA card) on a GPU worker: Python
# 3.12 with the PyTorch build Ruach Studio 2.2.1 pins, and what the chain's kit
# and yue2_chain.py import. Sent by ssh_worker.py and run before each take; when
# the environment already matches it returns at once.
#
#   setup_yue2_chain.sh ENV
set -euo pipefail
ENV=${1:?environment dir}
PKGS=("torch==2.11.0+cu128" "numpy==2.3.5" "safetensors==0.7.0" "packaging==25.0" "soundfile==0.13.1")
log() { echo "setup_yue2_chain: $*" >&2; }
export PATH="$HOME/.local/bin:$PATH"
want="python3.12 ${PKGS[*]}"
if [[ -f "$ENV/.mib-ok" && "$(cat "$ENV/.mib-ok")" == "$want" ]]; then
	log "environment already in $ENV"
	exit 0
fi
command -v uv >/dev/null || { log "installing uv"; curl -LsSf https://astral.sh/uv/install.sh | sh >/dev/null; }
log "installing PyTorch for the 256 chain (a few minutes)"
t0=$(date +%s)
rm -rf "$ENV"
UV_PYTHON_PREFERENCE=only-managed uv venv -q --python 3.12 "$ENV"
VIRTUAL_ENV="$ENV" uv pip install -q --extra-index-url https://download.pytorch.org/whl/cu128 \
	--index-strategy unsafe-best-match "${PKGS[@]}" >&2
echo "$want" >"$ENV/.mib-ok"
log "environment ready in $(($(date +%s) - t0)) s"
