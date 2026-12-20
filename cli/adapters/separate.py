#!/usr/bin/env python3
"""Separate the vocal out of a song for Music Intelligence's M1 vocal-separation task.

One adapter for the open separators Music Intelligence runs locally:

  --engine audio-separator  python-audio-separator (BS-RoFormer, Mel-Band RoFormer,
                            HTDemucs…): --model is the checkpoint's file name as
                            audio-separator lists it (audio-separator --list_models).
  --engine open-unmix       Open-Unmix (pip openunmix): --model is the pretrained
                            set (umxhq, umxl…).
  --engine deformer         Meta's DeFormer (12 stems in one pass), run in its own
                            environment (pixi, in DeFormer's checkout): --model is
                            the checkpoint file, in --model-dir.

It writes only the vocal stem, as FLAC, at --output. Nothing is changed in the
stem: no normalising, trimming or fades (mib normalises loudness for listening
when it imports the take, the same for every system).

Prints one line starting with "MIB_SEPARATE " holding JSON about the run (engine,
checkpoint and its SHA-256, device, timings, versions) for mib's record.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import os
import platform
import re
import shutil
import subprocess
import sys
import tempfile
import time
from importlib import metadata
from pathlib import Path


def sha256(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def version(pkg: str) -> str | None:
    try:
        return metadata.version(pkg)
    except metadata.PackageNotFoundError:
        return None


def device() -> str:
    try:
        import torch

        if torch.cuda.is_available():
            return "cuda: " + torch.cuda.get_device_name(0)
        if torch.backends.mps.is_available():
            return "mps"
    except Exception:
        pass
    return "cpu"


def to_flac(src: Path, dst: Path) -> None:
    # Lossless: same samples, same rate and channels, only the container changes.
    subprocess.run(["ffmpeg", "-v", "error", "-y", "-i", str(src), "-c:a", "flac", str(dst)], check=True)


def audio_separator(a, work: Path) -> tuple[Path, dict]:
    model_dir = Path(a.model_dir).expanduser()
    cmd = [str(Path(sys.executable).parent / "audio-separator"), str(a.input), "--model_filename", a.model,
           "--model_file_dir", str(model_dir), "--output_format", "FLAC", "--single_stem", "Vocals",
           "--output_dir", str(work)]
    subprocess.run(cmd, check=True, stdout=sys.stderr)
    stems = [p for p in work.iterdir() if p.suffix.lower() == ".flac" and "vocals" in p.name.lower()]
    if len(stems) != 1:
        sys.exit(f"audio-separator wrote {len(stems)} vocal stems in {work}, expected one: {[p.name for p in work.iterdir()]}")
    # The checkpoint (and its config, for RoFormers) that audio-separator downloaded or found.
    stem = Path(a.model).stem
    weights = sorted(p for p in model_dir.glob(stem + ".*") if p.is_file())
    # A Demucs bag (htdemucs_ft.yaml) only names its models by signature; the
    # weights are the <signature>-<hash>.th files beside it.
    for f in list(weights):
        if f.suffix == ".yaml":
            for sig in dict.fromkeys(re.findall(r"\b[0-9a-f]{8}\b", f.read_text())):
                weights += sorted(model_dir.glob(sig + "-*.th"))
    return stems[0], {
        "command": cmd,
        "weights": [{"file": p.name, "bytes": p.stat().st_size, "sha256": sha256(p)} for p in weights],
        "versions": {"audio-separator": version("audio-separator"), "torch": version("torch"), "onnxruntime": version("onnxruntime")},
    }


def open_unmix(a, work: Path) -> tuple[Path, dict]:
    # In process, not the umx command: umx loads audio through torchaudio, which
    # now needs TorchCodec. soundfile reads the FLAC instead; the separation is
    # openunmix's own predict.separate with umx's defaults (niter 1, no residual,
    # Wiener window 300, torch filterbank) on the CPU, as umx runs on a Mac.
    import numpy as np
    import soundfile as sf
    import torch
    from openunmix import predict

    data, rate = sf.read(str(a.input), dtype="float32", always_2d=True)  # (samples, channels)
    if data.shape[1] == 1:
        data = np.repeat(data, 2, axis=1)  # the model is stereo
    audio = torch.from_numpy(data.T.copy())  # (channels, samples)
    # All four of the model's targets, as Open-Unmix is evaluated: its Wiener (EM)
    # step shares the mix out among them and refuses a single target. Only the vocal is kept.
    params = {"model": a.model, "targets": "all (vocals kept)", "niter": 1, "residual": False, "wiener_win_len": 300,
              "filterbank": "torch", "device": "cpu"}
    est = predict.separate(audio, rate=rate, model_str_or_path=a.model, targets=None, niter=1,
                           residual=False, wiener_win_len=300, filterbank="torch", device="cpu")
    vocals = est["vocals"][0].detach().cpu().numpy().T  # (samples, channels), at the model's rate
    out_rate = 44100  # Open-Unmix works at 44.1 kHz and returns its estimate there
    flac = work / "vocals.flac"
    sf.write(str(flac), vocals, out_rate, format="FLAC", subtype="PCM_24")

    # torch.hub keeps the pretrained weights in its cache.
    hub = Path(torch.hub.get_dir()) / "checkpoints"
    weights = sorted(p for p in hub.glob("vocals-*.pth")) if hub.exists() else []
    return flac, {
        "command": ["openunmix.predict.separate", params],
        "input_rate": rate,
        "output_rate": out_rate,
        "weights": [{"file": p.name, "bytes": p.stat().st_size, "sha256": sha256(p)} for p in weights],
        "versions": {"openunmix": version("openunmix"), "torch": version("torch"), "soundfile": version("soundfile")},
    }


def sliced_attention(max_bytes: int = 512 << 20):
    """Make torch's scaled_dot_product_attention work through the queries in slices.

    DeFormer attends over all 12 stem streams at once (a sequence of about 28,000
    positions). On NVIDIA GPUs a fused kernel never holds the full attention table, but
    on a Mac (MPS and CPU alike) PyTorch builds it whole, about 24 GB for one 4 s
    window, enough to bring a 16 GB Mac down. Each query row's softmax only needs its
    own scores, so computing the rows in slices gives the same result while holding at
    most `max_bytes` of scores at a time. Only calls without a mask or dropout, as in
    DeFormer, are sliced; others go to torch unchanged.
    """
    import torch.nn.functional as F

    original = F.scaled_dot_product_attention

    def sliced(q, k, v, attn_mask=None, dropout_p=0.0, is_causal=False, scale=None, **kw):
        if attn_mask is not None or dropout_p or is_causal or kw or q.dim() < 3:
            return original(q, k, v, attn_mask=attn_mask, dropout_p=dropout_p, is_causal=is_causal, scale=scale, **kw)
        lq, lk = q.shape[-2], k.shape[-2]
        rows_per_slice = max(1, max_bytes // (4 * lk * max(1, q[..., 0, 0].numel())))
        if rows_per_slice >= lq:
            return original(q, k, v, scale=scale)
        return torch.cat([original(q[..., i:i + rows_per_slice, :], k, v, scale=scale) for i in range(0, lq, rows_per_slice)], dim=-2)

    import torch
    F.scaled_dot_product_attention = sliced
    return {"attention": f"scaled_dot_product_attention in query slices of at most {max_bytes >> 20} MB of scores (same result; bounds memory on Apple Silicon)"}


def deformer(a, work: Path) -> tuple[Path, dict]:
    # In process, with DeFormer's own Separator and its defaults (4 s windows, overlap
    # 0.5, batch 1). It always computes all 12 stems; only the vocal is kept, at the
    # input's rate and length, as DeFormer returns it.
    import soundfile as sf
    import torch
    patch = sliced_attention()
    from deformer import Separator, load_model, read_audio
    from deformer.model import layers

    # The attention blocks run every band of a window as one batch (B x bands sequences of
    # 12 streams); the sequences never mix, so a few at a time gives the same result in a
    # fraction of the memory. Each call is split into batches of at most 4 sequences.
    whole = layers.ResidualAttention.forward

    def in_batches(self, x, _n=4):
        if x.shape[0] <= _n:
            return whole(self, x)
        return torch.cat([whole(self, x[i:i + _n]) for i in range(0, x.shape[0], _n)], dim=0)

    layers.ResidualAttention.forward = in_batches
    # bfloat16 between the STFT and the iSTFT, as the authors run it on NVIDIA GPUs
    # (their code enables it for CUDA only): on Apple's GPU too, which halves the memory.
    if a.bf16:
        from deformer.model.deformer import DeFormer
        DeFormer._body_autocast = lambda self, x: torch.autocast(x.device.type, dtype=torch.bfloat16, enabled=x.device.type in ("cuda", "mps"))
        patch["autocast"] = "bfloat16 between STFT and iSTFT on mps, as on CUDA"
    patch["attention_batches"] = "ResidualAttention over at most 4 sequences at a time (same result)"

    ckpt = Path(a.model_dir).expanduser() / a.model
    dev = a.device or ("mps" if torch.backends.mps.is_available() else "cpu")
    separator = Separator(load_model(ckpt, device=dev))
    if dev == "mps":
        # Give the GPU's cached buffers back after every window: without this the MPS allocator
        # keeps them, and memory climbs window by window until a 16 GB Mac runs out.
        model = separator.model
        step = model.forward
        windows = [0]

        def forward_and_release(x):
            out = step(x)
            torch.mps.synchronize()
            out = out.float().cpu()
            torch.mps.empty_cache()
            windows[0] += 1
            if os.environ.get("MIB_DEFORMER_TRACE"):
                print(f"window {windows[0]}: mps {torch.mps.current_allocated_memory() / 2**30:.2f} GB, driver {torch.mps.driver_allocated_memory() / 2**30:.2f} GB", file=sys.stderr, flush=True)
            return out

        model.forward = forward_and_release
        patch["mps_release"] = "torch.mps.empty_cache() after every window"

    wav, rate = read_audio(a.input)
    with torch.inference_mode():
        vocals = separator.separate(wav, rate, stems=["vocals"])["vocals"]
    flac = work / "vocals.flac"
    sf.write(str(flac), vocals.detach().float().cpu().numpy().T, rate, format="FLAC", subtype="PCM_24")
    return flac, {
        "command": ["deformer.Separator.separate", {"checkpoint": a.model, "overlap": 0.5, "batch_size": 1, "stems": ["vocals"], "device": dev, **patch}],
        "device_used": dev,
        "weights": [{"file": ckpt.name, "bytes": ckpt.stat().st_size, "sha256": sha256(ckpt)}],
        "versions": {"deformer": version("deformer"), "torch": version("torch"), "soundfile": version("soundfile")},
    }


ENGINES = {"audio-separator": audio_separator, "open-unmix": open_unmix, "deformer": deformer}


def main() -> None:
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--engine", required=True, choices=list(ENGINES))
    p.add_argument("--model", required=True)
    p.add_argument("--model-dir", default="models", help="audio-separator: where checkpoints are kept")
    p.add_argument("--bf16", action="store_true", help="deformer: bfloat16 on Apple's GPU, as DeFormer runs on CUDA")
    p.add_argument("--device", help="deformer: mps or cpu (default: mps when available)")
    p.add_argument("--input", required=True, type=Path, help="the song (lossless)")
    p.add_argument("--output", required=True, type=Path, help="the vocal stem, .flac")
    a = p.parse_args()
    if a.output.suffix.lower() != ".flac":
        sys.exit("--output must be a .flac file")
    if not a.input.exists():
        sys.exit(f"no such input: {a.input}")

    t0 = time.time()
    with tempfile.TemporaryDirectory(prefix="mib-separate-") as tmp:
        work = Path(tmp)
        stem, info = ENGINES[a.engine](a, work)
        a.output.parent.mkdir(parents=True, exist_ok=True)
        shutil.move(str(stem), a.output)
    report = {
        "engine": a.engine,
        "model": a.model,
        "stem": "vocals",
        "input_sha256": sha256(a.input),
        # Open-Unmix is run on the CPU (see open_unmix); DeFormer says which it used.
        "device": "cpu" if a.engine == "open-unmix" else info.get("device_used") or device(),
        "machine": f"{platform.system()} {platform.machine()}",
        "separate_s": round(time.time() - t0, 2),
        **info,
    }
    print("MIB_SEPARATE " + json.dumps(report, ensure_ascii=False), flush=True)


if __name__ == "__main__":
    main()
