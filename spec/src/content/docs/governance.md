---
title: Openness & independence
description: How Music Intelligence treats open-weight models, what is published, how independence is protected and how the community contributes.
part: delivery
order: 43
---

**Music Intelligence** is an independent ecosystem for exploring and advancing musical intelligence, run as open research infrastructure at [musicintelligence.xyz](https://musicintelligence.xyz). It is not a music generation service.

## Open weights

Music Intelligence welcomes open-weight models. A result for an open model can be checked by anyone with the same checkpoint, settings and hardware, while a hosted product can change silently between two test dates. Open models can also run offline in a studio and be studied for questions about training data and memorisation.

In practice this means:

- Music Intelligence runs open-weight models itself and publishes the checkpoint hash, settings, seeds and hardware, so anyone can rerun an entry.
- A new open-weight release can enter the queue as soon as its weights are downloadable.
- Open-weight systems are marked wherever a system is named (a download icon beside its name, after its variant such as BF16 or Q8_0). Leaderboards can be filtered to them, judges can ask for battles between open-weight systems only, and the [gap between open and proprietary frontiers](/spec/leaderboards#historical-progress) is tracked over time.
- Each row shows the weight licence. "Open weights" with a non-commercial licence is labelled as such.

The registry records the level of openness:

| Level | What is available |
| --- | --- |
| **Fully open** | Weights, inference and training code, training-data documentation and a permissive licence |
| **Open weights** | Downloadable weights and inference code; licence may restrict use |
| **Announced** | Weights promised but not yet downloadable; listed, not ranked |
| **Hosted** | Access only through an API, MCP server or product |

Openness never changes how a system is scored. Proprietary and open systems are tested on the same tasks under the same rules.

## What is open in Music Intelligence itself

- Benchmark definitions and task contracts
- Reference implementations of adapters, metrics and statistics
- Result schemas and versioned result manifests
- Briefs, public test items and permitted evaluation data; hidden items stay private
- Every generated take, under its system's terms, and anonymised, consented human judgements

## Independence

- Funding and provider involvement are disclosed.
- Inclusion criteria are documented, and apply equally to all.
- Corrections are traceable, with a public [changelog](/spec/changelog).
- **Nobody can buy a higher rank.** Providers may report factual errors; they may not remove unfavourable results.

## Working with providers

Providers (commercial companies, labs and open-weight projects) can work with Music Intelligence in defined ways. Each is disclosed beside the results it touches.

| Provider may | Provider may not |
| --- | --- |
| Give access, API credits or compute, and fund generation for a [mission](/spec/lab#missions) about its system | Choose the briefs, the systems it is compared with or the judges |
| Submit a system or a new version for evaluation | Keep a system out of a benchmark it qualifies for |
| Ask for an evaluation before a release, under embargo | Delay publication past the release, or change the result |
| Report factual errors and ask for corrections | Withdraw or hide an unfavourable result |
| Receive aggregated, anonymised feedback on its own system | Receive individual votes, judge identities or other providers' unpublished data |

> [!PRINCIPLE] Fund the process, never the outcome
> Money and access can make an evaluation happen sooner or at larger scale. They never decide what it finds, whether it is published or how it is presented. A pre-release evaluation is published, unchanged, when the system is released.

## Open data

Votes are the community's contribution, and they are published back to everyone, so anyone can check a ranking or build on it.

**Aggregates, now.** The [Data page](https://musicintelligence.xyz/data) shows counted votes in aggregate (per experiment, per system, and per brief language and prompt style), with JSON and CSV downloads. People's and AI judges' votes are kept apart, guests' are left out, and a slice appears only with at least 20 votes from 3 or more people.

**The database, daily.** The public part of the database as one file, SQLite or CSV: briefs, systems, every take with its measurements, every ranking, the directory and published news. Accounts, individual votes, chat and drafts are not in it.

**Every take, as a torrent.** All generated audio, as the original files each system delivered, with that database. The few takes whose original is lost are in it as the copy listeners hear. A new torrent comes out when takes are added or changed. Takes are public from the day they are imported, also while their experiment is open for voting: a battle hides the names until the vote, which is what keeps an honest listener unbiased. Someone set on cheating could look a take up, and we accept that.

**Vote releases.** Individual votes are released per experiment:

- **What a release contains:** every counted vote, with its brief, the two systems and their outputs, the choice, the secondary answers, how long each song was listened to, and the [battle preferences](/spec/arena#battle-preferences) it was dealt under.
- **Who voted:** a random judge number that changes with every release, so votes can be grouped by judge within one release but not followed across releases or linked to an account. Usernames, profile answers and guest votes are never included.
- **Cohorts:** results by listener cohort (musicians, regular users of AI music…) are published only in aggregate, under the same [publication gates](/spec/evaluation#publication-gates) as any slice.
- **Setup checks:** a judge's [setup check](/spec/arena#setup-check) results are never in a release. Results by kind of setup are published only in aggregate, under the same gates.
- **Licence:** [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Each release is versioned with the leaderboard it supports.

Judges agree to this together with the [community rules](/spec/community#community-rules) (version 2 onwards). Votes already in a release stay in it; a removed account's votes leave the releases that follow.

## Licences

| What | Licence |
| --- | --- |
| **This specification** (text and figures) | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) |
| **Benchmark declarations**: families, tasks, protocols, briefs and their lyrics, system and model descriptions | CC BY 4.0 |
| **Data and results**: vote data releases, leaderboards, ratings | CC BY 4.0 |
| **Code**: the web app, API, command line and schemas | [MIT](https://github.com/music-intelligence/music-intelligence/blob/main/LICENSE) |
| **Generated audio** | The output licence of the system that made it; Music Intelligence does not relicense it |
| **Vendor and model logos** | Their owners; shown only to identify them |

Attribute the CC BY material as *Music Intelligence (musicintelligence.xyz), CC BY 4.0*, with a link where possible.

## Community contributions

Contributors can propose tasks, prompts and genre challenges, contribute reference material and annotations, review flagged outputs and run listening sessions. Contributions improve coverage and datasets; they never change how votes are weighted.

The community meets on [Discord](https://discord.gg/XmbGCnyQmA): ask questions, propose briefs and tasks, report problems and follow what changes.

## Core proposition

> [!NOTE] Summary
> An independent, community-powered ecosystem for exploring and advancing musical intelligence. Its flagship benchmark compares open-weight and proprietary systems through task-specific evaluation, calibrated automated metrics and human listening, and measures how effectively AI helps people create, understand and shape music. Around it, an open catalog, community, data and research make that evidence useful and keep it honest.
