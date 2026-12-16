---
title: Agentic music production
description: AI agents that operate DAWs and tools to produce editable projects, not just rendered audio.
part: families
order: 28
code: I1
phase: Phase 4
---

Evaluates AI that **operates tools and creates editable musical projects**. Entrants may be a model plus agent harness, a DAW copilot or a scripted workflow. The environment is fixed and the complete stack is disclosed.

Musicians do not work with audio files alone. They work in DAWs, with tracks, instruments, plugins, automation and many revisions. A rendered WAV cannot be reopened and changed; a project can. Language-model agents can now operate software through tool calls and MCP, so the question shifts from *can it make a song?* to *can it do the work inside my project?*

This family evaluates the **process and the artefact together**:
- Did the agent use its tools correctly?
- Did it recover from errors?
- Did it leave a valid project that a person can open and continue?
- Did it change only what was asked?

None of this is visible in an audio-only benchmark.

It is separate because the system under test is a whole stack: model, harness, tools and environment. Results depend on all of it. Music Intelligence fixes the environment and requires the full stack to be disclosed, so results can be reproduced and compared.

## Task tracks

| Task | Deliverable |
| --- | --- |
| Composition from brief | Editable 32-bar arrangement with tempo, meter and specified tracks |
| Sound design | Saved, editable synth patch with a requested timbre |
| Targeted revision | One section or track changed, everything else preserved |
| Production workflow | Multitrack mixed to a target with saved effects and automation |
| Error recovery | Recovery from a missing file or failed tool call without corrupting the project |

> [!EXAMPLE] Asymmetric arrangement
> Create a 32-bar electroclash composition at 132 BPM with five separate tracks, an unusual bass patch and rhythmic variation every eight bars. Export the audio and leave all tracks and parameters editable.

## Evaluation

| Dimension | Measurement |
| --- | --- |
| Execution | Tool success, valid saved project, compliance, reproducibility |
| Musical planning | Structure, variation, harmony, rhythm, from score and audio analysis |
| Editability | Project opened in a clean environment; tracks, assets, automation and patches inspected |
| Precision | Requested changes vs unintended changes to protected elements |
| Error recovery | Completion and data integrity after a controlled failure |
| Musical quality | Blind rendered-audio preference plus producer project review |
| Efficiency | Wall time, tool calls, retries, cost, human interventions |

## Environment

A sandboxed, reproducible DAW environment with licensed plug-ins and assets, fixed tool access and resource budgets. Tool traces and final project hashes are logged. Systems with **equivalent tools** are compared in the main track; unrestricted product workflows are evaluated separately.

## Candidates

An entry is a **model + harness + tools** stack. The same harness and DAW adapter are offered to every model, so differences come from the model.

| Layer | Candidates |
| --- | --- |
| Models (by expected capability) | Claude, GPT, Gemini, Qwen, DeepSeek, Kimi, GLM, Llama, Mistral; exact checkpoint or endpoint, reasoning mode and quantisation recorded |
| DAWs (reference environment) | [Ardour](https://ardour.org/) and other open-source DAWs, so anyone can reproduce the environment |
| DAWs (additional tracks) | Ableton Live, REAPER, Bitwig Studio, Logic Pro, through official scripting or MCP adapters |
| Live coding and notation | [Strudel](https://strudel.cc/), Sonic Pi, SuperCollider, MuseScore |
| Dedicated assistants | DAW copilots shipped by DAW vendors, entered as complete products |
| Baselines | Scripted MIDI/DAW workflows; human producers as reference |

Entries identify the underlying model (when disclosed), orchestration, tool versions and environment. The reference harness and adapters are open source.
