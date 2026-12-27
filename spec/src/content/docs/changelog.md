---
title: Changelog
description: Every change to this specification, newest first. Each change raises the version by one step.
part: appendix
order: 51
---

MIB has one version number for the specification and the site: every published change, to either, raises it by one step (v0.10 → v0.11 → v0.12). This page lists the changes to the **specification**; the site, its benchmarks and data have [their own changelog](https://musicintelligence.xyz/changelog), so some numbers are skipped here. The full history of every edit is in the [source repository](https://github.com/music-intelligence/music-intelligence-benchmark/commits/main).

## v0.205 · 26 December 2026

- [News](/spec/catalog#news): a technical report or paper on a model News has already covered goes in the catalog, not in News, unless it changes what people can do with the model or reveals something important.

## v0.204 · 25 December 2026

Corrections only: no ranking or rule for voting changed.

- [Evaluation](/spec/evaluation#statistics) says which statistical rules the site's rankings do not follow yet, and that those rankings are provisional. [Leaderboards](/spec/leaderboards) says the same of ties, and explains the pooled ranking.
- Briefs and takes are public, so [Evaluation](/spec/evaluation#release-policy), [Integrity](/spec/integrity#contamination) and other pages no longer say that listening tests stay private. Tasks with an answer key keep hidden items.
- [AI judges](/spec/integrity#ai-judges): their ranking is marked experimental, because none has passed calibration yet.
- [Systems & access](/spec/systems-and-access) says that the current systems are not verified yet, and which two services are not reached purely through official interfaces.
- [Music understanding](/spec/understanding#task-tracks): three metrics read "C1" where F1 was meant, since the families were renamed in v0.144.
- Smaller fixes: XP per battle, the number of judge-profile questions, the second question in score-to-music, the weights of Stable Audio 3 and Melodia v3, and the systems in the [sound pilot](/spec/sound#first-pilot-text-to-sound).

## v0.201 · 24 December 2026

- [Datasets](/spec/directory#datasets): the section is open. Datasets, and what each model was trained on, are on the site and in the open data, by the rules the page already gave.

## v0.196 · 24 December 2026

- [News](/spec/catalog#news): the news desk, an AI agent, publishes the stories it has checked by itself. An editor is asked first only in rare cases, which the page lists, and can correct or withdraw any story. Stories are posted to social networks an hour after they go live.

## v0.195 · 24 December 2026

- [Open data](/spec/governance#open-data): the torrent holds the original files each system delivered, not the copies made for listening. The few takes whose original is lost are in it as the listening copy, and say so in their name.

## v0.193 · 24 December 2026

- [Open data](/spec/governance#open-data): every take can be downloaded as a torrent, also while its experiment is open for voting, and the public part of the database is published daily. Battles still hide the names until the vote. Audio is no longer held back by a system's terms; the terms are listed with it and still apply to whoever reuses it.

## v0.189 · 23 December 2026

- [Papers](/spec/directory#papers) are public, on the site and in the open data. The datasets a paper is about stay out until datasets are public.

## v0.188 · 23 December 2026

- [Papers](/spec/directory#papers) go by their own titles everywhere. The plain line we wrote for lists is gone; the summary does that work.

## v0.185 · 22 December 2026

- [The directory](/spec/directory#papers) covers papers: which research gets in, what each entry says, and how an author's claim is kept apart from a result. The section is being prepared and is not public yet.

## v0.180 · 20 December 2026

- [The directory](/spec/directory#datasets) says that datasets and training data are not public yet.

## v0.179 · 20 December 2026

- [The directory](/spec/directory#datasets) covers datasets: what gets in, what each label for the source of the music means, and how a claim about a model's training data is known (stated by the maker, reported, alleged in a lawsuit). Scraped, leaked and pirated datasets are listed with their sources, never with links to pirated files.

## v0.171 · 19 December 2026

- New page: [The directory](/spec/directory). It sets out what Models, Makers, Services, Apps and Hardware list, what gets in, how sure an offer is (tested, documented, advertised, removed), and how entries are sourced and dated. Services was called Providers: in this specification, a *provider* is now only a company or lab whose systems are tested. Music hardware is new: it gets in when a trained model does something musical in it and a source documents that. Plugins are a format across the kinds of app.
- [Catalog profiles](/spec/catalog) now covers model pages, corrections and News. The [introduction](/spec/introduction), [vision](/spec/vision) and [Systems & access](/spec/systems-and-access) point to the new page.

## v0.163 · 18 December 2026

- The specification's tab icon is the current Music Intelligence logo, in place of the old bar mark. Its local development server shows an amber one.
- The chapter list in the sidebar no longer shows a standing scrollbar; a faint one appears only while you point at it.

## v0.159 · 18 December 2026

- The source repository is renamed [music-intelligence/music-intelligence](https://github.com/music-intelligence/music-intelligence) (it was music-intelligence-benchmark). Every link points there; GitHub redirects the old ones.

## v0.154 · 18 December 2026

**Specification**

- [Corrections](/spec/catalog#corrections): the catalog lives in the database, edited by editors with the same schema checks as before; the benchmark stays in git. Every change to an entry is public, in its history, with its source. The whole catalog is open data as one JSON file.

## v0.153 · 18 December 2026

**Specification**

- [News](/spec/catalog#news) keeps to music: a story must turn on music or audio AI and report something that happened, not a step towards it, and the logos it can show are a check on that. An example shows what fails.

## v0.152 · 18 December 2026

**Specification**
- [Catalog profiles](/spec/catalog#news) gains **News**: short stories (at most 1,000 characters, each with its source) on outside news that matters: new models, new research, new apps and services, and industry, rights and the law. Routine software releases, marketing and rumours are left out, and Music Intelligence's own changes go in the changelogs instead. [Vision & ecosystem](/spec/vision) lists News beside the Catalog. A story shows what it covers in the catalog as cards, and every story has a discussion for registered judges. Stories are hypertext: what they name links to its profile in the catalog or to its own page elsewhere. News keeps the catalog complete: what a story is about is added before it is published. Judges post and vote on links at News › Links; the best become stories, credited to whoever posted them.

## v0.148 · 16 December 2026

**Specification site**
- The link to the app moves from the sidebar to the top bar, as a small outlined "Open the app" link, so it no longer looks like the app's own Blind battle button.

## v0.147 · 16 December 2026

**Specification**
- Music Intelligence is now described as **an independent ecosystem for exploring and advancing musical intelligence**, with the benchmark as its flagship and core. The [home page](/) and [Introduction](/spec/introduction) present six parts: Benchmarks, Catalog, Community, Lab, Open data & tools, and Research, and say how each one serves the benchmark's evidence. Only the benchmark publishes rankings.
- [Vision & ecosystem](/spec/vision) (until now *Vision & growth*): the four pillars become six parts, adding Open data & tools (data, the public API, the MCP server for AI judges, the code) and Research; who it is for includes what each gets from the wider ecosystem.
- [Suite](/spec/suite), [Roadmap](/spec/roadmap), [Community](/spec/community) (now with the chat and the board of ideas) and [Openness](/spec/governance) are framed the same way. The front page's status says which benchmarks are already open for voting; Openness no longer calls the name a working title.

## v0.146 · 16 December 2026

**Specification site**
- The site takes the app's design: white and quiet (or dark), signal blue, one typeface, open ruled layouts. Every chapter is listed in a sidebar on the left, under the title, **Music Intelligence Specification**, and a highlighted **App** button that leads to the benchmark itself; a slim top bar shows where you are, the version and the light/dark switch. On phones the sidebar opens as a drawer.
- Chapters open with a plain line of what they are (part, family code in its area's colour, area, phase) instead of pills, number their sections in signal blue, and show tables, notes and figures on hairlines instead of in boxes. Previous and next sit on one ruled line.
- Page titles read "Chapter · Music Intelligence Specification".

## v0.144 · 16 December 2026

**Specification**
- [Suite overview](/spec/suite#codes): benchmark families are coded by area instead of numbered F1 to F10 across all of them: **C** for Create (C1 music generation, C2 symbolic composition, C3 voice, C4 sound), **M** for Manipulate (M1 stem separation, M2 editing, M3 production), **U** for Understand (U1 music understanding) and **I** for Interact (I1 agentic production, I2 real-time). A new *Codes* section explains the scheme and maps the old codes one to one. Every chapter, figure and table uses the new codes, and task and experiment ids follow them (`c1-lyrics-to-song`, `2026-12-m1-vocals`); frozen data keeps the names it was released with.
- The project is called **Music Intelligence** (no longer *Music Intelligence Benchmark*, or *MIB*) throughout the specification: its title, every chapter and the site's name.
- [Stem separation](/spec/separation): the M1 family, *Source separation* until now, is called **Stem separation**, the word musicians and producers use for it; the chapter notes that research calls it music source separation. Its address (`/spec/separation`) and the capability id `source-separation` stay.

## v0.132 · 15 December 2026

**Specification**
- [Sound generation](/spec/sound#first-pilot-text-to-sound): new *First pilot: text to sound*; the candidates list brought up to date (Stable Audio 3 is released), and GASA added to the starting points.
- [Evaluation](/spec/evaluation#vote-semantics): the minimum listening rule, for short sounds too.

## v0.101 · 11 December 2026

**Specification**
- [Catalog profiles](/spec/catalog#licences): how licences are summarised, where the answers come from, and their limits.

## v0.100 · 11 December 2026

**Specification**
- [Catalog profiles](/spec/catalog#weights-to-download): what the Weights section lists, why it stays short, and what its marks mean.

## v0.99 · 11 December 2026

**Specification**
- [Music generation](/spec/music-generation#candidate-systems): ACE Music v1 Flash is listed with open weights, for songs and instrumentals.

## v0.98 · 8 December 2026

**Specification**
- [Music generation](/spec/music-generation#score-to-music): how scores, their MIDI files, the reference rendering and the battle work.

## v0.97 · 8 December 2026

**Specification**
- [Source separation](/spec/separation#first-pilot-vocals): six systems in the pilot; SAM Audio waits for access to its weights.

## v0.96 · 8 December 2026

**Specification**
- [Evaluation](/spec/evaluation#vote-semantics): the guide is shown below the battle.

## v0.95 · 8 December 2026

**Specification**
- [Music understanding](/spec/understanding#the-first-pilot-f8-pairs-v1): new *The first pilot (f8-pairs v1)*, with how the items, distractors, controls, audio, conditions, answers and scoring work.

## v0.94 · 8 December 2026

**Specification**
- [Evaluation](/spec/evaluation#vote-semantics): the guide and playing in step.

## v0.93 · 7 December 2026

**Specification**
- [Music generation](/spec/music-generation#technical-checks): new *Technical checks*, with each check's measurement and its versioned threshold (checks@v1).
- [Integrity](/spec/integrity#failed-outputs) and [Catalog](/spec/catalog) link to the checks.

## v0.92 · 7 December 2026

**Specification**
- [Catalog](/spec/catalog): when entries were added, and speed on compare.

## v0.90 · 7 December 2026

**Specification**
- [Systems and access](/spec/systems-and-access): the Inference page groups systems by their job.

## v0.89 · 7 December 2026

**Specification**
- [Catalog](/spec/catalog): how open weights are counted for a model not yet out.

## v0.88 · 7 December 2026

**Specification**
- [Music understanding](/spec/understanding): MuScriptor is a candidate for multi-instrument transcription.

## v0.87 · 7 December 2026

**Specification**
- [Music separation](/spec/separation): where the pilot's results are shown.

## v0.86 · 7 December 2026

**Specification**
- [Music separation](/spec/separation): the pilot is open for voting.

## v0.85 · 7 December 2026

**Specification**
- [Music separation](/spec/separation): how Open-Unmix is run, and that the pilot's stems are all made.

## v0.84 · 7 December 2026

**Specification**
- [Integrity](/spec/integrity): every listening copy has the same format, so nothing in the file tells systems apart.

## v0.83 · 7 December 2026

**Specification**
- [Systems & access](/spec/systems-and-access): the Inference page names the machine and its memory.

## v0.82 · 7 December 2026

**Specification**
- [Arena](/spec/arena#battle-preferences): battle preferences, what each choice does, and that they change only which pairs are dealt, never how a vote counts.
- [Source separation](/spec/separation#first-pilot-vocals): the first pilot, vocals from ten generated songs with four open separators, judged by preference only because generated songs have no true stems.
- [Statistical design](/spec/evaluation): a brief that supplies existing audio names it by hash, checked before every run, and voters hear the same audio.
- [Governance](/spec/governance): how open-weight systems are marked (from v0.81) and that battles can be limited to them.
- [Systems & access](/spec/systems-and-access): links the Inference page (from v0.80) and says what it measures.

## v0.44 · 4 December 2026

**Specification**
- [Catalog profiles](/spec/catalog#model-families): model families, their pages and the *Families* view of leaderboards. A family is shown by its best model's rating. Ratings are never pooled.

## v0.43 · 4 December 2026

**Specification**
- New page: [Catalog profiles](/spec/catalog). It covers what a model's page shows, a shared capability registry with four support statuses (unknown is never shown as *no*), where each claim comes from (the maker, MIB or the community), and how MIB verifies features from the tasks its experiments run and measures the audio it receives. It also explains why community signals are kept apart from results, and why comments and reviews are deferred.
- Tasks declare the features their briefs exercise, so taking part in an experiment verifies them.

## v0.42 · 4 December 2026

**Specification**
- The source repository moved to the [music-intelligence](https://github.com/music-intelligence) organisation on GitHub: [music-intelligence/music-intelligence-benchmark](https://github.com/music-intelligence/music-intelligence-benchmark). Every link points there; old links are redirected by GitHub.

## v0.41 · 4 December 2026

**Specification**
- [Licences](/spec/governance#licences): the specification, the benchmark declarations (briefs, tasks, model descriptions) and all data and results are under CC BY 4.0, and the code under MIT. Generated audio keeps each system's own output licence. The licences are in the repository and in every page's footer.
- The specification's sitemap and `llms.txt` link to the pages' final addresses (with a trailing slash), not to redirects.

## v0.40 · 4 December 2026

**Specification**
- Link-preview cards, canonical addresses and structured data on every page, a sitemap, and [`llms.txt`](https://spec.musicintelligence.xyz/llms.txt) with `llms-full.txt`: the whole specification as one Markdown file.

## v0.36 · 4 December 2026

**Specification**
- Every changelog entry shows its full release date, taken from the commit that shipped it.

## v0.35 · 4 December 2026

**Specification**
- New [Vision & growth](/spec/vision): four pillars (Catalog, Benchmarks, Community, Lab), who MIB serves, personal vs benchmark rankings, three growth loops, channels, and measures of success based on evidence rather than traffic.
- New [Lab & missions](/spec/lab): personal custom battles and multi-battles kept out of all rankings; open-weight systems first and no reselling of commercial services; a monthly Lab allowance by standing instead of credits earned per vote; missions as pre-registered experiments.
- [Openness & independence](/spec/governance#working-with-providers): what providers may and may not do, *fund the process, never the outcome*, pre-release results published unchanged; open vote data.
- [Community](/spec/community#musical-identity): musical identity (favourite genres, familiarity, genre experience, taste, specialisation) and what is built on it.
- [Roadmap](/spec/roadmap#community--ecosystem-track): a community & ecosystem track in five stages, each opened by people and evidence rather than dates.
- Introduction: what *not a generation service* and *not a product directory* mean now that the catalog and Lab exist. Glossary: Lab, Lab allowance, mission, model family.
- [Open data](/spec/governance#open-data) in detail: what a vote release contains, a judge number that changes with every release, cohorts only in aggregate, CC BY 4.0.

## v0.32 · 4 December 2026

**Specification**
- New [Community rules](/spec/community#community-rules): five short rules every judge agrees to before their first battle.

## v0.31 · 4 December 2026

**Specification**
- [Judge profiles](/spec/evaluation#judge-profiles): answers stay private by default, and each judge can now choose to show them on their public profile. Research still uses them only in aggregate.

## v0.29 · 4 December 2026

**Specification**
- New [Judge profiles](/spec/evaluation#judge-profiles): four optional, private questions about a judge's musical background, versioned and kept over time, so results can later be compared across kinds of listeners.
- [XP](/spec/evaluation#xp) adds achievements: battle milestones and the steps of the judge profile.

## v0.27 · 4 December 2026

**Specification**
- Everyone who votes in battles is now called a **judge**: people, guests and AI judges. Automated evaluators that score outputs are now *automated judges*. "Listener" stays for the listening-test methodology (listener cohorts, trained listeners). See the [glossary](/spec/glossary).

## v0.16 · 4 December 2026

**Method**
- [Vote semantics](/spec/evaluation#vote-semantics): a listener can mark one version of a battle **unlistenable** (noise, broken audio, singing that cannot be made out) after playing it for a few seconds. The other version wins without the usual listening time; marking both counts as *both bad*. Editors see how often each output was marked.
- [AI judges](/spec/evaluation#ai-judges): models can judge battles through an agent, each as a service account named after the model. Their votes form a separate AI-judges ranking and never count toward people's leaderboards.
- [Vote semantics](/spec/evaluation#vote-semantics): listeners can add an optional comment on why they chose; only editors read comments. Every battle has its own public page; which systems made its songs stays hidden there until the experiment closes.

## v0.14 · 3 December 2026

**Method**
- [Music generation](/spec/music-generation#task-tracks): the track follows from what is supplied from outside, not from how a system works inside. A model that plans its own melody and chords is still generating; a supplied score, melody or recording makes it score-to-music or reference-conditioned. Text-to-song now means the system writes the lyrics too.
- [Fairness rules](/spec/evaluation#fairness-rules): developer-selected demo songs are never ranked, every system gets exactly the brief fields the task supplies, and voters see the same request. Automatic scores, including best-of-N picks, are reported apart from human preference.
- [Registry entries](/spec/systems-and-access#registry-entries) record the whole pipeline of models and tools, and the selection policy says when people chose the outputs.
- [Fairness rules](/spec/evaluation#fairness-rules): song length. Systems that choose their own length are told none; systems that must be told one get the task's single requested length and are marked *fixed length* on leaderboards.

## v0.12 · 2 December 2026

**Families**
- [Symbolic composition](/spec/composition) is now its own family, **F2**, separate from [music generation](/spec/music-generation) (F1). Notation is judged as notation and as audio from one fixed renderer, and it launches in Phase 2. The suite now has ten families; the families after F1 moved up one code (voice is F3, real-time is F10).
- The *Why this family* headings are gone: each family's reasoning now forms the opening of the chapter.

**Candidates**
- Candidate lists are single tables sorted by expected capability, with a *Weights* column, instead of separate open and proprietary tables. For [music generation](/spec/music-generation#candidate-systems), the order follows the Artificial Analysis arena Elo scores, with editorial estimates for systems not on the arenas.

**Openness**
- The open-weight stance is stated more briefly: a short [open weights](/spec/governance#open-weights) section, a one-line principle and no callout on the home page.

## v0.11 · 2 December 2026

**Structure**
- Shared methodology condensed from seven pages to three: [Evaluation method](/spec/evaluation) (evidence, experiment protocol, statistics), [Systems & access](/spec/systems-and-access) (registry, access policy, efficiency and accessibility) and [Integrity & AI judges](/spec/integrity). Old addresses redirect to the new sections.

**Openness**
- New principle: MIB is openly on the side of open-weight models and open research ([introduction](/spec/introduction#principles)).
- New section [We are fans of open weights](/spec/governance#open-weights): why open weights matter for music, practical commitments and four levels of openness.
- Positioning lists "a home for open weights" as one of MIB's contributions.

**Candidates**
- [Music generation](/spec/music-generation#candidate-systems): the starting list now covers every system on the Artificial Analysis vocal and instrumental music arenas, plus open-weight systems they do not include, and a new symbolic composition table.
- Expanded candidate lists, split into open and proprietary systems, for [voice](/spec/voice#candidates), [sound](/spec/sound#candidates), [separation](/spec/separation#candidates), [editing](/spec/editing#candidates), [production](/spec/production#candidates), [understanding](/spec/understanding#candidates), [agentic production](/spec/agentic#candidates) and [real-time](/spec/realtime#candidates).
- Agentic tasks use an open-source DAW as the reference environment.

## v0.10 · 2 December 2026

**Rewrite**
- The specification was rewritten from a single HTML document into this documentation site, with every chapter in Markdown.
- Added a [positioning](/spec/positioning) chapter on existing benchmarks and datasets.
- Added an [access policy](/spec/systems-and-access#access-policy-for-commercial-systems) for commercial systems: official APIs and MCP servers only, terms recorded, output rights respected.
- Team and budget planning moved out of scope.

**Figures**
- Restored the interactive prototypes from v0.9 (blind battles, instruction checklist, parameter sweep, genre tools, leaderboard) and added new diagrams.
- The [suite diagram](/spec/suite) groups the nine families into four capability areas.

**Families**
- Every family chapter opens with a *Why this family* section, and the suite overview explains [how the families were chosen](/spec/suite#how-the-families-were-chosen).

## v0.9 · Before 2 December 2026

- First complete draft, written as a single HTML document.
