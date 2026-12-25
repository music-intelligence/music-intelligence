---
title: Introduction
description: What Music Intelligence is, an independent ecosystem for exploring and advancing musical intelligence, why its benchmark is the flagship, and the principles every part follows.
part: overview
order: 1
---

**Music Intelligence** is an independent ecosystem for **exploring and advancing musical intelligence**: the ability to create, understand, shape and perform music, in AI systems and in the people who make music with them.

It brings together everything needed to answer *what can music AI do, how well, and for whom?*, and to move that answer forward in the open:

- **Benchmarks**, the flagship: controlled experiments and blind listening that measure what systems can do, with honest uncertainty, from a single drum hit to a full song, an editable DAW project or a live performance.
- **Catalog**: a map of the models, makers, services, apps and hardware in music and audio AI, with what each can do, how to use or run it, and how open it is.
- **Community**: the listeners, musicians, producers and researchers who judge blind, talk, propose what to build next and grow a musical identity of their own.
- **Lab**: your own comparisons, on your own briefs, judged blind.
- **Open data and tools**: vote data, results, a public API, an MCP server for AI judges and the code itself, published for anyone to check and build on.
- **Research**: findings, perception studies and comparisons of specialist and general-purpose AI that use music as a lens on intelligence.

The benchmark is the flagship and the core: it is what makes everything else trustworthy. The other parts exist to explore what the benchmark measures, to bring it more and better evidence, and to give that evidence back to the people who make it. Only the benchmark publishes rankings. How the parts fit together, and the rules that keep growth from bending the evidence, are in [vision & ecosystem](/spec/vision).

Proprietary and open-weight systems are tested on the same tasks under declared conditions, and progress is tracked over time.

> [!NOTE] How to read this specification
> This is a whitepaper for the complete vision. It describes the whole ecosystem, but it will be built and launched in parts. Benchmark pages state the phase in which their capability is planned (see the [roadmap](/spec/roadmap)), and some also describe pilots that are already running. Charts, example battles and prototypes are illustrative; Music Intelligence's own results are in the [app](https://musicintelligence.xyz). The rules are the standard Music Intelligence builds towards, and not all are in use yet: [Evaluation](/spec/evaluation#statistics) lists the gaps that affect today's rankings.

## Research questions

| Question | Covers |
| --- | --- |
| **What exists, and how can it be used?** | Models, services, apps and hardware; their openness, terms and cost to run |
| **What can AI create?** | Songs, voices, instruments, samples and musical ideas |
| **How precisely can it be directed?** | Instructions, musical constraints, editing and controls |
| **How well can it recover or improve music?** | Stems, mixing, restoration and production |
| **How well does it understand music?** | Transcription, structure, classification and reasoning |
| **How much does it help people?** | Real creative workflows, editability, collaboration |

## Principles

These rules apply to every part of the ecosystem; those about results apply to every family, task and leaderboard of the benchmark.

1. **No universal winner.** Quality, correctness, creative control and efficiency are separate capabilities. Fundamentally different tasks are never forced into a single score.
2. **Taste is plural.** Musical preference depends on genre, culture and individual listeners. Rankings are differentiated by genre, task and listener cohort, and disagreement is reported, not averaged away.
3. **Compare exact systems.** A result belongs to a specific version and configuration, tested under declared conditions, whatever its access type.
4. **Match the method to the claim.** Preferences, objectively correct answers and resource costs are different kinds of evidence (see the [evaluation framework](/spec/evaluation#choosing-the-evidence)).
5. **Automated judges are tested too.** Automated evaluators are models under test, not ground truth. No model judges its own outputs.
6. **Show failures.** Refusals, broken outputs and retries are published alongside successful results.
7. **Open by default.** Methodology, code, datasets, results and generated audio are published, along with limitations.
8. **Open weights welcome.** Music Intelligence runs open-weight models itself so anyone can reproduce the result; openness is reported, never scored (see [openness](/spec/governance#open-weights)).
9. **No paid placement.** Funding and provider involvement are disclosed; nobody can buy a rank.

## Music as a lens on general intelligence

Music Intelligence also evaluates general-purpose frontier AI: language-only reasoning models, multimodal audio-language models and tool-using agents. Music demands temporal perception, abstraction, structured reasoning, creativity and cultural sensitivity all at once.

Comparing generalist and specialist systems on controlled musical tasks shows which capabilities transfer from general intelligence and which require musical specialisation. For example, a model may reason perfectly over a score yet fail to hear the same motif in audio. See [music understanding](/spec/understanding).

> [!WARNING] Scope of the claim
> Music Intelligence does not claim that musical performance alone measures general intelligence. It reports musical capabilities, not an AGI score.

## What Music Intelligence is not

- **Not a single leaderboard.** Rankings are one part of a wider ecosystem, and there is no overall "best music AI" score.
- **Not a generation service.** It generates music only to compare systems: for experiments, and in the [Lab](/spec/lab) within a limited allowance. It never sells generation or resells a provider's service.
- **Not a marketplace.** [The directory](/spec/directory) maps what exists and what each system can do; it takes no listing fees and gives no recommendations beyond what blind results show.
- **Not a popularity contest.** Judges' votes measure blind preference on controlled tasks, not brand loyalty.
- **Not a copyright authority.** Similarity screening flags cases for review; it does not decide infringement.
