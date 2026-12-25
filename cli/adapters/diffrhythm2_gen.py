#!/usr/bin/env python3
"""mib adapter for DiffRhythm 2 with ASLP Lab's own code, on an NVIDIA GPU worker:
what its inference.py does with a text style prompt.

Run with the environment setup_model_env.sh made (diffrhythm2). The brief's prompt
is the style prompt, unchanged; its lyrics go in line by line with their section
tags. Settings are inference.py's: 16 steps, guidance 2, FP16, at most 210 s (the
song ends earlier when the model says so), its fake stereo (the model is mono).

What differs from inference.py:
  - Every take has its own seed (upstream sets none), and the audio is saved as
    24-bit WAV instead of MP3.
  - Section tags: upstream drops a tag it does not know. "[verse 2]" would lose its
    section that way, so numbers are removed and tags the model lacks become the
    nearest one it has; the mapping is recorded.
  - Lyrics it cannot read fail the run before the models load. Upstream's text
    frontend knows Chinese characters and basic Latin letters only: it stops with an
    error on a line in another script, and reads Japanese as Mandarin with the
    kana mixed in. Other languages in Latin letters go through its English rules.

Prints one line starting with "MIB_DIFFRHYTHM2 " for mib's record (torch_run.py).
"""
from __future__ import annotations

import json
import os
import re
import sys
import tempfile
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from torch_run import Run, arguments  # noqa: E402

STEPS, CFG, MAX_S = 16, 2.0, 210.0
TAGS = {"start", "end", "intro", "verse", "chorus", "outro", "inst", "solo", "bridge", "hook", "break"}
NEAREST = {"pre-chorus": "verse", "prechorus": "verse", "post-chorus": "chorus", "refrain": "chorus",
           "interlude": "inst", "instrumental": "inst"}
# Letters of scripts the text frontend has no rules for.
UNREADABLE = re.compile(r"[぀-ヿㇰ-ㇿ가-힯ᄀ-ᇿ㄰-㆏؀-ۿऀ-ॿঀ-෿฀-๿Ѐ-ӿͰ-Ͽ֐-׿]")


def convert_lyrics(text: str) -> tuple[str, list[dict]]:
    """The brief's lyrics with section tags DiffRhythm 2 knows; the words untouched."""
    out, mapping = [], []
    for line in (raw.strip() for raw in text.splitlines()):
        m = re.fullmatch(r"\[([^\]]+)\]", line)
        if m:
            name = m.group(1).strip().lower()
            base = re.sub(r"\s*\d+$", "", name)
            tag = base if base in TAGS else NEAREST.get(base, "verse")
            if tag != name:
                mapping.append({"brief": name, "diffrhythm2": tag})
            out.append(f"[{tag}]")
        elif line:
            out.append(line)
    return "\n".join(out), mapping


def load_style_model(folder: Path):
    """MuQ-MuLan from its folder. Its repository holds a PyTorch pickle, which
    from_pretrained() only finds online; this is what that does with the file."""
    import torch
    from muq import MuQMuLan

    model = MuQMuLan(json.loads((folder / "config.json").read_text()))
    result = model.load_state_dict(torch.load(folder / "pytorch_model.bin", map_location="cpu", weights_only=True), strict=False)
    return model.eval(), [k for k in result.missing_keys if not k.endswith("position_ids")]


def main() -> None:
    p = arguments(__doc__)
    p.add_argument("--src", required=True, help="ASLP Lab's repository")
    p.add_argument("--prompt", required=True)
    p.add_argument("--lyrics", required=True)
    a = p.parse_args()
    lyrics, mapping = convert_lyrics(a.lyrics)
    bad = next((l for l in lyrics.splitlines() if UNREADABLE.search(l)), None)
    if bad:
        sys.exit(f"DiffRhythm 2 reads Chinese and Latin letters only, not this line: {bad}")
    if not any(not l.startswith("[") for l in lyrics.splitlines()):
        sys.exit("DiffRhythm 2 needs lyrics")
    here = os.getcwd()
    with Run("MIB_DIFFRHYTHM2", a, engine="ASLP-lab/DiffRhythm2 (official, PyTorch)", packages=("muq", "transformers", "numpy"),
             weights=["DiffRhythm2", "MuQ-MuLan-large", "MuQ-large-msd-iter", "xlm-roberta-base"],
             settings={"steps": STEPS, "cfg_strength": CFG, "max_secs": MAX_S, "fake_stereo": True}, precision="FP16",
             lyrics=lyrics, section_mapping=mapping) as run, tempfile.TemporaryDirectory() as tmp:
        # The style model loads its two parts by name; folders of that name in the
        # working directory are used instead of a download.
        (Path(tmp) / "OpenMuQ").mkdir()
        (Path(tmp) / "OpenMuQ" / "MuQ-large-msd-iter").symlink_to(run.models / "MuQ-large-msd-iter")
        (Path(tmp) / "xlm-roberta-base").symlink_to(run.models / "xlm-roberta-base")
        sys.path.insert(0, str(Path(a.src).resolve()))
        os.chdir(tmp)
        try:
            import soundfile as sf
            import torch

            import inference as upstream

            style, missing = load_style_model(run.models / "MuQ-MuLan-large")
            run.info["style_model_missing_keys"] = missing
            # prepare_model() with its files taken from the pinned folder.
            upstream.hf_hub_download = lambda repo_id, filename, **_: str(run.models / "DiffRhythm2" / filename)
            upstream.MuQMuLan = type("Style", (), {"from_pretrained": staticmethod(lambda *_, **__: style)})
            device = torch.device("cuda")
            model, style, tokenizer, decoder = upstream.prepare_model("ASLP-lab/DiffRhythm2", device)
            upstream.lrc_tokenizer = tokenizer
            tokens = torch.tensor(sum(upstream.parse_lyrics(lyrics), []), dtype=torch.long, device=device)
            with torch.no_grad():
                embed = style(texts=[a.prompt]).to(device).squeeze(0).half()
            model, decoder = model.half(), decoder.half()
            run.loaded()
            rate = decoder.h.sampling_rate
            for take in run.takes():
                torch.manual_seed(take.seed)
                with torch.inference_mode():
                    latent = model.sample_block_cache(text=tokens.unsqueeze(0), duration=int(MAX_S * 5), style_prompt=embed.unsqueeze(0),
                                                      steps=STEPS, cfg_strength=CFG, process_bar=True)
                    audio = decoder.decode_audio(latent.transpose(1, 2), overlap=5, chunk_size=20)
                stereo = upstream.make_fake_stereo(audio.float().cpu().numpy().squeeze()[None, :], rate)
                sf.write(str(take.path(".wav")), stereo.T, rate, subtype="PCM_24")
                take.keep(".wav")
        finally:
            os.chdir(here)


if __name__ == "__main__":
    main()
