#!/usr/bin/env python3
"""mib adapter for TangoFlux with its own package, on an NVIDIA GPU worker.

Run with the environment setup_model_env.sh made (tangoflux). Behaves like
upstream's TangoFluxInference, with two differences that only make runs
reproducible:

- Seed: TangoFluxInference.generate() never passes a seed, so upstream always
  samples with seed 0. This adapter calls the model's own inference_flow() with
  each take's seed instead.
- Weights: both Hugging Face repositories come from hf_fetch.py at a pinned
  commit; the text encoder is loaded from its folder instead of by name.

Settings are upstream's: guidance 4.5 (TangoFluxInference's default) and 50
steps (the README's example). The length (--duration, up to the model's 30 s) is
exact: upstream trims the decoded audio to it. Writes 24-bit WAVs at 44.1 kHz.

Prints one line starting with "MIB_TANGOFLUX " for mib's record (torch_run.py).
"""
from __future__ import annotations

import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from torch_run import Run, arguments  # noqa: E402

SETTINGS = {"num_inference_steps": 50, "guidance_scale": 4.5}


def main() -> None:
    p = arguments(__doc__)
    p.add_argument("--prompt", required=True)
    p.add_argument("--duration", type=float, required=True, help="seconds, at most 30")
    a = p.parse_args()
    with Run("MIB_TANGOFLUX", a, engine="declare-lab/TangoFlux (official, PyTorch)",
             packages=("tangoflux", "transformers", "diffusers", "numpy"), weights=["TangoFlux", "flan-t5-large"],
             settings=SETTINGS, precision="FP32", duration_s=a.duration) as run:
        import soundfile as sf
        import torch
        from diffusers import AutoencoderOobleck
        from safetensors.torch import load_file
        from tangoflux.model import TangoFlux

        folder = run.models / "TangoFlux"
        config = json.loads((folder / "config.json").read_text())
        longest = config.get("max_duration", 30)
        if not 0 < a.duration <= longest:
            raise ValueError(f"duration {a.duration} s is outside TangoFlux's 0–{longest} s")
        vae = AutoencoderOobleck()
        vae.load_state_dict(load_file(str(folder / "vae.safetensors")))
        model = TangoFlux(config, text_encoder_dir=str(run.models / "flan-t5-large"))
        # Upstream loads non-strictly too: the T5 embedding table comes from the text encoder.
        model.load_state_dict(load_file(str(folder / "tangoflux.safetensors")), strict=False)
        vae.to("cuda").eval()
        model.to("cuda").eval()
        run.loaded()
        rate = vae.config.sampling_rate
        for take in run.takes():
            with torch.no_grad():
                latents = model.inference_flow(a.prompt, duration=a.duration, seed=take.seed, **SETTINGS)
                wave = vae.decode(latents.transpose(2, 1)).sample.cpu()[0]
            sf.write(str(take.path(".wav")), wave[:, : int(a.duration * rate)].T.float().numpy(), rate, subtype="PCM_24")
            take.keep(".wav")


if __name__ == "__main__":
    main()
