---
title: Related work & positioning
description: Existing music and audio benchmarks, catalogs and research Music Intelligence builds on, and what it adds.
part: overview
order: 3
---

Music Intelligence does not start from zero. Many tasks already have mature datasets, metrics and community challenges. Music Intelligence **reuses them where they fit**, keeps their protocols intact when reproducing their results, and labels Music Intelligence-specific results separately.

## What already exists

| Area | Existing work | How Music Intelligence relates |
| --- | --- | --- |
| Music information retrieval | [MIREX](https://www.music-ir.org/mirex/wiki/MIREX_HOME): long-running community evaluation campaign | Source of task definitions and metrics for transcription, chords, beats and structure |
| Music representation | [MARBLE](https://github.com/fengshi-cherish/MARBLE-Benchmark): universal evaluation of music audio representations | Informs understanding tasks; Music Intelligence adds generalist and tool-assisted tracks |
| Stem separation | [MUSDB18-HQ](https://sigsep.github.io/datasets/musdb.html), [MoisesDB](https://github.com/moises-ai/moises-db), Sound Demixing Challenge | Reference datasets and scoring for [M1](/spec/separation) |
| Audio-language understanding | [MMAU](https://sakshi113.github.io/mmau_homepage/), [MMAU-Pro](https://sonalkum.github.io/mmau-pro/), [MuChoMusic](https://mulab-mir.github.io/muchomusic/), [MUSE](https://arxiv.org/abs/2510.19055) | Question-answering and perception benchmarks; Music Intelligence adds paired symbolic/audio items |
| Sound generation | [TTA-Bench](https://nku-hlt.github.io/tta-bench/), [NSynth](https://magenta.withgoogle.com/datasets/nsynth) | Starting points for [C4](/spec/sound) |
| Song aesthetics | Song-level aesthetic datasets and learned scorers (e.g. SongEval) | Candidates for the [judge benchmark](/spec/integrity#ai-judges), not ground truth |
| Generation preference | Public text-to-music preference arenas, such as the [Artificial Analysis](https://artificialanalysis.ai/) music arenas (separate vocal and instrumental leaderboards) | Closest neighbour of the flagship arena, and the source of the [C1 starting candidate list](/spec/music-generation#candidate-systems). Music Intelligence adds systems the arenas do not include, component and genre-level results, and reproducible runs |
| Listening tests | [ITU-R BS.1534 (MUSHRA)](https://www.itu.int/rec/R-REC-BS.1534/en) | Formal protocol for fidelity listening tests |

> [!NOTE]
> Verify each dataset's licence, version and suitability before reuse. This table is a starting map, not a complete literature review.

## What Music Intelligence adds

Most existing work covers **one task** or **one modality**. Music Intelligence's contribution is the combination:

1. **One protocol across ten families.** Generation, editing, separation, production, understanding, agents and real-time systems share provenance, failure tracking and statistical rules, while keeping separate scores.
2. **Component-level music evaluation.** Vocals, accompaniment, native instrumentals and vocal–instrumental integration are rated as distinct capabilities, not folded into "overall preference".
3. **Genre-aware human evaluation.** Overlapping genre labels, voluntary listener specialisation, fusion challenges and per-cohort rankings instead of one global taste.
4. **Creative control as a first-class measure.** Instruction adherence, counterfactual prompts, parameter sweeps and diversity, measured separately from quality.
5. **Automated judges as test subjects.** A dedicated benchmark for automated music judges, so automated metrics earn trust before they are used.
6. **Generalist vs specialist.** The same musical item presented as text, score, audio and audio-plus-tools, to separate knowledge, perception and reasoning.
7. **Human references and collaboration.** Human musicians as reference strata, and controlled studies of whether AI makes people better creators.
8. **Practical accessibility.** Cost, hardware, offline use, openness and interoperability reported beside quality, never mixed into it.
