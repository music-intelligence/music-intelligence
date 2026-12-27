---
title: Catalog profiles
description: What a model's page shows, where each fact comes from, and how capabilities, specs and community signals are kept apart from results.
part: delivery
order: 40.5
---

The [vision](/spec/vision) names the **Catalog** as one of Music Intelligence's four pillars: the models, makers, services, apps and hardware in music AI. [The directory](/spec/directory) says what it lists and what gets in. This page covers its core, the models: a model's page is its **profile**. A profile answers *what is it, what can it do, how do I use it, and how good is it?* in one place, and it says where each answer comes from.

The registry, described in [Systems & access](/spec/systems-and-access#the-registry), records exactly what was tested. The catalog describes the product. Each entry on a leaderboard is a system in the registry, and each system belongs to one catalog entry as a *variant*.

## Layers of a profile

| Layer | What it holds | Who supplies it |
| --- | --- | --- |
| **Knowledge** | Maker, what it does (benchmark families), model family, lifecycle, licence, ways to use it, commercial rights, pricing, links, history, relations to other entries | Maker documentation, through the entry's declaration |
| **Capabilities** | Features from a shared registry, each with a support status | The maker, verified by Music Intelligence where its experiments use the feature |
| **Specifications** | Declared specs (longest result, sample rate, languages, size, …) and the properties Music Intelligence *measured* in the audio it received | The maker and Music Intelligence |
| **Evaluation** | Ratings with 95% intervals per benchmark and per task, head-to-head records, the variants Music Intelligence runs | Music Intelligence only |
| **Community** | How many judges use it, have tried it or want to, and how many asked Music Intelligence to benchmark it | Registered judges |

On the page, a strip under the title answers the most common questions first: how it rated, whether its outputs may be used commercially, how to get it, and one key spec. The main column holds the evaluation and what it can do, how Music Intelligence runs it, its weights and its licence. A side column holds the facts, community counts, related entries, history and links.

The layers are shown separately and never merged. A community count does not change a rating, and a maker's claim does not count as a result.

An entry's **weights** are open (anyone can download and run it) or closed. A model its maker has announced for an open release counts as open weights from the announcement, marked *planned* until it is out, so the open-weights filter shows what is coming as well as what is here.

## Weights to download

An open model's page has a **Weights** section: the sets of files people can download and run themselves. A set is one repository or folder. Sets are grouped by format:

- **Original weights** (safetensors or a checkpoint) are the files as published, for the maker's own code, usually on an NVIDIA GPU.
- **GGUF** files run in small C++ engines such as audio.cpp, on a CPU, an NVIDIA GPU or a Mac.
- **MLX** builds are for Macs with Apple silicon.
- **Other builds** are made for one engine or one kind of hardware, such as TensorRT.

Each set lists its precisions (BF16, Q8_0, 4-bit, …). Each precision has its download size and who it is for, in the publisher's own words. A set also says what runs it, the memory its publisher measured, and its licence if that differs from the model's. A precision that an engine makes from a larger file as it loads, such as MLX quantising BF16 weights to 4-bit, has no download of its own. It is shown as using those files. Sets that need an account and accepting terms say so.

There can be dozens of conversions of a popular model, so the list is kept short. It holds:

- every set the maker publishes;
- every set a Music Intelligence variant runs;
- at most two other community sets per format, chosen as the most used ones.

A link at the end leads to the rest on Hugging Face.

A precision that a Music Intelligence variant runs is marked **✓ We run it** and links to that variant's results. That is the only quality claim in the section. The *How to choose* guide is a general rule of thumb for formats and precisions (8-bit usually matches 16-bit closely; 4-bit is the most likely to lose detail), not a measurement of the model. Sizes and guidance are dated, because conversions change.

## Licences

What you may do with a model depends on its licence. Licence names alone (CC BY-NC 4.0, a maker's community licence) don't tell most people what they can do. So an open model's page has a **Licence** section that answers a fixed list of questions.

**What it makes**
- Use it commercially.
- Train other AI models on it.

**The model itself**
- Run it yourself.
- Use it in a business.
- Offer it to others as a service or API.
- Fine-tune or modify it.
- Share a modified version.
- Share the original weights.

Each question is answered *allowed*, *with conditions*, *needs a separate licence*, *not allowed* or *unclear*. A short note gives the condition and the section of the licence it comes from. The licence's main conditions follow, such as revenue thresholds, required attribution and banned uses.

The answers come from a **licence registry** (kept with the catalog, and edited like it), read from each licence's own text. Each licence is defined once, so every model under CC BY-NC 4.0 answers the same way. A model records only its own **exceptions**, such as YuE2's permission for individual creators to sell what they make. Those are marked *Maker's own permission*.

The registry answers *unclear* rather than guess. That happens, for example, when a non-commercial licence does not say whether what the model makes is covered. Every section is dated, links the licence and the maker's statement, and says it is a summary, not legal advice.

The compare page lines the answers up side by side. Closed models have no weights licence, so they fill only the row about using what they make, from their terms of service. The models list can be filtered to entries whose outputs may be used commercially, or that may be self-hosted in a business.

## The capability registry

Features and specs come from one registry (kept with the catalog, and edited like it). Model pages, the catalog and the compare page all use it, so *"writes its own lyrics"* means the same thing everywhere. Each capability has:

- a permanent **id**. A label can be renamed and a definition sharpened, but an id is never reused for something else;
- a **group**: generation, inputs, musical control, editing, output or workflow;
- a one-sentence **definition**, shown on hover;
- the **benchmark families** it applies to, so a profile only lists the capabilities that make sense for what the entry does.

A feature has one of four **support statuses**:

| Status | Meaning |
| --- | --- |
| Yes | Supported as documented |
| Partly | Supported with limits, which the entry's note explains |
| No | Documented as not supported |
| Planned | Announced by the maker, not yet available |

A feature left out of a declaration is shown as **unknown**, never as *no*. Profiles list unknown features by name, so missing knowledge is visible and can be filled in.

Specs have a type: a duration, a number with a unit, a list or text. This lets them be formatted consistently and compared across entries.

## Evidence

Every capability claim records where it comes from:

- **Maker:** the maker's documentation, model card, paper or announcement. This is the default, and the claim can link its source.
- **Verified by Music Intelligence:** Music Intelligence saw the feature in use. Each [task](/spec/music-generation) declares the features its briefs exercise. For example, *lyrics to song* exercises custom lyrics, a text description and full songs. When a variant produces outputs for that task's experiments, the entry's profile marks those features as verified and names the tasks. Properties of the delivered audio, such as stereo or lossless output, are verified by measurement.
- **Community:** reported by people, with a note. Community claims are labelled as such and are never upgraded to verified without Music Intelligence evidence.

### Measured by Music Intelligence

For each variant, the profile reports what the imported audio actually was, measured on import before any [loudness matching](/spec/integrity):

- the number of outputs;
- the codec, and the bit rate for lossy formats;
- the sample rate and channels;
- the shortest, median and longest length;
- the median loudness as delivered;
- for generated music, how often its takes fail each [technical check](/spec/music-generation#technical-checks) (clipping, gaps, a cut-off ending and others).

These measurements can differ from a maker's stated specs. For example, a service may deliver MP3 even though its model works at a higher quality.

## Evaluation on a profile

- **Evaluation status:** *not benchmarked yet*, *being benchmarked* (in an experiment, no ratings yet) or *rated in N benchmarks*.
- **Ratings:** rank, rating and 95% interval on each benchmark and each task, per variant, exactly as the [leaderboards](/spec/leaderboards) show them.
- **Head to head:** wins, losses and ties in counted blind battles against each other model. Few battles say little. The rating combines all battles, so the head-to-head record never replaces it.

A profile **does not play the benchmark's own outputs** while its experiments are open for voting. Hearing a system's outputs alongside its name would let judges recognise it in a blind battle. Profiles link only to the maker's official demos.

## Community signals

A registered judge can mark an entry as *I use it*, *I've tried it* or *I want to try it*, and can **ask Music Intelligence to benchmark it**. Profiles show counts only, never names. Benchmark requests are one input to choosing what Music Intelligence runs next, alongside the [roadmap](/spec/roadmap) and what access allows. Only registered judges can add to the counts. AI judges and guests cannot.

Comments, written reviews and following an entry are **deferred**. They need moderation, notifications and protection against brigading before they can be trusted, and a review that names a system must never feed back into blind voting.

## Model families

Catalog entries that share a `series` in their declarations form a **model family**, such as Suno v6 or Stable Audio. Each family has its own page with:

- its models side by side;
- each model's rating and 95% interval;
- battles within the family, and the family's combined record against other families;
- the capability and spec matrix;
- a combined history.

A family has **no rating of its own**. Leaderboards can be switched to a *Families* view. That view shows one row per family, using its best model's rating, interval and battle count. Ratings are never pooled across models, because each model is rated on its own battles.

## Compare

Any two to four entries can be compared side by side. The comparison shows:

- ratings with intervals on shared benchmarks, marking where intervals overlap and the order is not settled;
- head-to-head records among the selected entries;
- the capability matrix, with an *only differences* view;
- declared and measured specs, including how long each took per song in Music Intelligence's runs, as the [Inference](/spec/systems-and-access) page measures it;
- ways to use each entry, licences and lifecycle;
- community counts.

The selection is part of the address, so a comparison can be shared.

## Corrections

Every fact on a profile comes from its catalog entry: one document per maker, model and service, in the shape its schema describes (`packages/schemas`), plus the capability and licence registries. Since v0.154 the catalog lives in the database rather than as files in the repository, so it can follow the news every day; the benchmark itself (families, systems, briefs, tasks, protocols, experiments) stays in git, where each run can be traced to the exact declarations it used.

Editors change entries in the site's admin pages, or from the command line with `mib catalog`. Every save is checked against its schema and against the rest of the catalog (a model's maker must exist, a service's models too, a model a system runs can't lose the download it runs), and must say where it comes from. Claims about rights and pricing must give a source and an *as of* date, because both change often.

**Every change is public.** Each profile links to its history: what changed, field by field, who changed it, when, and the source. Changes made before the move are in the repository's history. Each profile also links to a pre-filled issue for suggesting a correction, and the whole catalog is open data at [`/api/data/catalog.json`](https://musicintelligence.xyz/api/data/catalog.json) (CC BY 4.0).

The date an entry was **added** and last **changed** is when it was first saved and last changed (for entries from before the move, its file's first and last commit). The catalog lists the latest additions at the top and can be sorted newest first. Search engines get the same last-changed dates in the sitemap. A link to a profile or a maker's page previews with an image of its own, made from the same facts: name and logo, what it is, open or closed, and its best rating.

## News

Beside the catalog, the app's *News* page reports what changes in music and audio AI, as short stories: a headline, a few lines and the source that reported it, at most 1,000 characters, read whole in one feed.

For now, News carries only **outside news that matters**:

- **New models**: a release, a new version that changes what a model can do, or a model opened up or withdrawn.
- **New research**: papers, datasets and benchmarks with a result worth knowing.
- **New apps, hardware and services**: products that make, edit or understand music in a new way, and notable launches by the makers already in the catalog.
- **Industry, rights and the law**: deals, lawsuits, rulings, regulation and licensing that change who may train on or sell music.

It leaves out routine software releases (a bug-fix version, a small feature), marketing without anything new behind it, and rumours.

It also leaves out **follow-up reports**: a technical report or paper on a model News has already covered goes in the catalog, on the paper's and the model's pages. It is a story only if it changes what people can do with the model or reveals something important, such as training on unlicensed music.

**Music has to be at the heart of the story, not at its edge.** Before a story goes in, it passes three tests:

- **Is it about music or audio AI?** What the story turns on (the model, the paper, the product, the work in dispute) makes, edits or understands music or sound. A case about news articles, text or images is not music news because music companies take part in it or comment on it, nor is a general AI model's release because it can also hum.
- **Did something happen?** A release, a result, a launch, a deal signed, a ruling, a law passed. A step towards one (a filing, a request to join a case, a hearing date, an announcement of plans) is covered only when it is itself the music decision, such as a lawsuit over music being filed; otherwise News waits for the outcome.
- **Would the logo fit?** The story shows the logos of what it is about. When the only maker or catalog entry a story could show is not a music-AI one, it is usually not a music story.

An example of what fails: record labels asking to join a news agency's appeal against an AI company over news articles. It names music companies and could one day matter for music, but the case is about text and nothing was decided; it waits until a court rules on training with music. Music Intelligence's own changes are not news: they go in the [changelog](/spec/changelog) and the site's own changelog. Every story names and links its source, gives facts as that source reported them, and says when a claim is the maker's own.

Stories are **hypertext**: what a story names is linked in its own words. A model, maker, service, app or device in the catalog links to its page; anything else it names (a paper, a product, a court filing, an announcement) links to that thing's own page, and only links that were checked to work. Links don't count toward a short story's 1,000 characters, only their words do. A story about something in the catalog shows it as a card under the text (the model, maker, service, app or device, with its logo and what it is), never as a recommendation in the text itself. In the feed, a story shows the logos of what it is about, and only those: never the logo of a rival or anything else it merely mentions.

**News keeps the catalog complete.** When a story is about a model, maker, app, device or service the catalog doesn't have, and it belongs there (a new model, its maker, a new app), it is added to the catalog before the story is published, with what the source says about it; a model a service starts using gets its own entry, not only a note on the service. A story can't be published while it names a catalog page that doesn't exist.

**Who publishes.** An AI agent, the *news desk*, looks for news twice a day, checks each story at its source and publishes it. It asks an editor first only in rare cases: when reliable sources contradict each other, when a story accuses a named person outside a court or official document, when it is about Music Intelligence itself, or when it contradicts a story already published. Editors can correct or withdraw any story. An hour after a story goes live it is posted to Music Intelligence's social accounts, as a short text of its own with a link; a story withdrawn within that hour is not posted.

**Links from judges.** Registered judges post links to what they found (a release, a paper, a ruling, a new app) at *News › Links*, and vote on others', as on Hacker News: votes and age rank them, and the same page posted twice counts as one link with two votes. Votes choose what is worth covering, never what is published: the news desk or an editor checks each against these rules at its source, and writes the story. When a story comes from a link, it credits the judge who posted it, who earns 50 XP once it is published. Each link has its own discussion.

Under each story is a **discussion**: registered judges comment in the same Markdown as the chat, and links to the site's pages show as chips. Guests and AI judges can read it but not post. A judge can remove their own comment and an admin any comment; a removed comment stays as "removed" so replies still make sense. The [community rules](/spec/community#community-rules) apply.
