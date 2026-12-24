#!/usr/bin/env python3
"""mib adapter for MuseGran-Co with its StructPlanner, from Xiaomi's own code, on
an NVIDIA GPU worker: what `python inference.py --prompt … --structplanner` does.

Run with the environment setup_musegran.sh made (its python). The planner
(Qwen3-14B with Xiaomi's LoRA) turns the brief's prompt into a plan: key, tempo,
metre, length and what each section plays. MuseGran-Co then makes the audio from
that plan. The length is the planner's choice, up to the model's 180 seconds.
--batch songs come from one run, seeds seed, seed+1, …, each with its own plan.

Three things differ from inference.py, none of them in what the model is given:
  - The plans are all written first and the planner leaves the GPU before
    MuseGran-Co loads, so the two never need memory at the same time.
  - When the planner's answer is not a usable plan, inference.py quietly goes on
    with the bare prompt at 120 BPM. Here the planner is asked again with another
    seed (--plan-tries), and if no plan comes the run fails. Every try is recorded.
  - If the checkpoint does not fill the model, the run fails instead of printing
    a warning and generating with untrained weights.

mib's inputs: --prompt (the brief's prompt, unchanged), --seed, --output (a .json
receipt naming the songs, mib's output: json). Sampling is inference.py's: 100
steps of dpmpp-3m-sde, guidance 5, its negative prompt; 16-bit WAV at its peak level.

Prints one line starting with "MIB_MUSEGRAN " holding JSON for mib's record: the
versions, weights, GPU, peak GPU memory, timings, and each song's seed, plan and audio.
"""
from __future__ import annotations

import argparse
import contextlib
import gc
import importlib.metadata as md
import io
import json
import os
import sys
import tempfile
import time
import wave
from pathlib import Path

# Not named musegran.py: this folder comes first on the path, and that would hide the package.
sys.path.insert(0, str(Path(__file__).resolve().parent))
from runinfo import VramPeak, audio_info, gpu_info, machine_info  # noqa: E402

STEPS, CFG = 100, 5.0
SAMPLER = {"sampler_type": "dpmpp-3m-sde", "sigma_min": 0.3, "sigma_max": 500}
# The names MuseGran's code loads its other models by, and their folders under --models.
# A folder of that name in the working directory is used instead of a download, so
# each one is the commit hf_fetch.py pinned.
MODELS = {"Qwen/Qwen3-14B": "Qwen3-14B", "Qwen/Qwen3-Embedding-0.6B": "Qwen3-Embedding-0.6B",
          "mispeech/GLAP": "GLAP", "t5-base": "t5-base"}


def versions() -> dict:
    out = {}
    for p in ("musegran", "torch", "torchaudio", "transformers", "peft", "k-diffusion", "x-transformers", "numpy"):
        try:
            out[p] = md.version(p)
        except md.PackageNotFoundError:
            out[p] = None
    return out


def manifest(folder: Path) -> dict | None:
    m = folder / ".mib-manifest.json"
    return json.loads(m.read_text()) if m.is_file() else None


def workspace(work: Path, models: Path, src: Path) -> Path:
    """The working directory MuseGran's code expects: its other models by name, the LoRA beside its config."""
    for name, folder in MODELS.items():
        target = models / folder
        if not target.is_dir():
            sys.exit(f"missing {target}")
        link = work / name
        link.parent.mkdir(parents=True, exist_ok=True)
        link.symlink_to(target)
    lora = work / "structplanner_lora"
    lora.mkdir()
    (lora / "adapter_model.safetensors").symlink_to(models / "MuseGran" / "adapter_model.safetensors")
    (lora / "adapter_config.json").write_bytes((src / "configs/structplanner/adapter_config.json").read_bytes())
    return lora


def usable(spec: object) -> str | None:
    """Why a plan cannot be used, or None. Only what would break or empty the song; never its taste."""
    if not isinstance(spec, dict):
        return "not an object"
    try:
        if not float(spec["bpm"]) > 0 or not int(spec["meter"]) > 0:
            return "no tempo or metre"
        segments = spec["segment_analysis"]
        if not segments or not all(float(s["bars"]) > 0 for s in segments):
            return "no sections"
    except (KeyError, TypeError, ValueError) as e:
        return f"{type(e).__name__}: {e}"
    return None


def make_plan(planner, prompt: str, seed: int, tries: int) -> tuple[dict, list[dict]]:
    import torch

    from musegran.models.structplanner import parse_json_response

    log: list[dict] = []
    for n in range(tries):
        s = (seed + 1000 * n) % 2**32
        torch.manual_seed(s)
        t = time.time()
        answer = planner.generate(prompt)
        spec, error = parse_json_response(answer)
        error = error or usable(spec)
        log.append({"seed": s, "seconds": round(time.time() - t, 1), "error": error,
                    **({"answer": answer[:4000]} if error else {})})
        if not error:
            return spec, log
        print(f"planner: no usable plan ({error}), try {n + 1} of {tries}", flush=True)
    raise RuntimeError(f"the planner gave no usable plan in {tries} tries: {log[-1]['error']}")


