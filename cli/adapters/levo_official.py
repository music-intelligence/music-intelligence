#!/usr/bin/env python3
"""mib adapter for LeVo 2 Large (SongGeneration v2) with the makers' own code, on an NVIDIA GPU worker.

Run with the environment setup_model_env.sh made (levo). It calls generate.py's
generate_lowmem(), which upstream uses for this model on any card with less than
36 GB free: the language model's layers move to the GPU as they are needed, then
the language model leaves and the decoder renders the song. Sampling is upstream's.
The model ends its songs itself, at most 270 s.

- Lyrics: converted to LeVo's one-line format as for LeVo 2 Medium (levo_mlx.py),
  one section to one section; the mapping is recorded.
- Prompt: the brief's own, unchanged, as LeVo's description.
- Instrumentals (--bgm): upstream's pure-music route for v2: lyrics ".", the
  description in lower case after "[Musicality-very-high], [Pure-Music], ", and only
  the accompaniment decoded.

What differs from generate.py: every take has its own seed (upstream sets none), and
generate.py's main is passed by, because it only accepts folder names of older models.

Prints one line starting with "MIB_LEVO " for mib's record (torch_run.py).
"""
from __future__ import annotations

import argparse
import json
import os
import shutil
import sys
import tempfile
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from levo_mlx import convert_lyrics  # noqa: E402
from torch_run import Run, arguments  # noqa: E402

RUNTIME, MODEL = "SongGeneration-Runtime", "SongGeneration-v2-large"


def main() -> None:
    p = arguments(__doc__)
    p.add_argument("--src", required=True, help="LeVo's repository")
    p.add_argument("--description", required=True)
    p.add_argument("--lyrics")
    p.add_argument("--bgm", action="store_true", help="pure music: upstream's --generate_type bgm")
    a = p.parse_args()
    if a.bgm == (a.lyrics is not None):
        p.error("give --lyrics for a song, or --bgm for pure music")
    if a.bgm:
        lyrics, mapping, description = ".", [], "[Musicality-very-high], [Pure-Music], " + a.description.lower()
    else:
        (lyrics, mapping), description = convert_lyrics(a.lyrics), a.description
    src = Path(a.src).resolve()
    gen_type = "bgm" if a.bgm else "mixed"
    with Run("MIB_LEVO", a, engine="levo-demo/LeVo generate.py, low-memory route (official, PyTorch)",
             packages=("torchaudio", "transformers", "diffusers", "numpy"), weights=[MODEL, RUNTIME], gen_type=gen_type,
             precision="FP16 language model, FP32 decoder", description=description, lyrics=lyrics, section_mapping=mapping) as run, \
            tempfile.TemporaryDirectory() as tmp:
        # Its code opens these by path, from its own folder.
        for name in ("ckpt", "third_party"):
            if not (src / name).exists():
                (src / name).unlink(missing_ok=True)
                (src / name).symlink_to(run.models / RUNTIME / name)
        os.chdir(src)
        # The order `python generate.py` with generate.sh's PYTHONPATH gives.
        sys.path[:0] = [str(src), str(src / "codeclm/tokenizer"), str(src / "codeclm/tokenizer/Flow1dVAE")]
        import torch
        from omegaconf import OmegaConf

        import generate as upstream
        from codeclm.utils.offload_profiler import OffloadParamParse, OffloadProfiler

        # What generate.py's main sets up before it calls generate_lowmem().
        torch.backends.cudnn.enabled = False
        OmegaConf.register_new_resolver("eval", lambda x: eval(x))
        OmegaConf.register_new_resolver("concat", lambda *x: [xxx for xx in x for xxx in xx])
        OmegaConf.register_new_resolver("get_fname", lambda: "mib")
        OmegaConf.register_new_resolver("load_yaml", lambda x: list(OmegaConf.load(x)))
        upstream.OffloadProfiler, upstream.OffloadParamParse = OffloadProfiler, OffloadParamParse

        # Each song's tokens, and later its audio, are drawn from its own seed.
        takes = list(run.takes())
        tokens: list[int] = []
        generate, decode = upstream.CodecLM.generate, upstream.CodecLM.generate_audio
        decoded = iter(takes)

        def seeded_generate(self, *args, **kwargs):
            torch.manual_seed(takes[len(tokens)].seed)
            out = generate(self, *args, **kwargs)
            tokens.append(int(out.shape[-1]))
            if not out.shape[-1]:
                raise RuntimeError("the model ended the song before producing any audio")
            return out

        def seeded_decode(self, *args, **kwargs):
            torch.manual_seed(next(decoded).seed)
            return decode(self, *args, **kwargs)

        upstream.CodecLM.generate, upstream.CodecLM.generate_audio = seeded_generate, seeded_decode
        jobs = Path(tmp) / "takes.jsonl"
        jobs.write_text("".join(json.dumps({"idx": f"take{t.index}", "gt_lyric": lyrics, "descriptions": description}, ensure_ascii=False) + "\n"
                                for t in takes), encoding="utf-8")
        upstream.generate_lowmem(argparse.Namespace(ckpt_path=str(run.models / MODEL), input_jsonl=str(jobs), save_dir=tmp,
                                                    generate_type=gen_type, use_flash_attn=False, low_mem=True))
        for take in takes:  # generate_s is the whole run's: the takes are made together
            shutil.move(f"{tmp}/audios/take{take.index}.flac", take.path(".flac"))
            take.keep(".flac", tokens=tokens[take.index])


if __name__ == "__main__":
    main()
