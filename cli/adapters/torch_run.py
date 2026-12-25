"""One run of a PyTorch model on an NVIDIA GPU worker: what the adapters that load
a model's own code share (acestep_xl.py, tangoflux_gen.py, moss_sfx.py,
levo_official.py, diffrhythm2_gen.py).

A Run makes --batch audio files with seeds seed, seed+1, …, writes mib's receipt
(generate.output: json) naming them, and always prints one line, "TAG {json}", with
the versions, weights, GPU, peak GPU memory, timings and each file's own details,
also when the run fails. Silent or invalid audio fails the run.

    with Run("MIB_X", a, engine="…", packages=(…), weights=[…]) as run:
        …load the model…
        run.loaded()
        for take in run.takes():
            …write take.path(".wav")…
            take.keep(".wav", anything="for the record")
"""
from __future__ import annotations

import argparse
import importlib.metadata as md
import json
import os
import sys
import time
from pathlib import Path

from runinfo import VramPeak, gpu_info, machine_info


def arguments(doc: str) -> argparse.ArgumentParser:
    p = argparse.ArgumentParser(description=doc.split("\n")[0])
    p.add_argument("--models", required=True, help="folder with the weights hf_fetch.py downloaded")
    p.add_argument("--seed", type=int, required=True)
    p.add_argument("--batch", type=int, default=1)
    p.add_argument("--output", required=True, help=".json receipt; the audio files go beside it")
    return p


def version(package: str) -> str | None:
    try:
        return md.version(package)
    except md.PackageNotFoundError:
        return None


def check_audio(path: Path) -> dict:
    import numpy as np
    import soundfile as sf

    data, rate = sf.read(str(path), dtype="float32", always_2d=True)
    if not len(data) or not np.isfinite(data).all() or not np.abs(data).max() > 1e-4:
        raise RuntimeError("the model returned silence or invalid audio")
    return {"seconds": round(len(data) / rate, 2), "sample_rate": rate, "channels": data.shape[1],
            "format": sf.info(str(path)).subtype, "bytes": path.stat().st_size}


class Take:
    def __init__(self, run: "Run", index: int) -> None:
        self.run, self.index, self.seed = run, index, (run.seed + index) % 2**32
        self.started = time.time()

    def path(self, ext: str) -> Path:
        return self.run.out.parent / f"{self.run.out.name}-{self.index + 1}{ext}"

    def keep(self, ext: str, **details) -> None:
        path = self.path(ext)
        song = {"index": self.index, "seed": self.seed, "generate_s": round(time.time() - self.started, 1),
                **details, "audio": check_audio(path)}
        self.run.songs.append({"file": path.name, "metadata": song})
        print(f"{self.index + 1} of {self.run.batch}: {song['audio']['seconds']:g} s of audio in {song['generate_s']} s", flush=True)


class Run:
    def __init__(self, tag: str, a: argparse.Namespace, engine: str, packages: tuple[str, ...], weights: list[str], **info) -> None:
        self.tag, self.seed, self.batch, self.songs = tag, a.seed, a.batch, []
        self.out = Path(a.output).resolve()
        if self.out.suffix != ".json":
            sys.exit("--output must be a .json receipt")
        # Everything is already here, at the pinned commits: nothing may be fetched on the side.
        os.environ.update(HF_HUB_OFFLINE="1", TRANSFORMERS_OFFLINE="1")
        self.models = Path(a.models).resolve()
        manifests = {}
        for folder in weights:
            f = self.models / folder / ".mib-manifest.json"
            if not f.is_file():
                sys.exit(f"missing weights: {f.parent}")
            manifests[folder] = json.loads(f.read_text())
        import torch

        if not torch.cuda.is_available():
            sys.exit("no NVIDIA GPU that PyTorch can use")
        ok = Path(sys.prefix) / ".mib-ok"
        self.info = {"engine": engine, "setup": ok.read_text().strip() if ok.is_file() else None,
                     "versions": {p: version(p) for p in ("torch", *packages)}, "python": sys.version.split()[0],
                     "cuda": torch.version.cuda, "weights": manifests, "batch": a.batch, **info,
                     "gpu": gpu_info(), "machine": machine_info()}

    def __enter__(self) -> "Run":
        self.vram, self.started = VramPeak(), time.time()
        return self

    def loaded(self) -> None:
        self.info["load_s"] = round(time.time() - self.started, 1)

    def takes(self):
        for i in range(self.batch):
            yield Take(self, i)

    def __exit__(self, kind, error, trace) -> None:
        self.info.update(peak_vram_mib=self.vram.stop(), songs=[s["metadata"] for s in self.songs],
                         **({"error": f"{kind.__name__}: {error}"[:2000]} if kind else {}))
        print(f"{self.tag} " + json.dumps(self.info, ensure_ascii=False, default=str), flush=True)
        if not kind:
            self.out.write_text(json.dumps({"songs": self.songs}, ensure_ascii=False, indent=2, default=str) + "\n")
