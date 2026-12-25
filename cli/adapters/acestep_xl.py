#!/usr/bin/env python3
"""mib adapter for ACE-Step 1.5 XL Turbo with ACE-Step's own Python code, on an NVIDIA GPU worker.

Run with the environment setup_model_env.sh made (ace-step). It gives the model
what ACE-Step's API server gives it for the same request, so its takes compare
with ACE-Step 1.5 Turbo's, which are made through that server:

  --lyrics …       the prompt and the lyrics
  --instrumental   the prompt, with ACE-Step's own switch (lyrics "[Instrumental]")
  neither          description only (the server's sample_mode): the language model
                   writes the caption, the lyrics, tempo, key, metre and length

Settings are the server's defaults: 8 steps, thinking on (the language model plans
the audio codes), vocal language left to the model. The length is the model's choice,
up to --max-duration, the task's limit. The language model writing and planning a
take uses that take's seed too, which the server leaves random.

The server falls back quietly (another language model, no thinking, a missing model
downloaded on the side); here anything but the named models at the pinned
commits fails the run.

Prints one line starting with "MIB_ACESTEP " for mib's record (torch_run.py).
"""
from __future__ import annotations

import dataclasses
import os
import shutil
import sys
import tempfile
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from torch_run import Run, arguments  # noqa: E402

DIT, LM = "acestep-v15-xl-turbo", "acestep-5Hz-lm-1.7B"
SETTINGS = {"inference_steps": 8, "guidance_scale": 7.0, "shift": 3.0, "thinking": True,
            "lm_temperature": 0.85, "lm_cfg_scale": 2.5, "lm_top_k": 0, "lm_top_p": 0.9}


def checkpoints(models: Path, folder: Path) -> None:
    """One checkpoints folder as ACE-Step expects it. The DiT's is a copy of links:
    ACE-Step may write its own version of the model's Python files there."""
    base = models / "Ace-Step1.5"
    for name in ("vae", "Qwen3-Embedding-0.6B", LM):
        (folder / name).symlink_to(base / name)
    (folder / DIT).mkdir()
    for f in (models / DIT).iterdir():
        if f.suffix == ".py":
            shutil.copy(f, folder / DIT / f.name)
        elif not f.name.startswith("."):
            (folder / DIT / f.name).symlink_to(f)


def main() -> None:
    p = arguments(__doc__)
    p.add_argument("--prompt", required=True)
    p.add_argument("--lyrics")
    p.add_argument("--instrumental", action="store_true")
    p.add_argument("--max-duration", type=float, required=True, help="the task's limit in seconds")
    a = p.parse_args()
    if a.instrumental and a.lyrics is not None:
        p.error("--lyrics and --instrumental exclude each other")
    with Run("MIB_ACESTEP", a, engine="ACE-Music/ACE-Step-1.5 (official, PyTorch and nano-vllm)",
             packages=("ace-step", "nano-vllm", "transformers", "diffusers", "numpy"), weights=[DIT, "Ace-Step1.5"], dit=DIT, lm=LM,
             settings=SETTINGS, mode="instrumental" if a.instrumental else "description" if a.lyrics is None else "lyrics") as run, \
            tempfile.TemporaryDirectory() as tmp:
        folder = Path(tmp) / "checkpoints"
        folder.mkdir()
        checkpoints(run.models, folder)
        os.environ.update(ACESTEP_CHECKPOINTS_DIR=str(folder), ACESTEP_PROJECT_ROOT=tmp)

        import torch
        from acestep.api.server_utils import is_instrumental, parse_description_hints
        from acestep.gpu_config import get_gpu_config, set_global_gpu_config
        from acestep.handler import AceStepHandler
        from acestep.inference import GenerationConfig, GenerationParams, create_sample, generate_music
        from acestep.llm_inference import LLMHandler

        # The language model may choose any length up to this one.
        gpu = get_gpu_config()
        set_global_gpu_config(dataclasses.replace(gpu, max_duration_with_lm=min(gpu.max_duration_with_lm, int(a.max_duration))))
        dit, lm = AceStepHandler(), LLMHandler()
        # It wants the standard turbo DiT on disk as well, though nothing loads it.
        dit._ensure_models_present = lambda **_: None
        status, ok = dit.initialize_service(project_root=tmp, config_path=DIT, device="cuda", use_flash_attention=True)
        if not ok:
            raise RuntimeError(f"the DiT did not load: {status}")
        run.info["dit_status"] = status
        status, ok = lm.initialize(checkpoint_dir=str(folder), lm_model_path=LM, backend="vllm", device="cuda")
        if not ok or lm.llm_backend != "vllm":
            raise RuntimeError(f"the language model did not load in vLLM: {status}")
        run.info["lm_status"] = status
        run.loaded()

        for take in run.takes():
            torch.manual_seed(take.seed)
            song = {"caption": a.prompt, "lyrics": "[Instrumental]" if a.instrumental else a.lyrics}
            described = a.lyrics is None and not a.instrumental
            if described:
                language, instrumental = parse_description_hints(a.prompt)
                made = create_sample(lm, a.prompt, instrumental=instrumental, vocal_language=language,
                                     temperature=SETTINGS["lm_temperature"], top_k=None, top_p=SETTINGS["lm_top_p"])
                if not made.success:
                    raise RuntimeError(f"the language model wrote no song: {made.error or made.status_message}")
                song = {"caption": made.caption, "lyrics": made.lyrics, "bpm": made.bpm, "keyscale": made.keyscale,
                        "timesignature": made.timesignature, "duration": made.duration}
            params = GenerationParams(
                task_type="text2music", caption=song["caption"], lyrics=song["lyrics"], instrumental=is_instrumental(song["lyrics"]),
                vocal_language="unknown", bpm=song.get("bpm"), keyscale=song.get("keyscale") or "", timesignature=song.get("timesignature") or "",
                duration=song.get("duration") or -1.0, seed=take.seed, use_cot_metas=not described, **SETTINGS)
            result = generate_music(dit, lm, params, GenerationConfig(batch_size=1, use_random_seed=False, seeds=[take.seed], audio_format="flac"),
                                    save_dir=tmp)
            if not result.success or not result.audios or not result.audios[0].get("path"):
                raise RuntimeError(f"no song: {result.error or result.status_message}")
            shutil.move(result.audios[0]["path"], take.path(".flac"))
            extra = result.extra_outputs
            take.keep(".flac", **song, plan=extra.get("lm_metadata"), time_costs=extra.get("time_costs"))


if __name__ == "__main__":
    main()
