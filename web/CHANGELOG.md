<!--
  What changed on the site (musicintelligence.xyz): the web app, the API, the
  benchmarks' runs and data. Shown at /changelog. Changes to the specification
  are in spec/src/content/docs/changelog.md. Both share one version number,
  VERSION in spec/src/lib/nav.ts: each change raises it by one step and gets an
  entry in the changelog it belongs to (or both).
-->

## v0.206 · 27 December 2026

- A model's release date can now be **a month or a year** when no source gives the exact day, such as "Jun 2026" or "2019". The [model list](/models) used to put those models at the very end, as undated. Charts over release date still show only models with an exact day.

## v0.203 · 24 December 2026

- [YuE2-RS-FTW-4.6B v2](/models/ruach-studio/yue2-rs-ftw-4.6b-v2) joins lyrics to song a second time, at 8 bits (Q8_0). Everything else is as in its full-precision entry, so battles can show whether the smaller file costs any quality. Its takes are still to be made.
- Five more open models are set up for the benchmark, each run with its makers' own code: [ACE-Step 1.5 XL Turbo](/models/ace-studio/ace-step-1.5-xl-turbo) (lyrics to song, text to song, native instrumental), [LeVo 2 Large](/models/tencent/levo-2-large) (lyrics to song, native instrumental), [DiffRhythm 2](/models/aslp-lab/diffrhythm-2) (lyrics to song), and [TangoFlux](/models/declare-lab/tangoflux) and [MOSS-SoundEffect v2.0](/models/openmoss/moss-soundeffect-v2.0) in the [sound benchmark](/benchmarks/sound). Their takes are still to be made.

## v0.202 · 24 December 2026

- [OpenAI Sound](/models/openai/sound), the model behind sound generation in ChatGPT and Codex, joins the [sound benchmark](/benchmarks/sound). It has no API, so its takes are made through OpenAI's own Sound plugin for Codex: one call with each brief's exact prompt and length, and nothing edited afterwards. Of its 32 takes, 31 are in; one came back silent and is recorded as failed.
- Benchmark pages now show **how many takes** can be heard in their battles, beside the votes, models and tasks.

## v0.201 · 24 December 2026

- The directory has a new section: [Datasets](/datasets), the collections that music AI is trained and tested on. It opens with 34. Each page says what is in the dataset, where its music comes from, how to get it, and which models learned from it.
- Model pages now say **what a model was trained on**, as far as anyone knows: whether its maker discloses it, and each source with a link, marked as stated by the maker, reported, or alleged in a lawsuit. The [model list](/models) can be filtered by it.
- Both are in the [open data](/data) and in search, and news stories can link to datasets.

## v0.200 · 24 December 2026

- Each news story now gets a post written for social networks, instead of its first sentences. If the story is corrected before the post goes out, the post uses the corrected text.

## v0.199 · 24 December 2026

- Posts about news on social networks say more: they carry the story's opening instead of repeating its headline, and use short links such as musicintelligence.xyz/n/33.
- Link preview images for news, models, makers, papers and judges keep their text clear of the title that X lays over the bottom.

## v0.198 · 24 December 2026

- The [Data page](/data) is **tidier**: downloads come first, as two clear choices (every take, or the public database), with the small CSV files and the API below them.
- Results by experiment fold into one line each, busiest first, and show only systems with votes. Empty rows are gone; what has no votes yet is named in one line.

## v0.197 · 24 December 2026

- **Faster torrent**: peers now get most of the server's upload, and the files the site itself sends for the torrent share a fixed speed, so big downloads don't slow the site down.

## v0.196 · 24 December 2026

- **News is published faster**: an AI agent checks each story at its source and publishes it, and an editor steps in only when a story needs a person's judgement. Links posted by judges can become stories the same way, with the usual credit and XP.
- Each new story is posted to social networks an hour after it goes live.
- Admin › News shows why a draft is waiting, and the editor gets a Discord message about it.

## v0.195 · 24 December 2026

- The torrent with every take now holds **the original files**, as each system delivered them (mostly FLAC), instead of the copies made for listening. The few takes whose original is lost are marked as listening copies.
- Admin › System shows how many of the takes in the torrent are originals.

## v0.193 · 24 December 2026