def load_co(models: Path, src: Path, device: str):
    """MuseGran-Co and its decoder; fails if the checkpoint leaves part of the model unfilled."""
    from musegran import get_pretrained_model

    said = io.StringIO()
    with contextlib.redirect_stdout(said):
        model, config = get_pretrained_model(
            str(models / "MuseGran"), str(models / "MuseGran" / "musegran_co.ckpt"),
            model_config_name=str(src / "configs/model/musegran_co.yaml"),
            vae_ckpt=str(models / "MuseGran" / "vae_sr.ckpt"))
    text = said.getvalue().strip()
    if text:
        print(text, flush=True)
    if "[load_state_dict] Missing" in text:
        raise RuntimeError("the checkpoint does not fill MuseGran-Co: " + text[:600])
    return model.to(device).eval(), config, text


def save_wav(path: Path, audio, rate: int, seconds: float) -> None:
    """inference.py's last steps: to the peak, 16 bits, cut to the plan's length."""
    import torch

    peak = torch.max(torch.abs(audio))
    if not torch.isfinite(audio).all() or not peak > 0:
        raise RuntimeError("the model returned silence or invalid audio")
    pcm = audio.to(torch.float32).div(peak).clamp(-1, 1).mul(32767).to(torch.int16).cpu()[:, :round(rate * seconds)]
    with wave.open(str(path), "wb") as w:
        w.setnchannels(pcm.shape[0])
        w.setsampwidth(2)
        w.setframerate(rate)
        w.writeframes(pcm.t().contiguous().numpy().astype("<i2").tobytes())


def main() -> None:
    p = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    p.add_argument("--src", required=True, help="Xiaomi's repository")
    p.add_argument("--models", required=True, help="folder with MuseGran, Qwen3-14B, Qwen3-Embedding-0.6B, GLAP, t5-base")
    p.add_argument("--prompt", required=True)
    p.add_argument("--seed", type=int, required=True)
    p.add_argument("--batch", type=int, default=1)
    p.add_argument("--plan-tries", type=int, default=3)
    p.add_argument("--output", required=True, help=".json receipt")
    a = p.parse_args()
    out = Path(a.output).resolve()
    if out.suffix != ".json":
        sys.exit("--output must be a .json receipt")
    src, models = Path(a.src).resolve(), Path(a.models).resolve()
    os.environ["HF_HUB_OFFLINE"] = "1"  # everything is already here, at the pinned commits

    import torch
    from musegran import StructPlanner, spec_to_conditioning
    from musegran.inference.generation import generate_diffusion_cond

    if not torch.cuda.is_available():
        sys.exit("no NVIDIA GPU that PyTorch can use")
    ok = Path(sys.prefix) / ".mib-ok"
    info: dict = {"engine": "xiaomi-research/musegran (official, PyTorch)", "setup": ok.read_text().strip() if ok.is_file() else None,
                  "versions": versions(), "python": sys.version.split()[0], "cuda": torch.version.cuda,
                  "weights": {f: manifest(models / f) for f in ("MuseGran", *MODELS.values())},
                  "settings": {"steps": STEPS, "cfg_scale": CFG, **SAMPLER}, "batch": a.batch,
                  "gpu": gpu_info(), "machine": machine_info()}
    vram = VramPeak()
    songs: list[dict] = []
    made: list[dict] = []
    here = os.getcwd()
    try:
        with tempfile.TemporaryDirectory() as tmp:
            lora = workspace(Path(tmp), models, src)
            os.chdir(tmp)
            try:
                t = time.time()
                planner = StructPlanner.from_pretrained(lora_dir=str(lora), device="cuda")
                info["planner_load_s"] = round(time.time() - t, 1)
                for i in range(a.batch):
                    seed = (a.seed + i) % 2**32
                    song = {"index": i, "seed": seed}
                    songs.append(song)
                    song["plan"], song["plan_tries"] = make_plan(planner, a.prompt, seed, a.plan_tries)
                    planner.print_spec(song["plan"], a.prompt)
                del planner
                gc.collect()
                torch.cuda.empty_cache()

                t = time.time()
                model, config, said = load_co(models, src, "cuda")
                info.update(load_s=round(time.time() - t, 1), load_messages=said or None)
                for song in songs:
                    cond, negative, seconds = spec_to_conditioning(song["plan"], None, "summary")
                    t = time.time()
                    with torch.inference_mode(), torch.cuda.amp.autocast():
                        audio, _ = generate_diffusion_cond(
                            model, steps=STEPS, cfg_scale=CFG, conditioning=cond, negative_conditioning=negative,
                            sample_size=config["sample_size"], seed=song["seed"], device="cuda", **SAMPLER)
                    name = f"{out.name}-{song['index'] + 1}.wav"
                    save_wav(out.parent / name, audio[0], config["sample_rate"], seconds)
                    song.update(seconds=seconds, generate_s=round(time.time() - t, 1), audio=audio_info(out.parent / name))
                    made.append({"file": name, "metadata": song})
                    print(f"song {song['index'] + 1} of {a.batch}: {seconds:g} s of music in {song['generate_s']} s", flush=True)
            finally:
                os.chdir(here)
    finally:
        info.update(peak_vram_mib=vram.stop(), songs=songs)
        print("MIB_MUSEGRAN " + json.dumps(info, ensure_ascii=False), flush=True)
    out.write_text(json.dumps({"songs": made}, ensure_ascii=False, indent=2) + "\n")


if __name__ == "__main__":
    main()
