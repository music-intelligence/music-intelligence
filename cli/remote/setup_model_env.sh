#!/usr/bin/env bash
# Prepare a PyTorch model's own code on an NVIDIA GPU worker: its repository at a
# pinned commit and a Python environment with the packages it asks for, as of a
# fixed date. Sent by ssh_worker.py and run before each take, ahead of the
# weights; when everything is in place it returns at once.
#
#   setup_model_env.sh MODEL COMMIT DATE SRC ENV
#
# MODEL is one of the cases below: ace-step, tangoflux, moss-soundeffect, levo,
# diffrhythm2. A card the model cannot use is refused before anything downloads:
# too little memory, or a Blackwell card (RTX 50, RTX PRO) where the model pins a
# PyTorch older than those cards.
set -euo pipefail
MODEL=${1:?model}
COMMIT=${2:?commit}
DATE=${3:?date}
SRC=${4:?source dir}
ENV=${5:?environment dir}
log() { echo "setup_model_env: $*" >&2; }
export PATH="$HOME/.local/bin:$PATH" DEBIAN_FRONTEND=noninteractive

blackwell=yes min_mib=0 apt=() python=3.11
case "$MODEL" in
ace-step) repo=ACE-Music/ACE-Step-1.5 min_mib=20000 ;; # below 20 GB its code moves models to the CPU and back
tangoflux) repo=declare-lab/TangoFlux blackwell=no ;;     # PyTorch 2.4
moss-soundeffect) repo=OpenMOSS/MOSS-TTS python=3.12 ;;
levo) repo=levo-demo/LeVo python=3.10 blackwell=no min_mib=22000 ;; # PyTorch 2.6; 22 GB is the maker's figure
diffrhythm2) repo=ASLP-lab/DiffRhythm2 apt=(espeak-ng cmake) ;;
*) log "unknown model $MODEL"; exit 1 ;;
esac

want="$MODEL $COMMIT packages as of $DATE"
if [[ -f "$ENV/.mib-ok" && "$(cat "$ENV/.mib-ok")" == "$want" ]]; then
	log "environment already in $ENV"
	exit 0
fi

IFS=, read -r mib cap < <(nvidia-smi --query-gpu=memory.total,compute_cap --format=csv,noheader,nounits | head -1 | tr -d ' ')
if ((mib < min_mib)); then
	log "this GPU has $mib MiB; $MODEL needs a 24 GB card"
	exit 1
fi
if [[ $blackwell == no ]] && ((${cap%%.*} >= 10)); then
	log "$MODEL pins a PyTorch that does not know this card (compute capability $cap): rent an Ampere, Ada or Hopper one (RTX 3090, 4090, A5000, A6000, L40S)"
	exit 1
fi

t0=$(date +%s)
command -v g++ >/dev/null || apt+=(build-essential) # some packages come as source only
if ((${#apt[@]})); then
	log "installing ${apt[*]}"
	apt-get update -qq >&2
	apt-get install -y -qq --no-install-recommends "${apt[@]}" >&2
fi
command -v uv >/dev/null || { log "installing uv"; curl -LsSf https://astral.sh/uv/install.sh | sh >/dev/null; }
rm -rf "$SRC" "$ENV"
mkdir -p "$SRC"
log "fetching $repo@${COMMIT:0:8}"
curl -fsSL --retry 5 "https://codeload.github.com/$repo/tar.gz/$COMMIT" | tar xz -C "$SRC" --strip-components 1

log "installing its packages (a few minutes)"
export UV_PYTHON_PREFERENCE=only-managed VIRTUAL_ENV="$ENV"
CU128=(--extra-index-url https://download.pytorch.org/whl/cu128 --index-strategy unsafe-best-match)
OLD_TOOLS="setuptools<81" # later ones no longer have pkg_resources, which some packages import
pip() { uv pip install -q --exclude-newer "$DATE" "$@" >&2; }
uv venv -q --python "$python" "$ENV"
check="" path="" # path: where the check runs, for code that is not an installed package
case "$MODEL" in
ace-step) # its own lock file; DATE is only a label
	UV_PROJECT_ENVIRONMENT="$ENV" uv sync -q --locked --no-dev --python "$python" --project "$SRC" >&2
	check="import acestep.handler, acestep.llm_inference, acestep.inference, nanovllm"
	;;
tangoflux)
	pip "$SRC" soundfile "numba>=0.60" "$OLD_TOOLS"
	check="import tangoflux.model"
	;;
moss-soundeffect)
	pip "${CU128[@]}" "$SRC/moss_soundeffect_v2[torch-cu128]" "$OLD_TOOLS"
	check="import moss_soundeffect_v2"
	;;
levo)
	pip -r "$SRC/requirements.txt" soundfile "$OLD_TOOLS"
	pip --no-deps -r "$SRC/requirements_nodeps.txt"
	# Style presets for an option mib does not use, but generate.py always opens the
	# file; the archive holds only Git LFS's pointer to it.
	curl -fsSL --retry 5 -o "$SRC/tools/new_prompt.pt" "https://media.githubusercontent.com/media/$repo/$COMMIT/tools/new_prompt.pt"
	echo "23357f8ed11148a06307beb2a7b9167f6d0a0ad4ea77a8227f3dc2db258b7f0f  $SRC/tools/new_prompt.pt" | sha256sum -c --quiet - >&2
	path="$SRC"
	check="import codeclm.models.lm_levo, codeclm.trainer.codec_song_pl"
	;;
diffrhythm2)
	pip "${CU128[@]}" -r "$SRC/requirements.txt" "torch==2.7.0+cu128" "torchaudio==2.7.0+cu128" soundfile "$OLD_TOOLS"
	path="$SRC"
	check="import muq, diffrhythm2.cfm, bigvgan.model, g2p.g2p_generation"
	;;
esac

log "checking the packages and that PyTorch can use this GPU"
(cd "${path:-/}" && "$ENV/bin/python" -c "$check") >&2
"$ENV/bin/python" - >&2 <<'PY'
import torch
x = torch.randn(64, 64, device="cuda")
assert torch.isfinite(x @ x).all()
print("setup_model_env: PyTorch", torch.__version__, "on", torch.cuda.get_device_name(0))
PY
echo "$want" >"$ENV/.mib-ok"
log "environment ready in $(($(date +%s) - t0)) s"