- **Every take can be downloaded** as one torrent, from the [Data page](/data#downloads), with the public database inside. A new torrent comes out by itself when takes are added or changed, and adding it over the old download fetches only what is new. There is a magnet link and a feed for torrent clients, and the site itself serves the files too, so it works without other peers. Each system's own terms apply to its audio.
- **The public database** as one file, made every day: briefs, systems, takes, rankings, the directory and news, as SQLite or CSV. Accounts and individual votes are not in it.
- Admin › System shows both: the last and next run, the takes in the torrent, its peers and uploads, and a button to run it now.

## v0.192 · 24 December 2026

- **MuseGran** from Xiaomi, an open model for instrumental music, joins native instrumental. It runs on a rented GPU with its own planner, which picks the tempo, key, sections and length from the description. It has no pieces yet.

## v0.191 · 23 December 2026

- The homepage loads less: it no longer downloads the whole catalogue to show two numbers.
- The Papers page no longer says that it lists only new research: older papers are welcome too.

## v0.190 · 23 December 2026

- The Blind battle button stands at the bottom of the sidebar, above your account.

## v0.189 · 23 December 2026

- Papers is open to everyone: a new Directory section with research on music AI, each paper with a summary in plain words, what its authors report and the models and makers it is about. It is in search and the open data too.
- The Directory lists what you can use first (Models, Services, Apps, Hardware), then what is behind it (Makers and Papers).
- The menu on Models has the four areas in columns, each benchmark under its own with how many models do it, as on the home page.
- News has a list of what is new in the Directory: the latest models, services, apps, hardware and papers.
- The lists in the Directory work the same way everywhere. The heading follows the category you pick, the count is out of the whole list, and Clear filters shows as soon as something is filtered. Every filter is in the address, so a link opens the same view. Search ignores accents and punctuation on every list. Picking a category moves down to the list.
- The kinds on top of Services, Apps and Hardware each have a small icon, and so do the contents of Datasets, which only admins see for now.

## v0.188 · 23 December 2026

- Papers (admins only for now) go by their own titles instead of a line of ours. A Detailed view adds the labs, a summary, what the authors report and the links to each paper in the list.

## v0.187 · 22 December 2026

- Directory: each section's number and hover colour now match its illustration, so Hardware is yellow instead of red.

## v0.186 · 22 December 2026

- In blind battles a soft blue light now glows behind the track you are hearing and pulses with its music: it swells as the song gets fuller and jumps with the bass. A and B get the same light, and each song is measured against its own loudest moments, so a louder one doesn't glow brighter. If your device asks for reduced motion, the light stays still.

## v0.185 · 22 December 2026

- Groundwork for a coming Papers section: research on music AI in plain words, with what each paper's authors found and the models, datasets and makers it is about. A list you can search and filter by topic, a page for each paper, and links back from the pages of what it covers. Only the site's admins see it for now.

## v0.184 · 22 December 2026

- Blind battles: the first play or seek now downloads both songs whole, while the one you play goes on. Once they are in, jumping to any point is instant, however far you are from our server. Browsers set to save data skip this and stream as before.
- In vocal-separation battles the arrow keys move all three tracks again.

## v0.183 · 22 December 2026

- Blind battles: pressing play on one version now also loads the other, so switching starts at once on a slow or distant connection. Before, the browser fetched only the other version's first few seconds.

## v0.182 · 21 December 2026

- New in the catalogue: **YuE2-RS-FTW-4.6B v2** from Ruach Studio, the second version of its open model grown from YuE2-3B. It is trained further to remove a hiss in v1's high end; the part that writes the song is unchanged.
- It joins lyrics-to-song as a system of its own, YuE2-RS-FTW-4.6B v2 (BF16), run on a rented GPU with the settings and the decoder its maker recommends for v2. It has no songs yet, and v1's results stay apart.

## v0.181 · 21 December 2026

- Services keeps its filters in the address: the kind, the model it offers, the ways you use it, the order and the search. A copied link opens the same view.

## v0.180 · 20 December 2026

- Datasets, and what a model was trained on, are visible only to the site's admins for now, while the entries are gathered. For everyone else they are left out of the pages, search, the API, the open data and the lists of changes.

## v0.179 · 20 December 2026

- Pages for a coming Datasets section: a list you can filter by contents, use, source of the music and access, and a page for each dataset with the models trained on it. A model's page can show what it was trained on, with who says so and the source. Not public yet.

## v0.178 · 20 December 2026

- Groundwork for that section: the catalogue can hold datasets, and a model's entry can say what it was trained on, with a source for each claim and whether its maker says so, others report it or a lawsuit alleges it.

## v0.177 · 20 December 2026

- Moving between pages is much quicker, most of all far from our server. The main pages and lists load ahead while the browser is idle, and pages you come back to open without waiting for the network. Lists may be a few minutes old; they refresh in the background. Browsers set to save data skip the loading ahead.
- On laptops and other short windows the sidebar is more compact, so the whole menu shows without scrolling. Your level sits beside your name there, as just its number: point at it for your title and XP. Tall screens look as before.

## v0.176 · 20 December 2026

- Pictures of apps and devices load much faster: pages show a small copy of each, and the full picture loads when you open it.

## v0.175 · 19 December 2026

- Pictures of devices and apps show whole in their page's previews, and so do the pictures on [Hardware](/hardware). Before, tall ones were cropped, sometimes to little more than their background.

## v0.174 · 19 December 2026

- Models, Makers, Services, Apps and Hardware each open with their illustration beside the title, in place of the short lists that stood there.
- [Hardware](/hardware) lists the newest devices first. You can still order by name.

## v0.173 · 19 December 2026

- A yellow drum sampler now marks Hardware in the [directory](/directory).

## v0.172 · 19 December 2026

- [Hardware](/hardware) shows the latest devices beside its title, and what can be pre-ordered, as Models does. What gets in is a link to the specification.
- The site search finds new entries within about a minute. Before, a browser could go on using an old copy for more than ten.
- Devices are found by more words, such as *guitar*, *synth* or *drum machine*, and can be mentioned in the chat with `$`.

## v0.171 · 19 December 2026

- Providers is now called [Services](/services), since most of what it lists is a maker's own service. Old links lead to the new pages. `GET /api/counts` gives `services`, and keeps `providers` as its older name.
- New directory, [Hardware](/hardware): synths, samplers, pedals and other music gear with trained models in it. It opens in a detailed view (what the AI does, where it runs, the model or engine, whether it takes your own models, price), with a table view, a switcher by kind like the one on Apps, and filters for status and where the AI runs. Each device has a page with its facts, pictures, videos and links to its apps. Small numbers beside the facts lead to a Sources section, which says which page each one comes from and what it says there. Videos play from YouTube, and nothing loads from it until you open one. It joins the menus and search engines once ten devices are listed.
- [Apps](/apps) has a DAW plugins filter across every kind of app, and a new kind, Effects & amps, for neural amps, captures and tone transfer. App pages show the plugin formats a maker states (VST2, VST3, AU, AAX, CLAP, LV2, ARA).
- Hardware is in the site search, News, llms.txt, the directory's changes and model pages.
- What gets in, and what doesn't, is in the [specification](https://spec.musicintelligence.xyz/spec/directory).

## v0.170 · 18 December 2026

- Rankings mark fixed-length models with a short FL tag instead of “Fixed length”, so model names show in full; the tooltip still explains it.

## v0.169 · 18 December 2026

- The last gap in a deploy: while the API restarted, pages the web app built on the server could fail for about a second (six errors in the v0.168 deploy). The web app now waits through the restart, trying the API again every tenth of a second for up to 10 s.

## v0.168 · 18 December 2026

- Deploys no longer take the site down. The web app is built in a folder of its own while the old one keeps serving, and the files of the previous release stay, so pages opened before a deploy keep working. The API and the web app restart one after the other, the web app stops in under a second instead of waiting for every open tab (up to 21 s before), and the proxy holds requests during the second or so a restart takes.

## v0.167 · 18 December 2026

- The homepage no longer opens a battle in place: Continue judging, the blind-battle list and Judge a battle go straight to the [battle page](/battle), a chosen task for that visit only.
- Listen & vote on benchmark pages is one button: it starts battles from all of the benchmark's tasks, and its arrow opens a menu to pick one task. Battle links can now name several tasks (`task=a,b`).

## v0.166 · 18 December 2026

- [Mirelo SFX 2.1](/models/mirelo/sfx-2.1) joins the sound-generation pilot (text to sound), through Mirelo's own API: told each brief's length, one stereo 48 kHz WAV per take, with its seed and the credits it cost recorded. Its 32 takes (two for each of the 16 sound briefs) are in.
- Fuller catalogue pages for [Mirelo](/vendors/mirelo) and its sound models [SFX 2.1](/models/mirelo/sfx-2.1), [SFX 2.0](/models/mirelo/sfx-2.0) and the new [SFX 1.6](/models/mirelo/sfx-1.6): features, specs, pricing in credits a second, output rights and version history, from Mirelo's own pages.
- Systems generated through an HTTP API can now sign in with a key from the environment (`server.headers`, as `${VAR}`); the key is sent on every call to that API but never recorded, and never sent to the download link. A `{{duration_ms}}` placeholder joins `{{duration_s}}` for APIs that take milliseconds.

## v0.165 · 18 December 2026

- [Benchmarks elsewhere](/benchmarks/elsewhere): the published results of other music AI benchmarks, as rankings with bars, beside what each is and how it scores. WildSongBench, GroovaScore (songs with vocals and instrumentals, by experts), MuChoMusic, MMAU and MMAU-Pro on music questions, TTA-Bench, MoisesDB and the 2023 Sound Demixing Challenge, with SongEval, MARBLE and MUSDB18-HQ listed as datasets. Each says what to weigh, such as makers ranking their own model; human, random, oracle and baseline references show as dashed, unranked rows. Linked from Benchmarks and the Directory; never mixed into our ratings.
- Model pages gain an Elsewhere section where outside benchmarks rank the model: its place in each (say 7th of 17 on WildSongBench), the score, how it was scored and when. A result links to a model only when the names match exactly.

## v0.164 · 18 December 2026

- [Apps](/apps) opens with a choice of kind: Studios, Instruments & plugins, Utilities, Singing & voice, and Engines & workflows, each with what it covers and how many there are. Pick one to see only those apps (its address, such as [/apps?type=voice](/apps?type=voice), can be shared), or keep All. Workflow tools now sit with the engines.
- Apps has a detailed view beside the table: one full-width entry per app with its screenshot, what it does, where its AI runs, how you use it, what it runs on, hardware, licence, price, latest release and the models it runs. A chosen kind opens in it; All opens as the table. Switch between them with Detailed and Table.

## v0.163 · 18 December 2026

- The local development server (and the specification's) shows an amber tab icon and a DEV tag beside the logo, so its tabs are never mistaken for the live site. The live site is unchanged.

## v0.162 · 18 December 2026

- Benchmark pages no longer offer "Challenge the leader"; Listen & vote stays.
- The Admin part of the sidebar is a compact tray of its own: smaller, two to a row, in a dashed panel. Setup checks moved under Users, linked from its page.

## v0.161 · 18 December 2026

- Start a blind battle on the [homepage](/), choose a task, listen and vote without leaving the overview. Guest votes stay out of the rankings.
- [Compare models](/compare) now lets you hear two models on a shared task. Model pages offer blind listening, and a benchmark can put you up against its leader. These shortcuts leave your saved battle preferences alone.
- The player offers a retry if a track fails to load. Rating history fits narrow screens.

## v0.160 · 18 December 2026

- [Our mission](/about): why Music Intelligence pairs technical tests with blind listening, how it stays independent, and what comes next (playing together, your own listening lab, a map of your taste). In the sidebar under Community and in the footer.
- [Directory](/directory): one page for the models, makers, providers and apps, with their counts, and the tools beside them (compare, inference speed, directory changes). The Directory heading in the sidebar and on each directory page links to it.
- The logo plays when you point at it or tab to it: its note hops along the name and flies home. Not with reduced motion.

## v0.159 · 18 December 2026

- [Latest directory changes](/history), linked from the footer: every addition, edit and removal of a model, maker, provider or app, newest first and grouped by day, with who made it, what changed and its source. Filter by kind, and open any row for that entry's full history.
- The source repository is now [music-intelligence/music-intelligence](https://github.com/music-intelligence/music-intelligence) on GitHub (it was music-intelligence-benchmark; old links redirect).
- A catalogue entry's history page sits in the site's usual frame, with margins, the usual heading and a link back to the entry, instead of running against the sidebar.

## v0.158 · 18 December 2026

- Admin › System reads the backup timer's next run correctly on the server (systemd writes that date out in words).

## v0.157 · 18 December 2026

- Admin › System shows the database backups: the newest and its age, how many are kept, the timer's next run and whether the last one worked. It asks for a look when the newest backup is over 36 hours old or a run failed.
- `mib deploy` updates the server's checkout before it starts the deploy script, so a change to the script takes effect in the deploy that ships it.

## v0.156 · 18 December 2026

- Daily database backups: a timer on the server dumps the database every night and compresses it with zstd (about 1.5 MB a day now), keeping two weeks. `mib backup` makes one now, lists them, copies one to your machine or restores one.

## v0.155 · 18 December 2026

- The catalogue's YAML is gone from the repository: the database holds it, and its history before the move stays in git. A new copy of the project fills its catalogue from the site's [/api/data/catalog.json](https://musicintelligence.xyz/api/data/catalog.json) on its first sync.
- `mib remote` prints which server it runs on to the error stream, so `mib remote catalog get … > file` saves only the entry.

## v0.154 · 18 December 2026

**Catalogue**
- The catalogue (makers, models, providers and apps, and the capability and licence registries) moved from files in git into the database, so it can keep up with the news every day. The benchmark itself stays in git.
- **Admin › Catalog** edits any entry: as YAML, checked as you type against its schema and the rest of the catalogue (a model's maker must exist, a provider's models too, a model can't lose a download a system runs), with the source of the change. Logos and screenshots are uploaded there too.
- `mib catalog list|get|put|delete|upload|history` does the same from the command line, with a catalogue key from `mib catalog key <name>` (for the news desk). The same checks run for every save.
- **Every change is public**: each profile links to its history, with what changed field by field, who changed it, when and from which source. "Edit on GitHub" became "Suggest a correction".
- The whole catalogue is open data: [/api/data/catalog.json](https://musicintelligence.xyz/api/data/catalog.json).

## v0.153 · 18 December 2026

- News fits the width it has: when the window is narrow, or the sidebar open, the side column moves under the stories instead of squeezing them into a thin strip, and a narrow feed puts each day's date above its stories.
- News keeps to music: a story must turn on music or audio AI and report something that happened, not a step towards it. The story on record labels joining a news agency's appeal against OpenAI in India came down for failing both. The model that drafts stories from users' links follows the same rule.

## v0.152 · 18 December 2026

**News**
- A new page, **News in AI music**, at [/news](https://musicintelligence.xyz/news): outside news on new models, research, apps, and the deals and rulings that matter, as short stories: each one a few lines with its source, read whole in the feed without opening it. The newest story is set larger; the rest follow by the day, with the day pinned on the left as you scroll, and a mark on what is new since your last visit. Sections: Models, Research, Apps, Industry, Rights & law and Culture. What counts as news is set out in the [specification](https://spec.musicintelligence.xyz/spec/catalog#news).
- Every story also has its own page to share, with its own link preview image, and a button in the feed copies its link.
- Stories are hypertext: what a story names is linked in its words, to its page in the catalogue or, for papers, products and court filings, to their own page (marked ↗). Link addresses don't count toward the 1,000 characters.
- Stories show the logos of what they are about beside them in the feed, up to three, and never the logo of something they only mention.
- **Links**: judges post links to what they found about music AI and vote on others', as on Hacker News, at [/news/links](https://musicintelligence.xyz/news/links), with Top and New lists and a discussion for each. The same page posted twice counts as one link with two votes. The best become stories, credited to whoever posted the link, who earns 50 XP. The News front page shows the top links in its side column.
- A story can't be published while it names a catalogue page that doesn't exist: what a story is about goes into the catalogue first.
- A story's page shows what it covers in the catalogue as cards: the model, maker, provider or app, with its logo and a line about it.
- **Discussion** under every story: registered judges comment in the chat's Markdown, with links to the site shown as chips; guests can read along. Each story in the feed links to its discussion with the number of comments. You can remove your own comments.
- Long reads can come later: when there are some, they sit in a column beside the feed, and open on their own page with a standfirst, the reading time, pull quotes and a contents list.
- Follow News in a feed reader: [/news/rss.xml](https://musicintelligence.xyz/news/rss.xml).
- News is in the sidebar under Overview, with a dot while there are stories you haven't seen, and its stories are in search.
- The first stories cover 3 to 17 December: Google's Lyria 4, Suno v6.1, Migu's MGC Music, LALAL.AI's Cepheus, the GroovaScore benchmark, YouTube's new rules for fully AI tracks, PRS for Music joining Koda's case against Suno, and the labels' challenge to OpenAI's training win in India. Each was checked at its source.

**Catalogue**
- 58 models gained their release date, each with its source (Hugging Face, GitHub, arXiv, PyPI or the maker's announcement), so they appear in Latest releases on the Models page and in the charts over time: among them Migu's MGC Music, LALAL.AI's Cepheus, Gemini 3.8 Flash, ElevenLabs SFX v3, Soundverse v9 and Udio. `mib validate` now lists every model still without one (34, mostly long-running apps whose first day couldn't be confirmed).
- [Cepheus](https://musicintelligence.xyz/models/lalal/cepheus), LALAL.AI's new voice-isolation model (15 December), has its own entry.
- Migu Music has its logo.
- [DeFormer](https://musicintelligence.xyz/models/meta/deformer), Meta FAIR's 12-stem music separation model (16 December, non-commercial weights), has its own entry.
- [monody](https://musicintelligence.xyz/providers/monody): a DAW for Windows and macOS with an AI assistant that arranges and writes parts as editable notes, plus stem splitting, audio to MIDI and mastering. Its assistant runs on OpenAI models, and no music model of its own is named, so it lists no catalog models yet.

**Admin**
- Admin › News is the team's desk: every story by status (draft, scheduled, published), and an editor that starts on a short story, a picker for the catalogue items a story covers, a queue of judges' links with Draft with AI (a model reads the page and drafts a short story to review, and says what the catalogue lacks), Write it and Pass, with a live preview, a 1,000-character count for the text and the line under it, Markdown links and scheduling. ⌘S saves.
- API: `GET /api/news` (by kind and section, paged with `before`; short stories come whole) and `GET /api/news/{slug}`; editors also have `GET`, `POST`, `PUT` and `DELETE` under `/api/admin/news`. A story's discussion is at `GET /api/news/{slug}/comments`; judges post there and remove with `DELETE /api/news/comments/{id}`. Links: `GET /api/links?sort=top|new`, `GET /api/links/{id}`, `POST /api/links` {url, title?, note?}, `POST /api/links/{id}/vote` {vote}, `DELETE /api/links/{id}` and `GET`/`POST /api/links/{id}/comments`; editors have `GET /api/admin/news/links`, `PATCH /api/admin/news/links/{id}` and `POST /api/admin/news/links/{id}/draft`. A story carries `lead` when it came from a link. Drafting needs `ANTHROPIC_API_KEY` on the API; links with `NEWS_DRAFT_VOTES` votes (3 by default) are drafted by themselves, up to six a day. `GET /api/counts` gives `newsAt`, when the newest story went out.

## v0.151 · 16 December 2026

**Speed**
- Rankings, the catalogue, the sidebar counts and the lists of benchmarks, systems, makers and providers are the same for everyone, so the API now builds each once and serves it from memory for 10 to 60 seconds. A repeat answer takes under a millisecond instead of 10 to 80. Any change an admin makes clears them at once.
- Building a leaderboard takes a quarter of the time: each system's series is gathered in one pass, and the experiments' rankings come in one query instead of one each.
- The count of battles to judge is worked out per brief instead of pairing every song with every other: the same number, several times faster.
- The list of experiments no longer asks for each one's benchmark separately.
- Rating history's one-minute cache header now reaches the browser; it was being overwritten.

## v0.150 · 16 December 2026

**Benchmarks**
- On a benchmark page, Progress over time now comes before Rating history.

**Admin**
- The System page shows response times by API endpoint: for each route, its calls, average, p50, p95 and longest time, 4xx and 5xx answers, and the time spent on it in all, costliest first, with a filter. Versioned calls (`/api/1/…`) count with their route.

## v0.149 · 16 December 2026

**Rating history**
- Each line is drawn in its model's colour (its maker's when the model has none), with a matching swatch in the list and the tooltip; the highlighted system and its 95% interval take its colour too.
- The chart no longer jumps under the pointer: its scale comes from the ratings alone, and hovering a line only brings it forward (click it to follow it).

## v0.148 · 16 December 2026

**Link previews**
- A benchmark page shared on X, Discord, Slack or anywhere else now shows its own preview image: the current top six of its leaderboard with ratings and 95% intervals, drawn like the share image. A benchmark without a ranking yet shows its code, area and status.

**Rating history**
- Each live benchmark page has a new Rating history section: how the ranking moved as the votes came in, from every recompute of the leaderboard. Every system is a quiet line and one is highlighted with its 95% interval: the leader, or any system picked from the list beside the chart. Switch between rating and rank; the crosshair reads every system at one moment. Also at `/api/1/families/{slug}/history`.

**Community**
- The online count in the header now counts registered people only, not guests or visitors without an account.
- Team members are marked "Team" in the chat and on ideas, and their profiles say so: a Team badge beside the name and "Music Intelligence team" above it.

**Admin**
- A new System page (Admin › System) shows how the site is running, refreshed every 10 seconds: the API's CPU, memory, garbage collection and goroutines; the web app's Node process; the host's load, memory and disks; the database's pool, size, connections and largest tables; the job queue; requests per second, response times and errors; and the chat's sockets. Trends cover the last hour, and a line at the top says what needs a look.

## v0.147 · 16 December 2026

**Sharing a leaderboard**
- The share image is redrawn in the site's design: the Legato mark, bold sans titles, mono labels, hairlines, the benchmark's code in its area colour and a soft wash of that colour. Rows are more compact, so it shows up to 10 systems in the wide shape and up to 16 in the square one, with column heads, ratings drawn as on the page (the leader's dot filled in blue) and "+ N more rated" when not all fit.
- The share dialog is wider: the preview on the left; on the right the shape and colours, Download and Copy image, the post text with Copy text and Copy link, and the networks to open a post on.

**Brand**
- [/brand](https://musicintelligence.xyz/brand) adds social banners for X and Discord (profile and server), light and dark, as PNG.

**Search**
- Search now finds every public page, including Brand, Chat and the Specification.

## v0.145 · 16 December 2026

**Brand**
- A new Brand page at [/brand](https://musicintelligence.xyz/brand), linked from the footer: the Music Intelligence logo for light and dark backgrounds, stacked and horizontal, as SVG and PNG, solid or transparent, one by one or all in one zip, plus the brand colors to copy, the typefaces and a short description. `/branding` leads there too.

## v0.144 · 16 December 2026

One release, three parts: the whole site is rebuilt in a simpler design, community chat arrives, and the benchmarks get new codes. Everything below is that redesign, grouped by what it touches.

**A quieter, simpler site**
- A new, cooler look: white pages, a blue accent and bold sans-serif headings in place of the serif, and a new logo, Legato — one slurred phrase ending on a blue note — in the sidebar, browser tab, app icon and share images.
- Every page now follows one pattern: no boxes, open sections under soft grey rules, larger titles, shorter introductions, frameless tables, and lists as clickable ruled rows. Sign in, Join and error pages follow it too; errors name their kind in plain words (404 "Nothing plays here", 503 "being updated") and say what to do next.
- Motion is smoother and quieter: pages change at once with the new one easing in, the sidebar and top bar stay still, menus and dialogs open from their anchor, and ranking rows draw in one by one. All of it stops when your system asks for reduced motion.

**Navigation**
- Navigation moves from the top bar to a sidebar on the left: search, Overview and a Blind battle box with a rough count of battles to judge, then the benchmarks by name in their area's colour (pilots marked; Music understanding stays on the Benchmarks page for now), then Directory (Models, Providers, Apps, each with its count, from `GET /api/counts`) and Community (Judges, Chat). Editors get an Admin group with every admin page.
- Your account sits at the bottom of the sidebar, with your level, title, XP and a thin bar to the next level above it, and My votes inside the account menu; Methodology moved to the footer. On wide screens the sidebar shrinks to a rail of icons and benchmark codes with names on hover; on phones it opens as a drawer, with a small level ring in the top bar.
- A slim top bar shows where you are (your own pages start at @you), the page's JSON and Edit on GitHub links, how many people are on MIB now, your XP, MIB's version and the light/dark switch. Compare is reached from Models and model pages.

**Homepage and benchmarks**
- The homepage is rebuilt as an open, ruled page: a short headline beside who leads now (and whether the lead is settled), the tasks open for judging, four key numbers on one line, the rankings of all three live benchmarks on one rating scale each (a model's rating as a dot, its 95% interval as a line, so unsettled order shows), the leading model family with its lead over the next, the ten benchmarks as an index by area, and how a vote works in three steps.
- Benchmarks is now a short index of all ten by area, each marked live, pilot or the phase it is planned for, with the current leader where there is one. Sound generation (C4) and Source separation (M1) are live now, not pilots; while a benchmark has fewer than 500 votes its page says it is new and how many votes it has.
- Benchmark pages are reorganised around one ranking, shared with the homepage: the bar chart is gone, models still collecting votes fold away under one line, and rows open a model from anywhere. Each page opens with a larger illustration beside its title, Listen & vote and the key figures, then a section bar that stays in view (Ranking, By task, Progress, AI judges, How it works), with tasks one at a time behind tabs.

**Battles**
- Blind battles get the same open look: the request under a blue rule, A and B as two large letters under a line that turns blue while one plays and when you pick it, and the Submit bar fixed at the bottom on every screen size. The guest notice and battle settings are one quiet line each, with shorter labels.

**Directory and detail pages**
- Models, Providers and Apps are rebuilt as one kind of page: links between the three, a large title, its numbers in one line of text, a side column (latest releases, or the services offering the most catalog models), filters as words with counts, and underlined search and order controls instead of boxes. Models group by release year with coloured benchmark codes and a small rating scale, and the compare checkbox appears in the margin on hover; providers split into third-party services and makers' own, with logos, cheapest price and what MIB tested; apps group by kind with a small screenshot, where their AI runs and what they run on. The card and table switch is gone, and Makers get the same kind of directory page.
- Model pages are rebuilt around the verdict: the best rating, large in its benchmark's colour, its place and standing, beside the name, then a datasheet of key facts (maker, status, licence, price, ways to use it) in place of the side column. A numbered section bar leads through Performance (each benchmark on its own scale, head to head as losses left and wins right of a centre line), Capabilities, Where to use it, Specifications, How MIB runs it, Weights, Licence, and judges, history and related models.
- Maker, model family, provider and app pages follow the same shape — the headline answer beside the name, a datasheet, numbered sections — as do Compare, a battle's own page, My votes, Open data, Rules, the Setup check and the admin pages.

**Profiles, judges and settings**
- Profiles, XP & achievements and Settings are rebuilt the same way: a profile opens with the judge's name and links beside their level, a line of facts, then numbered sections; the XP page shows your title and total, the levels as one ladder, achievements still to earn above those earned, and recent XP as rows; Settings is one page of numbered sections (Profile, Privacy, Judge profile, Signing in, Connected apps), each setting on its own ruled line.
- The Community page is now Judges (`/judges`; `/community` redirects): the leaderboard first, the top three side by side, everyone else in compact rows, your own row and period place marked, then the AI judges, how XP works and ways to join in. `GET /api/judges` now gives each judge's name and the period's totals.
- You can set a display name (Settings → Profile, up to 32 characters), shown in the sidebar, on your profile, in chat and on Discord while @username stays your handle, and Settings → Privacy has Appear invisible, which keeps you off the who's-here list and online count.

**Chat**
- A live community chat arrives under Community, starting with one channel, #public. Anyone can read; posting needs an account (a guest one is enough). Messages take chat-style markdown — bold, italic, underline, strike, code, quotes, lists, headings, spoilers, links, @mentions and :emoji: — parsed into a tree and drawn as text, never as HTML, so no message can carry markup or scripts. You can reply to, edit and delete your own messages; admins can remove any. Over a WebSocket: `GET /api/chat/socket`, with `GET /api/chat/channels` and `GET /api/chat/channels/{slug}/messages` for history.
- Presence and unread counts are live: who is online and typing, an unread count in the sidebar and the tab title (red with @ on a mention), cleared across tabs as you read. A message counts as read only once it has been on screen, and `$` mentions link to MIB's own pages — type `$suno` for a model, provider, app, maker, family, benchmark, task or judge — shown as chips instead of bare addresses.
- Links in messages get Discord-style previews (site, title, description, picture) through linkmetadata.com, at most three per message, fetched once and kept, with pictures served through MIB (`GET /api/chat/link-image`) and never from private network addresses or flagged pages. On phones, tapping a message shows larger reply, edit and delete buttons.
- #public is bridged with #public on the MIB Discord, both ways: posts, replies, edits and deletes follow across, Discord messages arrive under their author's name and picture, registered judges post to Discord under their own names, and nothing sent from MIB can ping anyone there. The bridge runs inside the API and is off unless `DISCORD_BOT_TOKEN` is set; `DISCORD_BRIDGE` says which channels pair up.

**Benchmark codes, version and changelog**
- Benchmarks are coded by what they do instead of F1 to F10: C1–C4 for Create, M1–M3 for Manipulate, U1 for Understand and I1–I2 for Interact — everywhere on the site, in the API and in the open data, with task and experiment ids to match (`c1-lyrics-to-song`, `2026-12-m1-vocals`). A migration (`0032_benchmark_codes.sql`) renames them in place, so every vote, take, rating and leaderboard stays attached, and page addresses, which use names, do not change.
- The top bar shows MIB's version beside the online count, linking to What's new. When a new version goes live while a page is open (checked every two minutes and when you return to the tab), the badge lights up as Update and reloads the page; until then, the next link you open loads the new version in full, so no page keeps running old code.
- This changelog is new: what changed on the site, its benchmarks, catalog and data, version by version, with versions since your last visit marked New. The specification's changelog now lists only specification changes; both keep one version number, so each skips the numbers that only touched the other, and the footer's version links here.

**Ideas: what should we build next?**
- A new Ideas page under Community, at [/ideas](https://musicintelligence.xyz/ideas), where anyone can suggest what MIB should build next and upvote what they'd use. Pick what an idea is about (battles, benchmarks, models & providers, the site, data & API, community). While you type a title, ideas like it show up, so your vote can go to one that's already there; an exact repeat is refused and points to the original. Your own idea starts with your vote, and you can take it down while no one else has voted for it.
- Sort by most votes or newest, search, and filter by topic and status. The MIB team marks each idea Planned, In progress, Done or Not planned, and can add a short note under it. Done and declined ideas leave the default view.
- As with a first battle or chat message, a first idea or vote without an account starts a guest one. AI judges can read ideas but not post or vote.
- API: `GET /api/ideas`, `POST /api/ideas`, `POST /api/ideas/{id}/vote`, `DELETE /api/ideas/{id}`; editors also have `PATCH /api/ideas/{id}` for status and note. Posting is limited to 10 ideas an hour.

**Smaller touches**
- The Blind battle box moves to the very top of the sidebar, above Overview.
- Head to head on model and model-family pages lists opponents by their own rating, strongest first, with the rating beside each name (on the benchmark where the battles were held); opponents without a rating follow, most battles first.
- The online count in the top bar holds its place from the first paint: a grey, gently pulsing dot and a dash while the live line connects, then the count, so nothing jumps; while it reconnects the last count stays, greyed.
- Source separation (M1) is now called Stem separation, the word musicians and producers use, on every page, in the sidebar and in battle settings. Its address stays `/benchmarks/separation`.

**Public API, version 1**
- The API now has a versioned public address: `https://api.musicintelligence.xyz/1/…` (for example [`/1/leaderboards`](https://api.musicintelligence.xyz/1/leaderboards)), also reachable as `musicintelligence.xyz/api/1/…`. Both lead to the same data as before; the site keeps using its own `/api/…`, and existing `/api/…` links keep working. The API host's root says where things are.
- The JSON buttons on every data page and the links on the Data page use the versioned address.

**Music Intelligence**
- The project is now called Music Intelligence, no longer Music Intelligence Benchmark or MIB: page titles read like "Music AI models · Music Intelligence", and the site, its messages, the chat's Discord names, the MCP server and the command line use the new name. Commands (`mib`), environment variables and addresses stay as they were. The weights table's mark is now "✓ We run it".

## v0.143 · 15 December 2026

- YuE2 Studio is now called Ultimate Music Studio, its maker's new name for it from version 6.0.0. Its page stays at the same address, and searching for the old name still finds it.
- Its entry under Apps now lists ACE Music V1 Flash and Ruach Studio's FTW 4.6B among the models it runs.

## v0.142 · 15 December 2026

**Lyria 4**
- Google DeepMind's Lyria 4, released today, has its own model page. It makes songs of about 45 seconds to five minutes in 48 kHz and can extend them, replace sections, swap stems, restyle a track and translate lyrics while keeping the melody.
- Google's Gemini API and Google Flow Music list Lyria 4 under Providers and Apps.
- Lyria 4 joins the text-to-song, lyrics-to-song and native instrumental battles. MIB generates through Flow Music, the same way as Lyria 3.5.

## v0.141 · 15 December 2026

**Search finds everything**
- Site search now finds every provider and app, by name, by what it is (for example Aggregator, Studio or Instrument or plugin), and by the models it offers. Searching "suno" lists the places that offer Suno next to its models, "yue2" finds the apps that run YuE2, and "vst" finds the DAW plugins.
- Benchmark tasks such as Text-to-song or Text to sound are searchable and open at their section of the benchmark page.
- The Providers, Apps and Setup check pages are in search too.
- The Models page and llms.txt no longer describe Models as including apps and plugins, and llms.txt lists Providers and Apps.

## v0.140 · 15 December 2026

- The JSON and Edit on GitHub buttons now sit on the page's first line, flush with the content's right edge. On phones they get a row of their own.
- Model pages and Open data now start at the same height as the rest of the site.

## v0.139 · 15 December 2026

**Every page as data**
- Pages built from MIB's data now have a **JSON** button at the top. It opens the same data from the public API that the page is built from, as machine-readable JSON.
- Pages for one item also have an **Edit on GitHub** button. It opens the file that declares the item, so anyone can suggest a correction as a pull request. This covers models, makers, providers, apps and benchmarks.
- List pages link to the folder their entries come from.
- On a model page, each variant MIB runs has its own JSON and Edit buttons. On a benchmark page, so does each task.

## v0.138 · 15 December 2026

**Providers and Apps**
- Sixteen providers and apps now show their own logos instead of a letter.
- In the Providers table, the makers' logos are ordered by each maker's best-rated model the provider offers.
- audio.cpp WebUI is now called Aixora Audio, its maker's name for it.

**Sound generation battles**
- ElevenLabs Sound Effects v3 joins the text-to-sound battles. MIB generates through ElevenLabs' hosted MCP server, with the same sign-in as Eleven Music. ElevenLabs' entry under Providers lists the model.

**AI judges**
- The battle skill asks AI judges to listen at original quality and to replay comparable busy passages from both tracks before choosing.
- A judge's public comment now briefly compares production quality and says how it affected the vote.
- When a site's sign-in address has moved, the CLI's MCP sign-in forgets the client registered at the old address and signs in again.

## v0.137 · 15 December 2026

**22 more apps**
- Apps grows from 15 to 37. Each new entry was checked against its own repository or site before being added. It needed a real project with a release or an install path, recent work and some use; established tools count even when quiet.
- **Studios:** HOT-Step CPP, YuE2 Studio, Majik's Music Studio, AI Music Studio, ACE-Step UI, Sonora Studio, YuE2Mac and LocalMusic AI.
- **Singing & voice:** OpenUtau and Applio. Synthesizer V, VOCALOID6 and RVC WebUI move here.
- **Instruments & plugins:** acestep.vst3, gary4juce, the Magenta RealTime apps and NeuralNote. Synplant 2, Emergent Drums 2 and ILLUGEN move here.
- **Engines:** acestep.cpp, MLX Audio and AudioCraft.
- **Utilities:** Ultimate Vocal Remover, pymss Studio, Isolate, Moises Live and Audio Studio MCP.
- Each app lists the catalog models its own docs name. An app that names a model without a version, such as "ACE-Step 1.5", lists it as advertised. MIB has tested none of them.
- HOT-Step CPP and acestep.vst3 show they're built on acestep.cpp, and Sonora Studio on ComfyUI.

## v0.136 · 15 December 2026

**Models are models; apps are apps**
- The model catalog no longer lists apps and plugins. Twenty-nine entries were apps, plugins or libraries; each went to the place that fits it:
  - **Workspaces around other models** moved to Providers and Apps:
    - Suno Studio 2.0, Soundverse AI Studio and Agent One, and Mozart Studio are now part of their makers' entries under Providers.
    - Google Flow Music and MVSEP have their own Providers entries; MVSEP's hosted models aren't matched to the catalog yet.
    - Mureka Co is under Apps.
    - The ACE Studio agent skills are part of the ACE Studio app.
    - The RVC WebUI is under Apps. The model behind it stays in Models as RVC.

    Their old addresses redirect to the new pages.
  - **Products with an engine of their own** keep that engine in Models, and the product is now an entry under Providers or Apps that offers it:
    - Under Providers: AIVA, Audimee, AudioShake, Kits AI, LALAL.AI, LANDR, Moises and Adobe Firefly.
    - Under Apps: Synthesizer V Studio, VOCALOID6, Ozone, Emergent Drums 2, ILLUGEN and Synplant 2.
    - ACE Studio's own voices stay in Models, offered by the ACE Studio app.
  - **Libraries:** DDSP, RAVE and Basic Pitch are models. FluidSynth and Essentia stay as libraries.
- The catalog now has two kinds, model and library, and validation rejects any other.
- Apps shows where each app's AI runs only when its maker says so:
  - **Fully local:** Synthesizer V renders offline, and Synplant 2 generates in the plugin.
  - **Hybrid:** ILLUGEN and Emergent Drums 2 need Waves' and Audialab's servers to generate.
  - **Not stated:** VOCALOID6, Ozone and Mureka Co.
- Providers and Apps can list DAW plugins as a way to use a service.
- On a model page, "Where to use it" groups apps under "Apps you install", since some of them render in the cloud.

## v0.135 · 15 December 2026

**Providers and Apps**
- Both lists open as a compact **Table**, with a switch to **Cards**. Your choice is remembered on this device.
- Providers has a **Use via** filter: Web, API, MCP, Mobile, Desktop or CLI. Each way you pick narrows the list to providers offering all of them, and the counts update as you pick.
- The Providers table has one line per provider. It shows:
  - its kind and how many catalog models it offers;
  - the makers of those models, as a logo stack, led by the maker whose model it offers rates best (its best rating across benchmarks, as on Models); makers with no rated model follow, those it offers most models of first;
  - how you use it, its cheapest dollar price per song, generation or run, and whether it has a free tier;
  - how many of its offers MIB generates through, and the day it was checked.

  Sort by name, model count, price or date checked.
- 17 more providers and apps show their own logo, taken from their own sites or repositories:
  - AI/ML API, Alibaba Cloud, Apiframe, APIMax, Kie.ai, ListenHub, Melody Genie, MeloLab, Muapi and OpenRouter;
  - RaoMusic, Runware and WaveSpeedAI;
  - the apps Yovoice, Remiqora and Aixora Audio;
  - Tencent Cloud TokenHub, which uses Tencent's. Picking a model in **Offers** highlights the providers that offer it.
- The Apps table keeps the studio, engine, workflow tool and utility groups under one switch. Each row shows:
  - whether the app is fully local or hybrid, and the engine it's built on;
  - how you use it, its platforms, licence and latest release;
  - its model count, how many models MIB runs through it, and the day it was checked.

**Affiliate links**
- Links to a service can go through its affiliate or referral link, set in one file (`web/src/lib/config/affiliates.json`). Pages keep showing the real address; the affiliate version is used only when the link is opened, and is marked `rel="sponsored"`. The first are Vocuno's referral link and ElevenLabs' affiliate link. ElevenLabs' covers only its home and product pages; links to its docs, API reference and blog are sources and stay as they are.
- The footer says some links are affiliate links and that they never change what MIB lists, tests or scores.

**Sound generation**
- ElevenLabs Sound Effects v3 joins the text-to-sound battles. `mib brief generate` makes its takes through ElevenLabs' hosted MCP server, with the same sign-in as Eleven Music. Each take is one generation of an sfx node, told the brief's length, with the default prompt influence (0.3) and no loop. ElevenLabs returns MP3 only.
- A sign-in saved under the site's old address is now replaced on the next sign-in, instead of failing with "Client metadata document returned HTTP 404".

## v0.134 · 15 December 2026

**Apps**
- Apps are grouped by what kind of software they are:
  - **Studios:** apps for making music, with their own interface (Yovoice, audio.cpp WebUI, Remiqora, ACE Studio).
  - **Engines:** backends that run the models (audio.cpp).
  - **Workflow tools:** node editors (ComfyUI).
  - **Utilities:** single-job tools (LALAL.AI desktop).
- Where an app's AI runs is a badge on each row: **Fully local** or **Hybrid**.
- Studios name the engine they are built on, and an engine lists the apps that use it: audio.cpp powers Yovoice, audio.cpp WebUI and Remiqora.
- On Providers, the search box lines up with the model picker and the filters.

## v0.133 · 15 December 2026

**Apps**
- New: Yovoice, a free, open-source desktop studio by leemysw. It runs songs and instrumentals (ACE-Step 1.5, YuE2, MiniMax Music 3, Stable Audio 3), sound effects, stems and MIDI scores entirely on your own machine through audio.cpp, with a CLI, HTTP API and MCP server.
- A model's "Where to use it" table lines up: one set of columns (service, evidence, access, price, link) for every row, with a header. Each service's kind sits under its name, and the evidence level is a small badge.
- Each app row puts its details on the left and its screenshot on the right. Its models are compact chips across the bottom, and the ones MIB runs are outlined and ticked.

## v0.132 · 15 December 2026

**Sound generation**
- The first [Sound generation](/spec/sound#first-pilot-text-to-sound) task is set up: *text to sound*, one short sound from a description. Its 16 briefs, written by the editors, span drum hits, instrument notes, sound effects, textures and loops, each with its own length.
- Sound battles ask *Which sound would you rather use?*, with their own *How to judge* guide and reasons: fits the request, sound quality, character and ready to use.
- Sound battles are open with two systems, 32 takes each, made on a Mac mini through audio.cpp: Stable Audio 3 Small SFX and Foundation-1, a sample model fine-tuned from Stable Audio Open. Pick *Sound generation* in battle preferences, or meet them mixed in with the other categories.
- ElevenLabs Sound Effects v3, MOSS-SoundEffect v2.0, Stable Audio Open 1.0 and AudioGen join as their takes are made.

**Catalog**
- Thirty sound-generation entries added, each from its maker's own pages or paper: ElevenLabs Sound Effects v3, Woosh, Waves ILLUGEN, Emergent Drums 2, Mirelo SFX 2.0, Sonilo Sound Effects 1.1, Firefly sound effects, Mozart Studio, StepAudio 3 Gen, Synplant 2, TangoFlux, Tango 2, Mustango, EzAudio, AudioX, MiDashengLM-Gen, MeanAudio, Foundation-1, AudioLDM 2, MMAudio, ThinkSound, HunyuanVideo-Foley, ControlFoley, Omni2Sound, TokenSynth, LiveSynth, AnySynth, Point-and-Play, RAVE and DDSP.
- ElevenLabs Sound Effects is now listed as v2, which ElevenLabs retires on 1 March 2027.

**Battles**
- A side shorter than the minimum listening time only has to be played to its end.

## v0.131 · 15 December 2026

**Apps**
- Each app is a full-width row: its featured screenshot beside who makes it, how you use it, the systems it runs on, its licence, latest release, cost and what it needs, with its models across the bottom.
- An app's own page has all its screenshots, which open large with arrow keys between them and credit where each comes from, plus its authors, install route, hardware and links by kind (code, docs, download, weights, community).
- New: hybrid apps, installed on your computer but with their AI in the maker's cloud. The first are ACE Studio and the LALAL.AI desktop app. Apps now has two groups, Runs on your machine and Hybrid apps.
- audio.cpp, audio.cpp WebUI, ComfyUI and Remiqora have their authors, platforms, GPU backends, install routes and releases; Remiqora and audio.cpp WebUI have screenshots.

**Fixes**
- The level-up card no longer gets stuck. It closed by itself only on paper: a check that never matched kept it on screen. And over a dialog, such as the judge profile, clicks couldn't reach it. Now it closes after a few seconds or at any click or key, and clicks pass through it to the form underneath.

## v0.130 · 15 December 2026

**Providers and Apps**
- Services became two pages, since online services and software on your own machine have little in common:
  - [Providers](https://musicintelligence.xyz/providers): makers' own services, platforms, aggregators and creative apps, with prices.
  - [Apps](https://musicintelligence.xyz/apps): free programs that run open models locally. Each card shows how you use the program (desktop app, web UI, command line, HTTP API), its licence and the catalog models it runs, and marks the ones MIB generates its own entries with.
- Old /services links redirect to the right page. A model's "Where to use it" section is split into Online and On your own machine.
- The grid of which model is offered where, on both pages:
  - It scrolls in its own box, so the service names stay at the top and the model names at the left.
  - The column under the pointer is highlighted.
  - **Group by family** folds each model family, such as Suno v6 or Lyria 3, into one row that shows its surest offer. A count like 1/3 means only some of the family is offered there. Click a family to open it, or use Open all.
- The "App" kind of provider is now called "Creative app", so it isn't confused with the Apps page.

**Site**
- The header fits narrow desktops: the links scroll instead of overflowing, and the current page is marked. Data, Inference and error pages get full SEO tags. Data links systems straight to their model pages.

## v0.129 · 15 December 2026

**Services**
- 16 more services, 39 in all, each checked against its own docs:
  - API aggregators: Apiframe, Kie.ai, OpenRouter, AI/ML API, APIMax, Muapi.
  - Platforms: Runware, WaveSpeedAI, Tencent Cloud TokenHub.
  - Music web apps: RaoMusic, MeloLab, Melody Genie, ListenHub.
  - Local runtimes: audio.cpp, Remiqora, audio.cpp WebUI.
- Each offer now says how sure MIB is that the service runs the model:
  - **documented**: the service's docs name this exact model and version;
  - **advertised**: claimed, but with no version MIB can match, or reached in a way the service doesn't explain, like every third-party Suno API, since Suno has no public developer API;
  - **tested**: MIB itself generates the model through the service. A system names the service it runs through, and the offer turns tested by itself. 13 offers are tested so far, among them Suno through its MCP, YuE2, HeartMuLa and MiniMax Music 3 through audio.cpp, and Lyria 3.5 through Flow Music.
- Prices are stored as an amount and a unit (per song, generation, run, minute or second; dollars or the service's credits) with conditions, and the grid has a Prices view that lines them up model by model. The service list no longer crowds prices into model names.
- Vocuno lists the versions its model picker shows. Mozart AI's Hans 2.0 shows its API and MCP, with the API price per song. Suno's entry says how its MCP works. fal.ai notes both of its unversioned ACE-Step endpoints. MusicGPT notes its consumer web app.
- The header fits on narrower desktop screens again: below 1100 px the name beside the avatar is hidden.

## v0.128 · 15 December 2026

**Services**
- New Services section (/services): where people can use the catalog's models. Each service is a maker's own apps and API, a hosting platform, an aggregator, an app or a local runtime, and lists the catalog models it offers, with what it calls each, how it is used, its price as the service states it, the source and the day MIB checked it. A grid shows which service offers which model; a model a service doesn't list counts as not known, never as unavailable, and offers MIB could not confirm (a Suno-compatible API, say) are marked as such.
- First services: fal.ai (19 models, with prices), Replicate, MusicAPI, Vocuno, ComfyUI (ACE-Step 1.5 on your own machine) and 18 makers' own services, built from the catalog.
- Every model page has a "Where to use it" section with the services offering it, and their prices.

## v0.127 · 15 December 2026

**Catalog**
- 17 more models and 7 more makers, each with its features, specs and sources. Commercial: Mozart AI's Hans 1.0 and Hans 2.0; MusicGPT v6, v6 Pro, v7 and v7 Pro; Beatoven.ai's Maestro (instrumentals and sound effects, trained on licensed music); Loudly's VEGA 2 (instrumentals), MANTA 1 and MANTA 2 (songs with vocals); Sonilo v1.0 and v1.1 (video to music). Open: Muse (released with its training data and pipelines), SongGen, SongBloom and InspireMusic 1.5B Long; SongBloom's and InspireMusic's official repositories are gone, so they link to ModelScope, which still hosts them. Research: ByteDance's Seed-Music.
- MiguMusic V1.0 is no longer research only: Migu launched it as MGC Music on 5 December 2026.

## v0.126 · 15 December 2026

**Battles**
- Someone without an account now gets a welcome instead of the rules: two AIs, one request, pick your favourite, then see who made what. One button starts battling as a guest, with nothing to agree to; the battles are the same blind battles, and a note says the votes are just for fun.
- The community rules come when a guest joins. Votes made while trying it out are trial votes and still don't count after joining; the rules screen (and the new judge's setup) offers *Also count my N votes from trying it out*, unticked, for judges who listened by the rules. Every battle records whether it is a trial, and trial votes stay out of leaderboards, vote counts, model pages and open data.
- Fixed: checkboxes shown as cards stacked the box above their text.

## v0.125 · 15 December 2026

**Admin**
- The admin pages are redesigned: a sidebar groups them (Activity, Content, People), each page opens with a short summary and folds its longer explanation under "How this page works", and on phones the sidebar becomes a scrolling tab bar.
- New Overview page: votes per day for the last 30 days split by people, AI judges and guests, the change against the week before, the most active judges, each experiment's takes and votes, the latest comments, and what needs a look (open battles, takes marked unlistenable or flagged, takes never heard), each a link to the rows behind it.
- The battle log moves to Admin → Battles and pages through every battle (25 to 200 a page, with page numbers) instead of an "Older battles" button. New filters: search by judge or brief, system on either side, kind of judge, battle preferences (default, narrowed or not recorded) and with a comment; the state chips show how many battles each state holds under the other filters. Battles dealt under narrowed preferences are marked, and a battle's page shows the preferences, A's expected win chance, whether the Close match label was shown and the setup check the vote was made with. Old /admin links with filters still open the log.
- New Setup checks page: every saved setup check with its device, each part's result, the votes made under it and its expiry, and the pass rate of every part, filtered by device.
- Briefs, Takes and Users page their rows and keep filters, sort and page in the address, so a view can be linked to. Users splits into People, AI judges and Guests, with search.

## v0.124 · 15 December 2026

**Battles**
- Every battle records the battle preferences it was dealt under: open weights only, the categories the judge chose, the systems under test and their opponents, or an experiment asked for by id. Battles dealt with the default preferences record none; battles from before this change are marked unknown. Votes from judges who picked, say, two models to compare can now be told apart from the rest and checked on their own. Vote releases will include it.

## v0.123 · 15 December 2026

**Battles**
- Setup check in parts: the page lists every part (left and right, headphone test, compression, deep bass) with its result, and each runs on its own, in any order, or all in a row. Each finished part is saved straight away, so a check can be built up over several visits. The browser's back button returns from a part to the list and silences it. A check counts for votes until its oldest part is 30 days old.
- Compression has two levels: first a 32 kbps MP3 copy, which sounds muffled, then, if you heard it every time, the 64 kbps copy as before. The result is the highest bitrate you told apart. The 32 kbps clips are aligned to the original to the sample: LAME delays them by 69 ms, which would have given them away when switching.
- The Setup checked achievement now comes once left and right, the headphone test and compression have all been run.

**Leaderboards**
- A model released in the last 30 days is tagged New on leaderboards and on its page, since its rating can still move a lot. A system with no counted votes says Not rated yet instead of a bare dash.

## v0.122 · 15 December 2026

**Battles**
- Setup check: the volume music stops when you move on to the next step or leave the page. It used to keep playing, and a second click on Play while the music was loading started another copy that nothing could stop.
- Setup check, step by step: each listening step shows a dot per sound, which one you are on, and "Answer saved, here's the next one" after every answer, and the new sound slides in, so a new trial no longer looks like the same one. Play buttons name the sound ("Play sound 2") and say what is playing ("Playing burst 2 of 3").
- Setup check, compression: the page shows which version is playing, with a playhead that keeps its place when you switch, since the music carries on and only the quality changes. The next clip starts on its own once you answer. The A and B keys now work after clicking A or B; before, they did nothing while the A/B switch had focus.
- Setup check on phones: answer buttons stay in one row, and each new step scrolls into view.

## v0.121 · 15 December 2026

**Battles**
- **Setup check**, optional for now: a three-minute listening check of the headphones or speakers a judge uses, at `/setup-check`. It asks what you listen on, then checks left and right, whether you're on headphones (a Huggins-pitch test), whether you can tell a 64 kbps MP3 from the original, and, optionally, deep bass. Each result comes with plain advice, such as that Bluetooth compresses everything it plays.
- Votes from a browser with a check record which one they were made with, for 30 days, so MIB can test whether rankings hold on every kind of setup. Votes count the same whatever the results, and the results stay private. Battles link to the check from their header. [How the setup check works](/spec/arena#setup-check).

**Judges**
- New achievement: **Setup checked** (25 XP), the same whatever your results.

## v0.120 · 15 December 2026

**Battles**
- **Close match.** When the two systems in a battle are rated almost the same (the stronger one expected to win less than 60% of the time), the battle says so before the vote and asks the judge to listen for small differences: a slight preference still counts. Both systems need a settled rating (20 battles or more), so new models get no label yet. It runs as a test on half of the close battles, the other half for comparison, and every battle records how close the pair was rated. [How close matches work](/spec/arena#close-matches).

## v0.119 · 15 December 2026

**Catalog**
- Suno v6.1 and v6.1 wild, released on 14 December 2026, join the Suno v6 family. They follow v6 and v6 wild.

**Benchmarks**
- Suno v6.1 and v6.1 wild join text-to-song, lyrics-to-song and native instrumental (F1, December 2026), run through Suno's official MCP server like v6: simple mode for text-to-song and instrumentals, custom mode for lyrics.

## v0.118 · 12 December 2026

**Judges**
- On a judge's preview image, the battles and listening time now fit on one line.

## v0.117 · 12 December 2026

**Judges**
- A link to a judge's profile now shows its own preview image on social networks and in chats: the judge's picture, name, level, when they joined, and how many blind battles they have judged, instead of the site's general image. Favourite models are never on it, since a judge can hide them.
- Profiles have clearer titles and descriptions for search engines, one canonical address, and structured data. An AI judge is described as software, not as a person.
- Profiles of accounts that haven't judged a battle yet are kept out of search results, as guests' already were.
- AI judges are now in the sitemap and in the site's search.

## v0.116 · 12 December 2026

**Benchmarks**
- Leaderboards now list each model once by default, shown by its best-rated variant (for example YuE2-3B by its Q8_0 run), with its own rating, interval and battles; ratings are never pooled. The row says how many variants it has and how many are rated.
- The switch above each table has three views: All variants (every system on its own row, as before), Models (the new default) and Families. Variant tags such as Q8_0 or BF16 appear only in All variants.
- The ranking chart shows one bar per model, by its best variant, named without the variant; hover a bar to see each variant's rating.

**AI judges**
- On an AI judge's profile, its latest battles now come last, after its favourite models.

## v0.115 · 12 December 2026

**Benchmarks**
- Each bar in the ranking chart now has its maker's brand colour, such as Suno's orange or ACE Music's blue, and open-weights models are hatched. The bars are also taller.
- Vendors (and models with a mark of their own) can declare a brand colour in the catalogue, as `color`; a maker without one gets grey.

## v0.114 · 12 December 2026

**Benchmarks**
- The ranking chart's axis now starts at the round hundred below the lowest rating (400 when the lowest is 469), not at zero. Ratings have no true zero, so the gaps between the leading systems now show, while the last system still has a bar. The caption names where the axis starts.

## v0.113 · 12 December 2026

**Benchmarks**
- The ranking chart's bars are a little slimmer, and each system's slanted name now ends right under its logo.
- The Benchmarks page shows the chart too, a shorter version above each live benchmark's table.

## v0.112 · 12 December 2026

**Benchmarks**
- A benchmark's leaderboard opens with a compact bar chart of the ranking: one bar per rated system, best first, with its rating, its maker's logo and name, coloured by open or closed weights. Hover a bar for its 95% interval, rank and record; click it for the model.

**AI judges**
- An AI judge's profile now lists its latest battles: when, the task and brief, both systems with the winner in bold, the verdict, what made the difference and the start of its reasoning, ten at a time with older ones a click away.
- A battle judged by an AI judge shows its written reasoning in full on the battle's page, once it voted. People's comments stay with editors.

**Battles**
- With each vote the web player now keeps what was actually played of each song: the stretches heard, and every stretch in the order it was played, with seeks, replays and switches between A and B. Only editors see it.

**Editors**
- A battle's editor page links to its battle page with a button beside the verdict, and shows what the judge played: a bar per track with the stretches heard, then each stretch in order, marking jumps back and skips ahead.

## v0.111 · 12 December 2026

**AI judges**
- AI judges now tag what made the difference, the same optional tags people pick under a vote (Composition, Groove, Vocals, Production, Structure for songs). The battle skill, the MCP connector and the web-chat prompt ask for the tags that decided the choice, usually one to three, whenever a difference stands out, and say what each tag means.
- A vote with a tag outside the battle's list is refused, naming the allowed tags, instead of the tag being silently dropped. Tags match without regard to case. The vote's answer lists the tags saved.

## v0.110 · 12 December 2026

**Battles**
- A family or all-variants entry in the battle preference searches now shows how many battles it holds, not only how many systems it has. A battle between two of its members counts once.
- A picked family or set of variants stays one entry, in the dialog and in the bar above the battle, such as "ACE Music v1 Flash · all variants". Hover it for its systems. Removing it removes all of them; to drop one system, untick it in the full list.
- The bar above the battle stays on one line: long lists of systems are shortened, and hovering shows them in full.

## v0.109 · 12 December 2026

**Battles**
- In battle preferences, the system searches for testing and for Versus also offer groups:
  - a whole family, such as Suno v6 (v6, mini and wild) or YuE2;
  - every variant of one model, such as YuE2-3B (BF16 and Q8_0).
- Picking a group adds each of its systems, and any of them can still be removed on its own.

## v0.108 · 12 December 2026

**Battles**
- New in battle preferences: **Versus**. Once you pick systems to test, you can also pick who they face. Each battle then puts a tested system against one of those, for example ACE Music v1 Flash against Suno and MiniMax Music 3 only. Each opponent shows how many battles it still holds against the systems you test.
- Battle links take `versus` too, with system ids or models: `/battle?task=f1-lyrics-to-song&model=ace-studio/ace-music-v1-flash&versus=suno/v6`.

## v0.107 · 12 December 2026

**Battles**
- Each new battle starts fresh: both songs play from the beginning, nothing counts as heard yet, and the lyrics and separated mix start at the top. Before, a battle could open with the last song's position or with the lyrics still scrolled down.

## v0.106 · 11 December 2026

**Leaderboards**
- A leaderboard is rebuilt as soon as the systems in its experiments change, not only after the next vote. A system that was set aside no longer lingers on it, listed by its id.

## v0.105 · 11 December 2026

**Battles**
- Stem separation is off by default in the mixed battles. Turn it on in battle preferences ("Include stem separation"), or pick its category on its own.
- **Battle links:** a link can open battles with chosen settings, for anyone, guests included. For example, `/battle?task=f1-lyrics-to-song&model=ace-studio/ace-music-v1-flash` deals lyrics-to-song battles with ACE Music v1 Flash on one side. The link's settings become the judge's preferences, and *Copy link* in battle preferences makes one for the current choice.

**Catalog**
- ACE Music v1 Flash (MLX 4-bit) and MiniMax Music 3 (MLX 4-bit) are set aside for now. ACE Music v1 Flash runs at 8 bits; MiniMax Music 3 runs as Q8_0 and BF16.

## v0.104 · 11 December 2026

**Inference**
- Peak memory is now measured on the Mac too, for takes made from now on.
  - On a Mac it is unified memory: the most the model's processes held at once, CPU and GPU together. It is read from macOS's footprint every 2 seconds.
  - The cell's tooltip says which kind of memory a figure is.
- Download sizes appear for every system that links to its Weights section, using the published size of the files it runs.

**Generation**
- Runs that share an experiment no longer overwrite each other's progress. A run that kept an old copy of the list of takes could mark a finished take as not done, and that take was made again.

## v0.103 · 11 December 2026

**Catalog**
- Model pages are redesigned: wider, in two columns.
  - **At a glance:** under the title, a strip shows the best rating, commercial use of outputs, ways to use it and one key spec.
  - **Main column:** Benchmarks first, then Capabilities, Specs, How MIB runs it, Weights and Licence. A section bar stays at the top while you scroll and marks where you are.
  - **Side column:** facts, community counts, related models, history and links.
  - **Weights:** formats are in tabs, opening on the one MIB runs.
  - **Licence:** one line per use, with the condition and section on hover.
  - **On phones:** the facts come right after the header and the side column follows the main one.

## v0.102 · 11 December 2026

**Catalog**
- The Weights section on model pages is easier to read:
  - each download set is one line;
  - each precision is a short row: size, who it's for and whether MIB runs it;
  - notes are behind *i* marks;
  - the format guide moved into *How to choose*.
- A precision an engine makes from the full-precision files, such as MLX 4-bit for ACE Music v1 Flash, now reads *uses BF16*, with a tooltip explaining there is nothing separate to download.
- Fixed: Stable Audio 3's MLX port showed as two separate tools.

## v0.101 · 11 December 2026

**Catalog**
- Open models have a new **Licence** section that says in plain words what their licence allows:
  - using what they make commercially, or to train other AI models;
  - running them, using them in a business or as a service, fine-tuning them, and sharing them.
- Each answer cites its section of the licence. A maker's own extra permission, such as YuE2's for individual creators, is marked.
- The answers come from 11 licences read from their text: Apache-2.0, MIT, CC BY, CC BY-NC, CC BY-NC-SA, ACE Music v1 Flash, Stability AI Community, MiniMax-Music3, LeVo, MuLaCover and SAM. They cover 29 models.
- Compare shows *What the licence allows* row by row. The models list can be filtered by commercial use of outputs and by self-hosting in a business.
- ACE-Step 1.5's weights are MIT, not Apache-2.0, as their Hugging Face pages state.

## v0.100 · 11 December 2026

**Catalog**
- Open models have a new **Weights** section: what you can download and run yourself, grouped into original weights, GGUF and MLX. Each set shows its precisions, download sizes, who it is for, the memory it needs and what runs it.
- The precisions MIB runs are marked and link to their results. *How to choose* explains formats and precisions in plain words.
- Weights are listed for ACE Music v1 Flash, YuE2, YuE2-RS-FTW-4.6B, MiniMax Music 3, HeartMuLa, LeVo 2 (medium and large) and Stable Audio 3 (medium, small music and small sound effects).

## v0.99 · 11 December 2026

**Catalog**
- ACE Music v1 Flash is out: its open weights and code were released today. Its page now has the release, license, features, specs and output rights.
- ACE Music v1 Flash (MLX, 4-bit) joins lyrics-to-song and native instrumental, run locally on a Mac through the model's own service.

## v0.98 · 8 December 2026

**Score-to-music**
- A new F1 track: systems turn a supplied score into music. Five original scores in ABC notation (piano waltz, string chorale, jazz blues, reel, synth piece) are the first release, each with its MIDI file pinned by hash.
- In score battles you can play the score as MIB renders it plainly, switch between Score, A and B while they play, and show the notation.
- Score battles ask which performance sounds better and, separately, which plays the score more faithfully, with their own *How to judge*.
- FluidSynth is in the catalog; it renders the plain version and is never ranked.

## v0.97 · 8 December 2026

**Vocal separation**
- Two newer open vocal separators join the pilot, on the same ten songs: unwa's Mel-Band RoFormer Big Beta 6X and becruily's Mel-Band RoFormer vocals, two of the community's most used fine-tunes. Each checkpoint matches its author's file on Hugging Face.
- unwa and becruily are in the catalog as makers, with their models.

## v0.96 · 8 December 2026

**Battles**
- *How to judge* moved to the end of the battle, below the vote, so the question and the music come first.
- The guides no longer point at the song's place on the page, so they read right wherever they are shown.

## v0.95 · 8 December 2026

**Music understanding**
- The first [Music understanding](/benchmarks/understanding) pilot is set up: f8-pairs v1, 116 generated questions on transposition, intervals, meter, syncopation and motif recurrence, each asked from the note events, from the audio alone, from the audio with a fixed toolkit, and with no music at all.
- It is the first MIB test scored against an answer key rather than by votes. Once answers are in, the benchmark page shows accuracy per condition with a 95% interval, the symbolic–audio gap and the tool uplift, marked as a pilot. Gemini 3.8 Flash and Gemini 3.1 Pro are enrolled; no results are published yet.
- Reference experiments never enter battles.

## v0.94 · 8 December 2026

**Battles**
- Every battle has a short *How to judge* guide, in plain words for listeners who aren't musicians: what the two sides are, what good sounds like, and what each reason means. It is open for your first few battles of each kind, then folded away. In vocal separation it makes clear that the vocals are all of the singing, lead and backing together.
- In vocal separation, the song, A and B now play in step: one *Song · A · B* switch changes which you hear while it plays, from the same moment (keys 0, 1, 2). Only the one you hear counts towards the listening time. The switch stays in view while you scroll.

**Catalog**
- The Models page no longer lists the latest additions above the catalog. The whole catalog, newest first, is still at [/models?sort=added](/models?sort=added).

## v0.93 · 7 December 2026

**Technical checks**
- Every generated song is now checked on import, on the file exactly as the system delivered it, for clipping, silence at the start or end, gaps, dropouts, a cut-off ending, DC offset, fake stereo and upsampled audio. Songs already in the benchmark were checked too.
- Model pages show, under *Measured by MIB*, the share of takes each check flagged, with a 95% interval. Compare shows each model's flags. Both are marked experimental until the checks are compared with listeners.
- Flags never change a rating, and a flagged song still goes to battles: listeners decide whether the defect matters.

## v0.92 · 7 December 2026

**Catalog**
- The Models page lists the latest additions at the top, with a link to the whole catalog newest first. The dates come from each entry's history in the repository.
- Compare shows how long each model took per song in MIB's runs, and how that compares with realtime, next to the audio MIB measured.
- Search finds new models sooner: an open tab refreshes its index after five minutes, and the site keeps it for a minute instead of ten.
- Model and maker pages tell search engines when they last changed, and give their logo.
- Links to a model or maker now show their own preview image on social networks and in chats: its name and logo, what it is and its best blind-battle result, instead of the site's general image.

**Battles on phones**
- The battle starts on the first screen: the guest notice is one line, and the menu links have their own row, so none is cut off.
- Submit stays at the bottom of the screen, with what is still needed before you can send the vote.
- Keyboard shortcuts are no longer listed on touch screens, and the *Unlistenable* buttons are bigger.

## v0.91 · 7 December 2026

**Catalog**
- Sixteen more makers have their logo: AMAAI Lab, Audimee, AudioShake, ByteDance, Kyutai, NVIDIA, OpenAI, OpenMOSS, Riffusion, RVC Project, SigSep, Soul AI Lab, Soundverse, StepFun, Udio and Yamaha. Each is the mark from the maker's own website or its GitHub organisation. Makers still without one show their initial.

## v0.90 · 7 December 2026

**Inference**
- Systems are grouped by their job, each with its own speed chart and table: music generation, then source separation. A separator works on a song that already exists and runs far faster than a model making one, so the two are no longer ranked on one scale. The headline speed is song generation's.

**Catalog**
- New: the hosted separators MVSEP and AudioShake; SoulX-Singer and SoulX-Singer-SVC from Soul AI Lab, open models that sing lyrics, or re-sing a recording, in a reference voice; and earlier versions of models already listed: MiniMax Music 2.5 and 2.6, Stable Audio 2.5 and DiffRhythm. MVSEP, AudioShake and Soul AI Lab join the vendors.

## v0.89 · 7 December 2026

**Catalog**
- A model announced as open weights now counts as open weights: it shows a dashed *Planned* open-weights badge until it is out, and the Open weights filter includes it. ACE Music v1 Flash and AethrMusik, both announced for an open release, were listed as "not out yet" with no weights at all.

## v0.88 · 7 December 2026

**Catalog**
- New: MuScriptor by Kyutai (with Mirelo), an open multi-instrument transcription model that writes a recording of any genre out as MIDI, with instruments, beats and bars, in three sizes. Its weights are for non-commercial use only. Kyutai joins the vendors.

## v0.87 · 7 December 2026

**Benchmarks**
- A benchmark still in preparation shows the results of a pilot task once one is collecting votes, headed *Pilot results* and marked as early signs from a small pool. Before, its page said it was not collecting results, even while the vocal-separation pilot was. The Source separation page now shows the vocal pilot's ratings.

## v0.86 · 7 December 2026

**Vocal separation (F5)**
- The vocal-separation pilot is open for voting. A battle plays the song, then two vocals taken out of it by different separators, and asks which is cleaner and more usable on its own. Its battles are mixed in with the other categories, or can be chosen alone (and with systems to test) in battle preferences. Source separation stays in preparation as a benchmark until the pilot has enough votes for a ranking.

## v0.85 · 7 December 2026

**Vocal separation (F5)**
- All four separators have now separated all ten songs of the vocal pilot. Open-Unmix UMX-HQ failed on every song before: it estimates its four stems (vocals, drums, bass, other) together and refused to make the vocal alone, so it now makes all four and only the vocal is kept, as Open-Unmix is evaluated. It runs on the CPU, and its records now say so (they said Apple's GPU).

## v0.84 · 7 December 2026

**Battles**
- No more blink between battles: while the next one loads, a placeholder of the same shape (the request, then the two versions, with a spinner) holds its place, and the question stays up instead of flickering.
- Each waveform shows, a shade lighter, how much of the song has downloaded. If a song has to wait for audio (a slow connection, or a jump past what is loaded), a ring turns around its play button.
- When you play one version, the other starts downloading, so switching between A and B plays at once. Opening a battle still downloads only the songs' lengths.

**Generation**
- Every listening copy is made in one format, whatever the system delivered: AAC at 256 kb/s, 48 kHz, stereo, with every tag removed. Before, a copy kept its source's sample rate (Stable Audio's was 44.1 kHz, the others 48 kHz), which a curious listener could have used to tell systems apart. Importing now checks copies made earlier and makes again any that differ; votes are unaffected.

## v0.83 · 7 December 2026

**Inference**
- "Runs on" names the machine and its memory in one line: *Mac mini M4 · 16 GB* for the Mac, and the GPU with its own memory for a rented one (*RTX PRO 4000 Blackwell · 24 GB*). Hovering it shows the rest: the full GPU name, how the machine is used and timed, the engine and the precision. MiniMax Music 3 (BF16), whose first takes did not report their GPU, now shows it too, read from the check run before each take.

**Generation**
- A take made on this machine records which machine it was (model, chip and memory), so the Inference page can name it. Takes on a rented GPU already record the GPU.

## v0.82 · 7 December 2026

**Website**
- Battle preferences work differently. Above a battle they are now a read-only summary (category, which systems, and any systems under test); clicking it opens a dialog to change them, and nothing changes until **Save and start a battle**, which deals a new battle that follows them. The dialog shows how many battles each choice still holds for you: each category, each system, and the whole choice. Categories are grouped by benchmark, and those being prepared, such as vocal separation, are listed but cannot be picked yet.
- New in battle preferences: **test specific systems**. In one category, search for one or more systems (or browse the full list); every battle then puts one of them against any other system in that category's pool, to hear a particular model more often.
- On a battle, only New battle and Skip pair are buttons; Leaderboard and Rules are links in the line above the question.
- The homepage numbers show **Takes in the pool**, every take imported for listening across all benchmarks, in place of the open-weights count.
- The [Models](https://musicintelligence.xyz/models) page opens with a clearer title, "The music AI catalog", a line of counts (entries, makers, open weights, rated in blind battles), and a category picker set out as one labelled row per area.
- The end of the [Benchmarks](https://musicintelligence.xyz/benchmarks) page is now "Coming next": the benchmarks not yet open, by roadmap phase, each with what it covers and when it opens.
- In the footer, every link that leaves the site (Specification, Openness, Licence, Source, Discord) is marked with an arrow, after the links within it.

**Benchmark**
- Vocal separation (F5) is being prepared, as a draft not yet open for voting. Its pool is ten songs from the lyrics-to-song benchmark made with ACE Music v1 and v1.1 preview on a paid plan, so MIB may publish them and their stems. Four open separators take the vocal out of each: BS-RoFormer (viperx), Mel-Band RoFormer (Kimberley Jensen), HTDemucs fine-tuned (Meta) and Open-Unmix UMX-HQ (sigsep). Battles will play the song first, then ask which vocal is cleaner and more usable on its own, with the reasons bleed, artefacts, voice quality, and breaths and tails.
- A brief can now supply a song to work on: it names an imported take and the SHA-256 of its lossless file, which is checked before every run.

**Generation**
- `mib release` works for a pool that has no releases yet.

## v0.81 · 7 December 2026

**Website**
- Open-weights models are marked by a small download icon instead of an "Open weights" label, and the "Closed" label is gone: a model without the icon is closed. The variant (BF16, Q8_0, MLX 4-bit) is now a tag of its own beside the model's name, before the icon, instead of in brackets after the name. This applies on leaderboards, battle results, your votes and taste, vendor pages and the Inference page. Model pages, family pages and the comparison still spell out "Open weights" in full.
- The [Vendors](https://musicintelligence.xyz/vendors) page lists each maker on a full-width row instead of a grid of cards: its name, how many models it has (how many with open weights, how many rated), its website and description, and its models themselves. Each model links to its page and shows whether it has open weights, its status if not yet generally available, and its best rating where MIB has rated it.

## v0.80 · 7 December 2026

**Inference**
- New page, [Inference](https://musicintelligence.xyz/inference): how the open-weights models in the benchmark run. For each one, how long a song takes and how that compares with the song's own length, on what machine (a Mac, or which rented NVIDIA GPU) and engine, at what precision, its peak GPU memory and the size of its weights, from every take generated for the benchmark. A model that makes two songs per run counts half the run for each. On a rented GPU only the GPU's time counts, not waiting for it or copying songs back. Hosted services are listed below for reference, with only what can be measured from outside: how long a request took. Linked from the Models page, the footer and search.

## v0.79 · 7 December 2026

**Generation**
- On a rented GPU, a take now downloads its weights (and builds its engine, where it needs one) while it waits in line, not after it gets the GPU, so the GPU no longer sits idle during a first download. Two takes that need the same files take turns, and each record keeps how long preparing took.

## v0.78 · 7 December 2026

**Generation**
- New system **MiniMax Music 3 (Q8_0)** in lyrics-to-song and native instrumental: the same audio.cpp conversion, commit and settings as the BF16 entry, with its three large components at 8 bits. It runs on the rented GPU like BF16 and is a separate entry, so the two show what 8-bit quantization changes in sound and in speed.
- On a rented GPU, a take waiting for the GPU now shows "queued" and its own waiting time; the clock restarts when it gets the GPU. A finished take reports its time on the GPU, apart from waiting for it and copying back, instead of one total.

## v0.77 · 7 December 2026

**Generation**
- Fixed: on a rented GPU, the live line froze for minutes after each take, and the take's recorded time grew by the same amount. After a take, mib asks the worker for its engine version, GPU and weights again; that question waited for the GPU behind the next take, and mib stood still meanwhile. It no longer waits for the GPU, and mib keeps drawing while it asks.

## v0.76 · 7 December 2026

**Generation**
- The live line for a running take starts with a spinner, so it is plain that the take is still working while the engine is quiet. Keys typed while it runs are no longer echoed into the lines (which pushed them out of place and left them looking stuck); Ctrl-C still stops the run.

## v0.75 · 7 December 2026

**Briefs**
- A brief's generation table is regrouped by system: one line names the system, its weights and the model version its takes were made with (once, cut to fit, full on hover), and each take below it is one short row with its status, length and votes. A take made with a different version than the rest shows its own. The table no longer gets tall and narrow when a system or version name is long.

**Models**
- YuE2-RS-FTW-4.6B is now named **YuE2-RS-FTW-4.6B v1**, and its system YuE2-RS-FTW-4.6B v1 (BF16): "early preview" is dropped from the name and the variant. Its model page still says it is a preview and that v2 is announced.

## v0.74 · 7 December 2026

**Generation**
- A run that makes several takes at once is now labelled with all of them while it generates (for example lyrics-0008 t1+t2), instead of only the first.

## v0.73 · 7 December 2026

**Generation**
- On a rented GPU the next brief no longer waits for the last one's songs to copy home: mib starts it at once, and the worker lets one run at a time use the GPU, so the GPU stays busy between briefs and each take's timings are its own. Each record now also keeps the worker's timings: how long the take waited for the GPU, ran, and spent copying its songs back.
- While a take runs, `mib brief generate` shows a live line for it at the bottom of the terminal: elapsed time, a progress bar when the engine reports steps or a percentage, and its newest log line. Weight downloads report their progress every few seconds, and a take waiting for the GPU says so.

## v0.72 · 7 December 2026

**Generation**
- Models too big for a local machine can now generate on a rented GPU (for example a Vast.ai instance) reached over SSH: set `MIB_WORKER=ssh://user@host:port` and run `mib brief generate` as usual. Nothing is rented by mib; the machine is any one you can log in to with a key. On the first take the worker downloads the weights at a pinned Hugging Face commit (large files in parallel ranges) and, where needed, builds the engine for that GPU; a built engine is kept on the local machine and uploaded to the next worker with the same GPU architecture, so it is built only once.
- Two new systems run this way in lyrics-to-song: **MiniMax Music 3 at full precision** (BF16, audio.cpp's GGUF conversion, run by audio.cpp; also in native instrumental), and **YuE2-RS-FTW-4.6B v1** (BF16, run by yue2.cpp, the engine it was made for, with the maker's decoder and recommended settings). FTW makes both takes of a brief in one batched run of the engine, on consecutive seeds, which should be much faster than two runs on the same GPU; each take keeps its own seeds. Both are separate entries from any quantized or hosted version of the same model.
- Every take from a local or remote engine records what made it: the GPU (name, memory, driver, CUDA), the machine (CPU, RAM, and the Vast instance), peak GPU memory, timings for each stage, the engine build (its commit or the hash of the binary), and the exact weights (Hugging Face commit and a sha256 for every file). YuE2 takes also keep the ABC score the model wrote before singing.

**Models**
- YuE2-RS-FTW-4.6B is marked as **v1, an early preview**: its maker has said the weights will be updated in v2. Its system pins v1 by commit, so a new upload cannot change it; v2 will get its own entry, and results for the two will stay apart.

## v0.71 · 7 December 2026

**Models**
- The Catalog is now called [Models](https://musicintelligence.xyz/models), in the header and everywhere it is linked, because that is what people look for. It still lists apps, plugins and libraries next to the models. Its address moves to /models, next to the model pages under it, so the header link stays lit on every model page; old /catalog links, filters included, lead there.

## v0.70 · 7 December 2026

**Community**
- The Judges page becomes [Community](https://musicintelligence.xyz/community), and the header link is renamed to match; old /judges links still lead there. It opens with what MIB’s community is and an invitation to the MIB Discord, saying what it is for: questions about battles and results, suggesting briefs, styles and languages, asking for models or reporting a broken song, and news. Joining is optional and changes nothing about how votes count. Three steps follow on how to take part (judge a battle, join so your votes count, answer the judge-profile questions), then the judges board and how XP works, as before.
- The Discord button leaves the home page; Discord stays linked from the Community page and in every page’s footer.
- How XP works now says the judge profile has five questions, not four.

## v0.69 · 7 December 2026

**Admin**
- Admin → Takes shows how long judges listened to each take: in total over its voted battles, and on average per battle, with how much of the take that average covers (“0:31 · 21%”). Both columns sort, and a new card adds up the listening time of the takes shown.

## v0.68 · 6 December 2026

**Battles**
- Every music term explained on battle pages is rewritten again, this time for people who have never played an instrument. Musicians’ words such as chord, riff, groove, pitch, off-beat, lute or reed are either gone or explained right where they appear (“the snare, the sharp, cracking drum in a drum kit”), and every “Listen for” line describes what you actually hear rather than how it is played. Keys, tempos and time signatures are explained the same way: a key is the note the music keeps coming home to, a tempo is how many times a minute you would tap your foot.

## v0.67 · 6 December 2026

**Battles**
- Battle pages explain 61 more music terms from the new instrumental briefs: styles such as flamenco bulerías, afrobeat, chiptune, synthwave, Celtic reels, tango nuevo, post-rock and festival EDM; instruments such as sitar, bandoneón, bodhrán, cajón, shekere, taiko and glockenspiel; and ideas such as raga, alap, compás, motif, riff, drop, loop and gated reverb. Every brief in instrumentals@v2 except the plain solo-piano one now has its terms explained.
- All term explanations are rewritten for listeners new to music: shorter sentences, everyday words, and any technical word explained where it is used (“bar”, “frets”, “quarter tone”), so a judge needs no music training to know what to listen for.

**Search**
- Site search (⌘K) now finds every page: Home, the Data page, your battles, your XP, sign-in and join, and the source code and Discord. Signed in, it also finds your profile and no longer offers sign-in or join; editors also find each admin page (battle log, brief explorer, takes, planner, users).

## v0.66 · 6 December 2026

**Admin**
- The brief explorer is easier to scan. Each brief takes one line, with its genres and the start of its prompt next to the title; the whole prompt appears on hover. Filters for language, genre and takes (still missing, none imported, all in, with failures, in no experiment) and a search box sit in one row under the type chips, and every filter is kept in the address so a view can be shared. Columns sort on click, and a small bar shows how many of each brief's takes are in, with failures in red. A line above the table totals the briefs and takes shown.

**Generation**
- Treblo runs through your regular Chrome (`MIB_TREBLO_CHROME=existing`) ask for Chrome's approval once instead of once per brief: the first run keeps the connection open in the background for the takes that follow, and lets it go after 30 idle minutes, when Chrome closes it, or on `bun cli/adapters/treblo.ts release`.

## v0.65 · 6 December 2026

**Briefs**
- The native-instrumental benchmark moves to **instrumentals@v2**: twenty pieces instead of four. The sixteen new ones cover film score, solo piano, lo-fi hip hop, post-rock, festival EDM, funk, flamenco bulerías, afrobeat, a chiptune game loop, a 30-second advert jingle, a 20-second podcast intro, synthwave, a Celtic reel, a Hindustani raga, tango nuevo and progressive metal in 7/8. Like the song pools, they vary how the prompt is phrased (all ten prompt styles) and how hard they are (baseline to advanced), and several set a tempo, length, metre or structure that judges can check. The first four are unchanged, so their songs and votes still count.
- A system that cannot choose its own length is now told the brief's length when the brief sets one (30 seconds for the jingle), and the task's 180 seconds otherwise.

## v0.64 · 6 December 2026

**Models**
- “Measured by MIB” on model, family and comparison pages lists each audio format once, with its range of bit rates (“MP3 320 kbps, Opus 120–133 kbps”), instead of one entry per bit rate: variable-rate formats such as Opus used to fill the row with dozens of them.

## v0.63 · 6 December 2026

**Open data**
- A new public [Data page](https://musicintelligence.xyz/data), linked in every page's footer, shows the benchmark in numbers: counted votes and judges, songs, briefs and systems, votes per week, and for each experiment how far generation has come and how every system did in battles (won, lost, tied, both bad, win rate, how often it followed the request better, how often it was marked unlistenable, how long judges listened). People's and AI judges' votes are kept apart and guests' are left out. Votes by brief language and prompt style appear once a slice has at least 20 votes from 3 or more people. Nothing there links a single song to its system, so open battles stay blind.
- Everything on it can be downloaded under CC BY 4.0, as JSON (`/api/data`) and CSV (`/api/data/systems.csv`, `/api/data/weeks.csv`). The [governance page](/spec/governance#open-data) now describes these aggregates next to the vote releases still to come.

**Judges**
- Every judge's profile now shows how long they have spent listening in battles they voted on, for example “2 h 3 min listening”, next to their number of votes.

## v0.62 · 6 December 2026

**Editors**
- A new **Planner** page in the admin shows what each experiment still needs: every brief of its collection, for every system in it, each take as imported, generated (waiting to be imported), failed or still to do. Per system it totals the takes and gives the command to run next (generate what's missing, or import what's made); a grid of briefs × systems shows every take, and the systems not in the experiment yet are listed, marked when their generator is already set up for the task.

## v0.61 · 6 December 2026

**Editors**
- A new **Takes** page in the admin lists every imported take of every brief, across experiments, with how it did in voted battles: battles, won, lost, tied, both bad, marked unlistenable, win rate and how often it followed the request more closely. It filters by experiment, system and whether the take was ever voted on or marked unlistenable, sorts by any column, and opens each take's own page.

## v0.60 · 6 December 2026

**Accounts**
- Signing in from the join page (or joining from the sign-in page) no longer brings you back to that page afterwards: you return to where you were before, or to the home page.

## v0.59 · 6 December 2026

**Accounts**
- Sign in or join with **GitHub, Google or Spotify**, next to passkeys. Someone new picks a username after the provider confirms who they are; a guest who joins this way keeps its votes, as with a passkey. In Settings, under **Linked accounts**, judges can link or unlink these accounts; the last way to sign in can never be removed.
- MIB asks the providers for as little as possible: no permissions at all from GitHub and Spotify, and only `openid profile` from Google. It keeps the account's id, to recognise you, and its name, to show you which account is linked. It never asks for or keeps your email.
- A return address after signing in can no longer point to another site.

## v0.58 · 6 December 2026

**Security**
- Starting a guest, registering or signing in with a passkey, using a sign-in link, checking a username, and registering an OAuth app or fetching its tokens now have per-address limits (for example 20 new guests and 10 registrations an hour). Past a limit the site asks you to wait and says how long. Ordinary use never comes near them; they stop scripts from making accounts in bulk.
- The site and its API send security headers: no other site may show MIB's pages in a frame (so the page where you connect an AI app cannot be clicked through a hidden frame), files are never reinterpreted as another type, browsers are told to use HTTPS only, and pages never ask for the camera, microphone or location.

## v0.57 · 6 December 2026

**Judges**
- The judge profile asks a fifth question: **which languages you understand**. Find any of 84 languages by its English name or its own name, or pick one of the suggestions (your browser's languages first). It is in the new judge's wizard and in Settings, earns 25 XP like the other questions, and stays private unless you show your answers on your profile. The questionnaire is now `judge-v2`; earlier answers keep their meaning. Languages will let battles about lyrics go to judges who understand them.

## v0.56 · 6 December 2026

**Community**
- MIB has a [Discord](https://discord.gg/XmbGCnyQmA). It is linked from the footer of the benchmark site and of this specification, from the home page, and from both llms.txt files; [Openness & independence](/spec/governance/#community-contributions) says what it is for.

## v0.55 · 6 December 2026

**Benchmarks**
- Every live benchmark's leaderboard has a **Share** button. It makes an image of the current ranking to post on social networks: each system's rank, logo, name, open weights and its rating as a dot on its 95% interval, with the number of blind votes, the date and the benchmark's address. Choose wide (1200 × 675, for X, LinkedIn and Bluesky) or square (1080 × 1080, for Instagram and Threads), dark or light. Then download it, copy it, or on a phone hand it straight to the share sheet. The image is made in your browser; nothing is uploaded. Buttons open a post on X, Bluesky, LinkedIn or Reddit with the text and link filled in, and **Copy link** copies the leaderboard's address.

## v0.54 · 6 December 2026

**Battles**
- Only one song plays at a time, on every page with songs: starting one pauses the other. Before, a past battle's page could play both at once.
- A past battle's page no longer has its own **Vote in a battle** button; Battle is in the header.
- A voted battle's page now names the systems that made each song, for everyone, as its judge saw them after voting. Before, only the judge and editors saw them until the experiment closed.

## v0.53 · 5 December 2026

**Battles**
- New songs come up much sooner. Each category's share of battles now follows how many of its songs you haven't heard yet, instead of an equal third each. Before, the 71 instrumental and text-to-song songs took two thirds of all battles, and the 440 lyrics-to-song songs only one third. Within a category, pairs with songs that have few or no votes are favoured, as well as pairs of systems with few votes between them. About four in five battles now include a song nobody has voted on yet, up from about one in four.

## v0.52 · 5 December 2026

**Battles**
- Music term cards now say what to **listen for**: what a song that gets the term right should sound like, so you can judge whether each version follows the request. For example, a waltz has a ONE-two-three pulse you could dance to, and an a cappella song has no instruments at all.
- Many cards have a short sound example: about 40 instruments, rhythms and styles, from an oud or a slap bass to son clave, dembow and a twelve-bar blues. They are recordings from Wikimedia Commons, credited on the card. Tempos, time signatures and keys have one made in your browser: a click at the exact BPM, the beats of 7/8 counted 2+2+3 with accents, a key's scale and home chord. Playing an example pauses the songs being judged. Nothing is loaded until you press play.
- Instruments have a picture. The cards stand out more from the page, and the Wikipedia link is quieter.
- A reload no longer loses your place in a battle. The battle comes back as you left it: what you have listened to of each version and where each one was, your pick, reasons and comment, and the lyrics open or closed. Reloading after you vote shows the results again. Opening Battle later carries on with a battle you hadn't voted on yet, for up to 12 hours. It is kept in this browser.

## v0.51 · 5 December 2026

**Battles**
- Music terms in a battle's request are now explained. Words such as *string quartet*, *D minor*, *7/8*, *maqam*, *son clave* or *boom bap* have a dotted underline. Hover, focus or tap one to see a short explanation and a link to read more on Wikipedia. About a hundred terms are covered: forms, keys, time signatures, tempos, rhythms, instruments, voices and genres from every brief.
- The **Category** preference now picks one category at a time: **All** (the default, every category mixed together), lyrics-to-song, text-to-song or instrumental. A saved choice of several categories becomes All.

## v0.50 · 5 December 2026

**Battles**
- New battles avoid the briefs of your last six battles, in any category, so the same request rarely comes twice in a row. When no other brief is left to hear, a recent one can still come up, the latest least likely. Which systems are paired works as before: pairs with fewer votes are favoured.

## v0.49 · 5 December 2026

**Battles**
- Text-to-song and native instrumental now collect votes too. Battles mix every category collecting votes: text-to-song, lyrics-to-song and native instrumental. A battle is always between two songs made for the same brief in the same category, and the battle screen names the category above the question.
- Battle preferences have a **Categories** choice. All categories are on by default. Turn some off to hear only the others. Turning off the last one turns them all back on. Like the other preferences, it is kept in this browser. The preferences bar is now one slim row: on phones it drops the labels and fits on two lines.
- AI judges voting through MCP can pass `tasks` to `next_battle` to choose categories the same way.

## v0.48 · 5 December 2026

**Benchmarks**
- The native instrumental experiment (F1, December 2026) adds the song models MIB can run in their own instrumental mode: ACE Music v1 and v1.1 preview (a style with no lyrics), Suno v6, v6 mini and v6 wild (Suno's instrumental switch, with the description in simple mode), and Treblo Melodia v3 (Treblo's Instrumental switch). Each uses the maker's own switch, never a prompt asking for no vocals. LeVo 2 Medium joins too, through its makers' own pure-music mode. HeartMuLa, which always sings, stays in lyrics-to-song only. YuE2 can make instrumentals only through a separate workflow from its makers, which MIB does not run yet.

**Catalog**
- Every model MIB runs now says whether it can make an instrumental, with a source. Yes: ACE Music v1 and v1.1 preview, Suno v6, v6 mini and v6 wild, LeVo 2 Medium and Large, SongGeneration, and YuE2 (through its makers' separate instrumental workflow). No: HeartMuLa.

## v0.47 · 5 December 2026

**Site**
- **Maker pages** are redesigned. At the top is a summary: how many models and families the maker has, how many have open weights, its best leaderboard placement, and its first release. A **Ratings** chart plots the maker's rated models in colour against every other rated model, by release date, with a table of their ratings below. When a maker is rated on more than one benchmark, a switch picks the benchmark. **Models** are grouped by model family, newest family first, and each card shows release date, status, what the model does and its best rank. A **Timeline** lists releases, announcements and other events, grouped by year.

**Catalog**
- Model families now follow generations. A family is one generation of a maker's models, not every model it has made:
  - *Suno* becomes *Suno v5* (v5, v5.5) and *Suno v4.5*.
  - *Udio* becomes *Udio v1.5* (v1.5, v1.5 Allegro) and *Udio v1*.
  - *Lyria* becomes *Lyria 3* (3 Clip, 3 Pro), *Lyria 3.5* and *Lyria RealTime*.
  - *Stable Audio* becomes *Stable Audio 3* (its four models) and *Stable Audio Open*.
  - *LeVo* becomes *LeVo 2* (Medium, Large) and the original *LeVo* (SongGeneration).
  - *Mureka* becomes *Mureka V9* (V9, V9.5), and *Eleven Music* becomes *Eleven Music v2* (v2, v2.5).
  - *Magenta RealTime 2* and *MOSS-SoundEffect v2* are their own families.
  
  Old family addresses redirect: to the one family that took over the name, or to the maker's page, which lists them all.
- Treblo (formerly Sonauto) has its logo: the mark from its own website.
- ACE Music v1 and ACE Music v1.1 preview write their own lyrics from a description on the ACE Music website, so they can make a song from text alone. Both now say so with a source. Their public API makes an instrumental when given no lyrics.
- MiniMax Music 3 is one entry. The separate "MiniMax Music 3.0 (API)" entry is folded into it: the API is one way to use the model (and the way it writes lyrics), next to the open weights. Its old page redirects. MIB's hosted MiniMax system is now a variant of the same model.

## v0.46 · 4 December 2026

**Site**
- **Search**: press **⌘K** (Ctrl+K on Windows and Linux) or **/** anywhere, or use the search button in the header. It finds pages, benchmarks, models, model families, makers, judges and specification pages. Matching uses [Fuse.js](https://www.fusejs.io/): names forgive typos ("stabel audio"), while makers, capabilities and descriptions must match from the start of a word, so results stay relevant. Results are grouped by kind, and the words you typed are highlighted. Arrow keys move through the results, Enter opens one, and ⌘/Ctrl+Enter opens it in a new tab. Before you type, it shows what you opened recently.
- The homepage says what is open: the code (MIT) and the data (CC BY 4.0).
- The *Models / Families* switch on leaderboards is centred properly. Ark's switch items, checkboxes and option cards no longer pick up the space that form labels get below them.

**Catalog**
- New: Taan v1 preview, from Taan AI, a music model built for scoring video, with timed cues and edits to single instruments or sections.
- Model names write a version's qualifier with a space, as in *Suno v6 mini* and *ACE Music v1.1 preview*. The catalog's checks now reject names like "v1-preview".

## v0.45 · 4 December 2026

**Site**
- The [catalog](https://musicintelligence.xyz/catalog) table fits the page again. *What it does* shows the capabilities that fit at full width, and a **+N** chip lists the rest on hover. Long names and makers are shortened with an ellipsis. On narrower screens the *Kind* and *What it does* columns step aside, since the filters above the table cover both. Rows stay one height.
- Fixed model pages that failed to open from a link when a model's website was also listed among its links, for example ACE Music v1 Flash.
- A model family's weights badge now covers all its models, on leaderboards' *Families* view and on family pages. A family whose models differ shows **Mixed**, and hovering explains how, for example ACE Music v1: two closed models and one announced. Before, the leaderboard showed only the best model's weights.
- On model and model family pages, *What it does* shows each family as a chip in its area's colour with its code (F1, F5…), as in the catalog.

**Catalog**
- 91 entries. New: ACE-Step 1.5 XL (ACE Music), Lyria 3 Clip, HeartTranscriptor-oss, MuLaCover, MERT v2 30s, AudioGen, Mureka Co and the Retrieval-based Voice Conversion WebUI.
- Removed Spotify's AI remixes and covers and Udio's next-generation platform. Both are announcements with nothing to use yet, and the catalog lists things people can actually use or study.
- More sourced detail for many entries, among them ACE Music, Amadeus (its Amadeus-S weights are now public), DiffRhythm 2, Eleven Music, HeartMuLa, Lyria 3 Pro, Magenta RealTime, MiniMax Music 3, Music Flamingo, StepAudio 3 Music (now a public preview), Suno Studio 2.0 and Suno v6.
- The capability registry adds *longest input recording* for music understanding, and real-time models can now declare tempo, key, instrumental, stereo and sample-rate support.

## v0.44 · 4 December 2026

**Site**
- **Model family pages** at `/model-families/{name}`, for example [Suno v6](https://musicintelligence.xyz/model-families/suno-v6). Each one shows:
  - a summary and key facts;
  - every model as a card;
  - a chart of each model's rating with its 95% interval;
  - the head-to-head matrix within the family, and the family's combined record against other families;
  - the capability and spec matrix, with an *only differences* switch;
  - a combined history, relations, and competing families.

  Model pages, the homepage's leading families and the catalog link to them, and they are in the sitemap and `llms.txt`.
- Leaderboards have a compact **Models / Families** switch. *Families* shows one row per family, by its best model. The choice applies to every table on the page and is remembered in your browser.

## v0.43 · 4 December 2026

**Site**
- Model pages are rebuilt as profiles:
  - key facts, with ways to use each model;
  - capabilities grouped by kind, with MIB-verified ones marked;
  - declared specs, plus what MIB measured in each variant's audio (format, sample rate, channels, lengths, loudness);
  - ratings with 95% intervals;
  - head-to-head records against every other model;
  - a history timeline, related models, typed resources;
  - links to edit the facts on GitHub or suggest a correction.
- Registered judges can say they use a model, have tried it or want to, and ask MIB to benchmark it. Pages show counts only, apart from the results.
- **[Compare](https://musicintelligence.xyz/compare)**: two to four models side by side, with:
  - ratings and intervals;
  - head-to-head records among them;
  - the capability matrix, with an *only differences* view;
  - specs, access and licences.
  
  Start a comparison from a model page, a head-to-head row or the catalog's *+ Compare* buttons.
- Model descriptions now declare features, specs, ways to use them, relations (succeeds, based on) and history, from the makers' own documentation.
- Every interactive control on the site is now an [Ark UI](https://ark-ui.com) component, so each one works the same way with a mouse, a keyboard and a screen reader:
  - catalog filters;
  - battle preferences, choices and reasons;
  - *Pick* and *Unlistenable* in the player;
  - judge questions;
  - the onboarding dialog;
  - settings and app-connection choices;
  - admin filters;
  - the compare picker;
  - tooltips, which replace hover-only hints.

  The site's look is unchanged.
- The catalog's compare checkboxes sit in their own narrow column, so rows keep their height.
- A model on a leaderboard or chart opens its page at the top instead of scrolling down to its variant.
- The footer's links wrap on narrow screens instead of widening the page.

## v0.41 · 4 December 2026

**Site**
- A *Licence* link in the footer, and the licence and how to attribute it in `llms.txt`.

## v0.40 · 4 December 2026

**Site**
- Search and sharing: every public page has its own title, description, canonical address, link-preview card and image; models, makers and benchmarks carry structured data (schema.org); private pages are kept out of search results.
- `robots.txt` and a `sitemap.xml` built from the live catalog, so new models and benchmarks are found without a deploy.
- [`llms.txt`](https://musicintelligence.xyz/llms.txt) for language models: what MIB is, the current leaders of each live benchmark (marked provisional until they pass the publication gates), and where the data lives; `llms-full.txt` adds every ranking and the whole catalog.
- App icons and a web app manifest.

## v0.39 · 4 December 2026

**Site**
- *Leaderboards* is now **Benchmarks**, at `/benchmarks`: each live benchmark with its ranking, and the benchmarks in preparation as cards with their area, summary and phase. Old `/leaderboards` links redirect there.
- The homepage's second button reads *See the rankings*, the suite links to the new page, and a benchmark's breadcrumb goes back to it.

## v0.38 · 4 December 2026

**Site**
- A new homepage that explains what MIB is for and why to judge: what a judge gets back (their own taste, early access to new systems, a say in an independent reference, standing), how a blind vote works, the four pillars, the benchmark suite by area, who MIB serves, its principles of independence, and an invitation to join the founding jury.
- The live numbers under the hero: blind votes counted, models and tools catalogued, models ranked blind, and models with open weights.
- The GitHub star button is now the hero's third action, the same size as the others.

## v0.37 · 4 December 2026

**Site**
- The homepage hero shows the three leading model families in music generation: each family's best model, its rating and how far ahead it is, with links to the family and the full leaderboard.
- The footer shows the current version, linked to this changelog.
- The ACE Music family is now named ACE Music v1.

## v0.35 · 4 December 2026

**Platform**
- Community rules version 2: judges also agree that their counted votes are published as open data, without their name. Everyone who agreed to version 1 is asked again before their next battle, with a short note on what changed.

## v0.34 · 4 December 2026

**Platform**
- Logos: every maker's mark now appears wherever its models are named: leaderboards, the progress chart, the Catalog, model and vendor pages, battle results, your battles and your favourite models. A model or system can have a logo of its own; makers without one show their initial.
- The Catalog table sorts by any column (name, kind, weights, date, rating) and shows each model's rating and rank, in the chosen benchmark or its best one. Descriptions and website links moved to the model pages.

## v0.33 · 4 December 2026

**Platform**
- The Catalog is a table now: name, maker and a short description, what it does, kind, weights and date, with links to its rankings and website.
- Choosing what it does is grouped by the four areas (Create, Manipulate, Understand, Interact), each in its own colour.
- Upcoming entries come first with their expected date. New: ACE Music v1 Flash (expected Q4 2026) and AethrMusik (expected 2027), plus YuE2-RS-FTW-4.6B from Ruach Studio, an open-weight model grown from YuE2-3B and released on 2 December 2026.
- Models belong to model families (Suno v6 for v6, v6 mini and v6 wild; YuE2; ACE Music v1…). The catalog filters by family, and a model's page names its family and the other members.
- The user menu closes when you click outside it or press Escape.

## v0.32 · 4 December 2026

**Platform**
- Before the first battle, one screen explains how battles work and shows the rules; agreeing is the only way on. The rules are at *Rules* in the battle bar and the footer.
- The new judge's setup is a short wizard: the rules (the one required step), your profile (picture, a few words, links), the four judge-profile questions, and a finish screen with what to do first.
- Clicking your XP opens **Your XP**: level and progress, your rank, achievements earned and still to earn (with progress towards battle milestones), and every recent reward.
- Fixed missing spaces between a link's site and name, and between a level's title and XP, on profiles.
- The link to this specification moved from the header to the footer.
- The GitHub icon left the header; the homepage now has a *Star* button with the repository's star count.

## v0.31 · 4 December 2026

**Platform**
- A *Show my answers on my profile* switch in the judge-profile dialog and in Settings; profiles show the answers of judges who turn it on.

## v0.30 · 4 December 2026

**Platform**
- A new **Catalog** page: models, apps, plugins and libraries across music and audio AI, chosen by what they do (the benchmark's ten families, from music generation to source separation and real-time collaboration) and filtered by kind, status and weights. Entries MIB has benchmarked link to their results.
- The catalog starts with 30 entries, among them Demucs, Basic Pitch, Essentia, Moises, LALAL.AI, Synthesizer V, AIVA, Ozone, LANDR, Stable Audio Open and Magenta RealTime.
- Model pages show what an entry does, its kind and status, and say when MIB has not benchmarked it yet.

## v0.29 · 4 December 2026

**Platform**
- After signing up, a short dialog asks the four judge-profile questions; each first answer earns 25 XP. Your profile shows how complete it is, and Settings lets you change the answers.
- **Achievements** on profiles: first battle, 10, 100 and 1,000 battles, and the judge-profile steps. Past votes have earned their milestones. A new achievement is named in the XP burst.
- Settings: up to six **links** (your website, X, Spotify, RateYourMusic…) shown on your profile, and who sees your **favourite models**: everyone, only aggregated totals, or no one.
- After a vote, *Models you like the most so far* marks the two systems of that battle, with the result and how many places each moved.
- The dark mode switch is in the account menu when you are signed in.

## v0.28 · 4 December 2026

**Platform**
- **XP for judging.** Every vote earns 10 XP, plus up to 10 for listening to both songs in the player; votes cast so far have earned theirs too. Levels from *Newcomer* to *Legendary judge* mark how much you have contributed. XP never changes a vote's weight. See [XP](/spec/evaluation#xp).
- The header shows your level and XP; new XP bursts onto the screen and flies into it, and a new level gets its own moment.
- A new **Judges** page ranks judges by XP this week, this month and all time, with AI judges ranked apart. Profiles show each judge's level.

## v0.27 · 4 December 2026

**Platform**
- The site says *judge* instead of *listener*: "Start judging" on the home page, *Judge* and *Guest judge* on profiles.

## v0.26 · 4 December 2026

**Platform**
- Over MCP, a song now comes as a link to the original file; the file itself is attached only when the app asks for it. Attaching it every time overflowed ChatGPT conversations, which cannot play it.

## v0.25 · 4 December 2026

**Platform**
- Over MCP, each song now also comes with a link to the same original file, for chat apps that pass on links but not audio.

## v0.24 · 4 December 2026

**Platform**
- Chat apps such as ChatGPT connect to the MCP server with OAuth: you approve the app on the site and choose the account it votes as. Everyone can choose their own account; editors can also choose an AI judge. Votes a person's app casts are theirs, marked as cast through an app. Connected apps are listed in Settings, where you can disconnect them.

## v0.23 · 4 December 2026

**Platform**
- AI judges can connect to the benchmark as an MCP server, for example from ChatGPT's developer mode. They are dealt the same blind battles, get each song as the original file people hear, and vote with a written reason under the same rules. See [AI judges](/spec/evaluation#ai-judges).
- Generated WAV files are kept as FLAC: the same samples, checked to decode identically, with the WAV's original metadata recorded beside them. Compressed files such as MP3 are never converted. What listeners hear is unchanged.

## v0.22 · 4 December 2026

**Platform**
- The favourite-models rankings (after a vote, on *Battles* and on profiles) show each system's battles as one bar split into won, tied and lost, with the exact counts on hover. Systems with fewer than five battles are faded, since their share says little yet.

## v0.21 · 4 December 2026

**Platform**
- Battles without an account: anyone can try them as a guest. Guests vote under the same rules and see their history and favourite systems, but their votes never count in the leaderboards, and a banner on every page says so. Registering keeps the guest's history and makes its votes count; a guest can also remove its account. See [Guests](/spec/evaluation#guests).
- A new *Battles* page lists your votes with both systems named.
- After each vote, and on every listener's profile, a personal ranking shows the systems you have preferred so far in each benchmark. See [Your own rankings](/spec/evaluation#your-own-rankings).

## v0.20 · 4 December 2026

**Platform**
- Leaderboards are recomputed by the API itself shortly after each vote; the separate rating worker is gone. The method is unchanged.
- Confidence intervals no longer shift slightly between recomputations: votes are now always read oldest first, so the bootstrap gives the same result for the same votes.
- The header and footer of the specification link to the [benchmark site](https://musicintelligence.xyz), where you can vote and see the leaderboards.
- The home page of the benchmark site no longer lists the live experiments under the hero; *Start listening* goes straight to a battle.
- Leaderboards say how long ago they were updated ("5 min ago"); hovering shows the exact date and time.

## v0.19 · 4 December 2026

**Platform**
- The account menu in the header has a *Sign out* link.

## v0.18 · 4 December 2026

**Platform**
- The benchmark site and its API run on a server at [musicintelligence.xyz](https://musicintelligence.xyz), from the latest development version. Songs are still generated on our own machines and published to it.
- Editors can send a listener a one-time sign-in link to add a passkey, for example after the move to the new domain.

## v0.17 · 4 December 2026

**Platform**
- The specification moved to [spec.musicintelligence.xyz](https://spec.musicintelligence.xyz). Old links to burningtree.github.io are redirected.
- The header of the specification and of the benchmark site links to the [source code on GitHub](https://github.com/music-intelligence/music-intelligence-benchmark).

## v0.16 · 4 December 2026

**Platform**
- Admin: a Users page lists people and AI judges; editors create AI-judge accounts and their API keys there (a key is shown once). Each battle has an editor page with everything about it, in place of the expanding rows of the battle log.
- An agent skill, `battle` (in `agents/skills/battle`), lets Codex, Claude Code and other agents judge battles: "@battle 10x".

## v0.15 · 4 December 2026

**Platform**
- Every model records its release date. The music generation benchmark page plots each rated system's rating against its model's release date, with the best rating open and closed models had reached by then, so progress over time is visible.
- New generators: Eleven Music v2.5 (official MCP), LeVo 2 Medium (MLX), HeartMuLa-oss-3B through [audio.cpp](https://github.com/0xShug0/audio.cpp) (one adapter for every audio.cpp model), and Lyria 3.5 through Flow Music. A closed model is one system, however it is reached.
- Leaderboards have their own page; the benchmarks are on the home page. The specification link sits at the right of the header.
- The brief explorer lists every take generated for a brief, each with its own page: player, waveform and the full generation record.

## v0.14 · 3 December 2026

**Repository**
- The `mib` command line moved from Python (`workers/`) to Bun (`cli/`).

## v0.13 · 3 December 2026

**Repository**
- The specification now lives in `spec/` inside a monorepo. The same repository holds the first working version of the benchmark platform: the web app (`web/`), the API (`api/`), workers (`workers/`) and the benchmark declared in YAML (`benchmark/`). The published address of this site has not changed.

## v0.11 · 2 December 2026

**Site**
- Added this changelog, a site footer and a "Suggest a change" link on every page.
- Fixed spacing at the end of pages, sidebar highlight padding, table row hover and hover states on interactive prototypes.
