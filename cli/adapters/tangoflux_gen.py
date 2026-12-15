#!/usr/bin/env python3
"""mib adapter for TangoFlux (declare-lab/TangoFlux): one sound from a text prompt.

Runs inside a venv with the tangoflux package from its GitHub checkout (see
GENERATING.md). Behaves like upstream's TangoFluxInference, with three
differences that only make runs reproducible and traceable:

- Seed: TangoFluxInference.generate() never passes a seed, so upstream always
  samples with seed 0. This adapter calls the model's own inference_flow() with
  --seed instead (the noise is drawn on the CPU, so a seed gives the same start
  on any device).
- Weights: both Hugging Face repositories are pinned to a commit (--revision,
  --text-encoder-revision) rather than taken from main; the text encoder
  (google/flan-t5-large) is loaded from that snapshot instead of by name.
- Device: Apple's GPU (mps) when it is there, else CUDA, else CPU; --device
  overrides.

Settings are upstream's: guidance 4.5 (TangoFluxInference's default) and 50
steps (the README's example). The length (--duration, up to the model's 30 s) is
exact: upstream trims the decoded audio to it.

Writes a 24-bit WAV at the VAE's 44.1 kHz and prints one line starting with
"MIB_TANGOFLUX " holding JSON about the run, for mib's record.
"""
from __future__ import annotations

import argparse
import importlib.metadata as md
import json
import sys
import time
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from runinfo import audio_info, machine_info  # noqa: E402

MODEL_REPO = "declare-lab/TangoFlux"
TEXT_ENCODER_REPO = "google/flan-t5-large"


def main() -> None:
    p = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    p.add_argument("--prompt", required=True)
    p.add_argument("--duration", type=float, required=True, help="seconds, at most 30")
    p.add_argument("--seed", type=int, required=True)
    p.add_argument("--output", required=True, help="WAV path")
    p.add_argument("--steps", type=int, default=50)
    p.add_argument("--guidance", type=float, default=4.5)
    p.add_argument("--revision", required=True, help=f"{MODEL_REPO} commit")
    p.add_argument("--text-encoder-revision", required=True, help=f"{TEXT_ENCODER_REPO} commit")
    p.add_argument("--device", help="mps, cuda or cpu (default: the best available)")
    p.add_argument("--cache-dir", help="Hugging Face cache for the weights (default: HF's own)")
    a = p.parse_args()

    import soundfile as sf
    import torch
    from diffusers import AutoencoderOobleck
    from huggingface_hub import snapshot_download
    from safetensors.torch import load_file
    from tangoflux.model import TangoFlux

    device = a.device or ("mps" if torch.backends.mps.is_available() else "cuda" if torch.cuda.is_available() else "cpu")
    t0 = time.time()
    model_dir = Path(snapshot_download(MODEL_REPO, revision=a.revision, cache_dir=a.cache_dir))
    t5_dir = Path(snapshot_download(TEXT_ENCODER_REPO, revision=a.text_encoder_revision, cache_dir=a.cache_dir,
                                    allow_patterns=["config.json", "model.safetensors", "spiece.model", "tokenizer.json", "tokenizer_config.json", "special_tokens_map.json"]))
    config = json.loads((model_dir / "config.json").read_text())
    if not 0 < a.duration <= config.get("max_duration", 30):
        sys.exit(f"duration {a.duration} s is outside TangoFlux's 0–{config.get('max_duration', 30)} s")

    vae = AutoencoderOobleck()
    vae.load_state_dict(load_file(str(model_dir / "vae.safetensors")))
    model = TangoFlux(config, text_encoder_dir=str(t5_dir))
    # Upstream loads non-strictly too: the T5 embedding table comes from the text encoder.
    model.load_state_dict(load_file(str(model_dir / "tangoflux.safetensors")), strict=False)
    vae.to(device).eval()
    model.to(device).eval()
    load_s = time.time() - t0

    t1 = time.time()
    with torch.no_grad():
        latents = model.inference_flow(a.prompt, duration=a.duration, num_inference_steps=a.steps,
                                       guidance_scale=a.guidance, seed=a.seed)
        wave = vae.decode(latents.transpose(2, 1)).sample.cpu()[0]
    rate = vae.config.sampling_rate
    wave = wave[:, : int(a.duration * rate)]
    out = Path(a.output).resolve()
    sf.write(str(out), wave.T.float().numpy(), rate, subtype="PCM_24")
    generate_s = time.time() - t1

    versions = {k: md.version(k) for k in ("torch", "diffusers", "transformers") if _has(k)}
    info = {"model": MODEL_REPO, "revision": a.revision, "text_encoder": TEXT_ENCODER_REPO,
            "text_encoder_revision": a.text_encoder_revision, "device": device, "seed": a.seed,
            "steps": a.steps, "guidance": a.guidance, "duration_s": a.duration,
            "load_s": round(load_s, 1), "generate_s": round(generate_s, 1), "versions": versions,
            "audio": audio_info(out), "machine": machine_info()}
    print("MIB_TANGOFLUX " + json.dumps(info, ensure_ascii=False), flush=True)


def _has(name: str) -> bool:
    try:
        md.version(name)
        return True
    except md.PackageNotFoundError:
        return False


if __name__ == "__main__":
    main()
