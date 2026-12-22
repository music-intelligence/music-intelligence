#!/usr/bin/env python3
"""Decode YuE2 latents with Ruach Studio's 256 chain (U1, the latent upscaler,
then D256, the 256 decoder): the decoder it recommends for YuE2-RS-FTW-4.6B v2 on
an NVIDIA card. PyTorch only, so yue2.cpp cannot run it: yue2cpp.py has yue-synth
write each song's latents and calls this with the environment
setup_yue2_chain.sh made.

    yue2_chain.py --kit DIR --u1 FILE --d256 FILE LATENTS OUT.wav [LATENTS OUT.wav]...

LATENTS is what yue-synth --latent writes: float32, frames × 64, no header. --kit is
the folder with the maker's own code (yue2_vae_rs.py, yue2_vae_rs256.py). As
Ruach Studio does, a song whose peak passes full scale is brought to -0.1 dBFS by
one gain (the chain's output is unclipped); others are left as decoded. Writes
48 kHz stereo 24-bit WAV and prints one line, "YUE2_CHAIN " and JSON.
"""
from __future__ import annotations

import argparse
import json
import sys
import time

LATENT_DIM = 64
SAMPLE_RATE = 48000


def main() -> None:
    p = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    p.add_argument("--kit", required=True)
    p.add_argument("--u1", required=True)
    p.add_argument("--d256", required=True)
    p.add_argument("--device", default="cuda")
    p.add_argument("files", nargs="+", metavar="LATENTS OUT.wav")
    a = p.parse_args()
    if len(a.files) % 2:
        sys.exit("give LATENTS and OUT.wav in pairs")

    import numpy as np
    import soundfile as sf
    import torch

    if a.device.startswith("cuda") and not torch.cuda.is_available():
        sys.exit("PyTorch sees no CUDA GPU on this worker")
    sys.path.insert(0, a.kit)
    import yue2_vae_rs256 as kit

    t0 = time.time()
    chain = kit.load_chain(a.u1, a.d256, a.device)
    info = {"torch": torch.__version__, "cuda": torch.version.cuda, "device": a.device,
            "load_s": round(time.time() - t0, 1), "songs": []}
    for latents, out in zip(a.files[::2], a.files[1::2]):
        t1 = time.time()
        z = np.fromfile(latents, dtype="<f4")
        if not z.size or z.size % LATENT_DIM:
            sys.exit(f"{latents}: {z.size} numbers is not a whole count of {LATENT_DIM}-channel frames")
        z = z.reshape(-1, LATENT_DIM)
        y = chain.decode_tiled(torch.from_numpy(z.T.copy())[None])[0].numpy().T.astype(np.float64)
        if not np.isfinite(y).all():
            sys.exit(f"{latents}: the decoded sound holds non-finite samples")
        peak = float(np.abs(y).max())
        gain = 10 ** (-0.1 / 20) / peak if peak > 1.0 else 1.0
        sf.write(out, y * gain, SAMPLE_RATE, subtype="PCM_24", format="WAV")
        info["songs"].append({"frames": len(z), "seconds": round(len(y) / SAMPLE_RATE, 3), "peak": round(peak, 4),
                              "gain_db": round(20 * float(np.log10(gain)), 2), "decode_s": round(time.time() - t1, 1)})
    print("YUE2_CHAIN " + json.dumps(info), flush=True)


if __name__ == "__main__":
    main()
