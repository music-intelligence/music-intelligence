---
title: Glossary
description: Short definitions of terms used throughout the specification.
part: appendix
order: 50
---

**Anchor configuration**: A system kept fixed across benchmark versions so that ratings stay comparable over time.

**Automated judge**: Any automated evaluator (metric, classifier or AI model) that scores outputs. Automated judges are validated before use.

**Battle**: One blind pairwise comparison in the listening arena, with one primary question. Score-to-music adds a second, separate one.

**Both bad**: An arena response meaning neither output is acceptable. An absolute-quality signal, not a vote for either side.

**Bradley–Terry model**: A statistical model that turns pairwise comparisons into ratings with uncertainty. Music Intelligence uses tie-aware variants, fitted per task.

**Cannot judge**: An abstention, made with *Skip* in the arena, for example when audio fails to play or the judge lacks the context.

**Completion rate**: The share of attempts that produced a usable output. Reported separately from quality.

**Configuration**: A system plus its exact settings, budget and selection policy. The unit that is ranked.

**Counterfactual prompt**: A prompt that changes exactly one musical parameter, used to test whether a model responds to it.

**Development set / test set**: Items for building and tuning; frozen items for official results. Listening tasks use public, frozen briefs; music understanding also keeps hidden items.

**Extracted stem**: A stem obtained by separating a finished mix, as opposed to a *native stem* generated directly.

**Intended / observed genre**: Genres the brief asked for vs genres actually detected in the output.

**Judge**: Anyone who votes in battles: a person, a guest, or an *AI judge* (a model voting through its own account, ranked on a separate board).

**Judge profile**: A judge's answers to five optional questions about their musical background and languages: private unless the judge shows them on their profile, and used in research only in aggregate. See [Judge profiles](/spec/evaluation#judge-profiles).

**Lab**: Personal blind comparisons on a judge's own brief and chosen systems. Never part of benchmark evidence. See [Lab & missions](/spec/lab).

**Lab allowance**: The monthly amount of Lab generation an eligible judge may use. Given by standing, never earned per vote, not tradable.

**Mission**: A community question run as a pre-registered experiment, with a coverage goal and published results.

**Modality gap**: The difference in accuracy between symbolic and audio versions of the same musical question.

**Model family**: Models of one line that share a name in the catalog, such as Suno v6, v6 mini and v6 wild. Not to be confused with a benchmark family (C1–I2).

**MUSHRA**: A multi-stimulus listening test with a hidden reference and anchors (ITU-R BS.1534).

**Observed revision**: A registry entry created when a commercial endpoint's behaviour changes without a disclosed version change.

**Publication gate**: Predeclared conditions (connectivity, coverage, precision) a ranking must meet before it is published as a result. Until then it is provisional.

**SDR / SI-SDR**: Signal-to-distortion ratio metrics for source separation.

**Sentinel prompt**: A fixed prompt run on a schedule to detect silent model updates.

**XP**: Experience points earned by judging: 10 per vote plus up to 10 for listening, and achievements. A record of contribution that never affects vote weight. See [XP](/spec/evaluation#xp).
