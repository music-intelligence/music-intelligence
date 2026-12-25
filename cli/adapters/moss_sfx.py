#!/usr/bin/env python3
"""mib adapter for MOSS-SoundEffect v2.0 with OpenMOSS's own pipeline, on an NVIDIA GPU worker.

Run with the environment setup_model_env.sh made (moss-soundeffect). The settings
are the pipeline's defaults: 100 steps, guidance 4, sigma shift 5, BF16. The
length (--duration, at most 30 s) is exact to a tenth of a second: the pipeline adds
it to the prompt ("duration: 5.0s"), as in training, and cuts the audio to it.
Writes 24-bit WAVs at 48 kHz, mono as the model makes them.

Prints one line starting with "MIB_MOSS_SFX " for mib's record (torch_run.py).
"""
from __future__ import annotations

import os
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from torch_run import Run, arguments  # noqa: E402

FOLDER = "MOSS-SoundEffect-v2.0"
SETTINGS = {"num_inference_steps": 100, "cfg_scale": 4.0, "sigma_shift": 5.0}


def main() -> None:
    p = arguments(__doc__)
    p.add_argument("--prompt", required=True)
    p.add_argument("--duration", type=float, required=True, help="seconds, at most 30")
    a = p.parse_args()
    os.environ["TORCHDYNAMO_DISABLE"] = "1"  # as OpenMOSS's infer_from_pipeline.sh
    with Run("MIB_MOSS_SFX", a, engine="OpenMOSS/MOSS-TTS moss_soundeffect_v2 (official, PyTorch)",
             packages=("moss-soundeffect-v2", "transformers", "diffusers", "numpy"), weights=[FOLDER],
             settings=SETTINGS, precision="BF16", duration_s=a.duration) as run:
        import soundfile as sf
        import torch
        from moss_soundeffect_v2 import MossSoundEffectPipeline

        pipe = MossSoundEffectPipeline.from_pretrained(str(run.models / FOLDER), torch_dtype=torch.bfloat16, device="cuda")
        run.loaded()
        for take in run.takes():
            audio = pipe(prompt=a.prompt, seconds=a.duration, seed=take.seed, **SETTINGS)
            sf.write(str(take.path(".wav")), audio[0].detach().float().cpu().numpy().T, pipe.sample_rate, subtype="PCM_24")
            take.keep(".wav")


if __name__ == "__main__":
    main()
