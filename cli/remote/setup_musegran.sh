#!/usr/bin/env bash
# Prepare MuseGran on an NVIDIA GPU worker: Xiaomi's repository at a pinned
# commit and a Python 3.11 environment with the packages it asks for, resolved as
# of a fixed date. Sent by ssh_worker.py and run before each take, ahead of the
# weights (45 GB); when everything is in place it returns at once.
#
#   setup_musegran.sh COMMIT DATE SRC ENV
#
# It refuses a GPU MuseGran cannot use, before anything big is downloaded: the
# planner (Qwen3-14B at BF16) needs about 30 GB, and the repository wants PyTorch
# below 2.6, whose builds do not know Blackwell cards (RTX 50, RTX PRO).
set -euo pipefail
COMMIT=${1:?commit}
DATE=${2:?date}
SRC=${3:?source dir}
ENV=${4:?environment dir}
MIN_MIB=36000
log() { echo "setup_musegran: $*" >&2; }
export PATH="$HOME/.local/bin:$PATH"
want="musegran $COMMIT packages as of $DATE"
if [[ -f "$ENV/.mib-ok" && "$(cat "$ENV/.mib-ok")" == "$want" ]]; then
	log "environment already in $ENV"
	exit 0
fi
mib=$(nvidia-smi --query-gpu=memory.total --format=csv,noheader,nounits | head -1 | tr -d ' ')
if ((mib < MIN_MIB)); then
	log "this GPU has $mib MiB; MuseGran with its planner needs a card with 40 GB or more"
	exit 1
fi
command -v uv >/dev/null || { log "installing uv"; curl -LsSf https://astral.sh/uv/install.sh | sh >/dev/null; }
t0=$(date +%s)
rm -rf "$SRC" "$ENV"
mkdir -p "$SRC"
log "fetching xiaomi-research/musegran@${COMMIT:0:8}"
curl -fsSL --retry 5 "https://codeload.github.com/xiaomi-research/musegran/tar.gz/$COMMIT" | tar xz -C "$SRC" --strip-components 1
log "installing its packages (a few minutes)"
UV_PYTHON_PREFERENCE=only-managed uv venv -q --python 3.11 "$ENV"
VIRTUAL_ENV="$ENV" uv pip install -q --exclude-newer "$DATE" "$SRC" "setuptools<81" >&2  # CLIP, which k-diffusion imports, still needs pkg_resources
log "checking the packages and that PyTorch can use this GPU"
"$ENV/bin/python" -c "import musegran.inference.generation, musegran.models.diffusion" >&2
"$ENV/bin/python" - >&2 <<'PY' || { log "PyTorch below 2.6 cannot use this GPU: rent an Ampere, Ada or Hopper card (A100, A6000, RTX 6000 Ada, L40S, H100)"; exit 1; }
import torch
x = torch.randn(64, 64, device="cuda")
assert torch.isfinite(x @ x).all()
print("setup_musegran: PyTorch", torch.__version__, "on", torch.cuda.get_device_name(0))
PY
echo "$want" >"$ENV/.mib-ok"
log "environment ready in $(($(date +%s) - t0)) s"
