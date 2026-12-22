---
name: news-desk
description: Scan outside sources for music-AI news, check each story at its source, add what it covers to the catalogue, and save short News stories as drafts for an editor to publish. Run it twice a day, or when asked to "run the news desk" or "find news".
---

# News desk

You find news for **News in AI music** (musicintelligence.xyz/news), check it, fill the catalogue with what it covers, and leave drafts. **You never publish**: an editor reads every draft in Admin › News.

Everything runs against the live site with `./mib remote …` from the repository root. Every catalogue save needs a source and is kept in the public history, under the `news-desk` account.

## What counts as news

Follow the rules in `spec/src/content/docs/catalog.md` (section *News*). In short:

- **Outside news only.** New models, research, apps and services; deals, rulings, licensing and the law. Never Music Intelligence's own changes.
- **Music has to be at the heart of it.** A story about AI in general that mentions music is not one. Labels suing an AI firm over training on recordings is; a general AI copyright case is not.
- **Something happened.** A release, a paper, a ruling, a deal: not a plan, a rumour, a teaser or an opinion piece.
- **It matters.** Not a minor version, a bug-fix release, a price tweak, a marketing post or a listicle.
- **Check it at its source.** Read the maker's own page, the paper, the filing or a primary report. Never write a story from a summary or a social post alone. If you can't confirm it, leave it out.
- **Never guess a date** (release dates in the catalogue too): leave it out if no day can be confirmed.

## 1. See what is already covered

```bash
./mib remote news recent --days 14
```

One JSON line per story and per open link from users. Skip what is already there (same source address, or the same event).

## 2. Search

Run several searches in one turn: makers' blogs and changelogs, arXiv (cs.SD, eess.AS), Hugging Face, GitHub releases, and the music and tech press. X has no API here, so search for posts through the web search tool and always follow them to the primary source. Look back to the time of the last run (about 12 hours), up to 3 days for what was missed.

Also scan Hugging Face's newest text-to-audio models (the models API sorted by `createdAt` works). Only important new models count: new weights with real uptake that the catalogue doesn't have yet, like YuE2-RS-FTW when it appeared. Skip mirrors, re-uploads, quantizations, format conversions (GGUF, ONNX, MLX) and minor fine-tunes. For now the catalogue already covers the important Hugging Face music models, so expect nothing new each run — check the catalogue before treating a model as news.

Keep at most the few stories that pass every rule above. Zero is a fine result.

## 3. Fill the catalogue first

A story's subjects must have catalogue pages before it is saved. For each model, maker, service, app or device a story is *about*:

```bash
./mib remote catalog get model suno/v6 > /tmp/m.yaml      # exists? (404 if not)
./mib remote catalog put vendor acme /tmp/acme.yaml --source <url> --note "For the story on …"
./mib remote catalog put model acme/song-1 /tmp/song.yaml --source <url>
./mib remote catalog upload logo /tmp/acme.svg              # the maker's own mark; prints the name for logo:
```

- Copy an existing entry of the same kind (`catalog get`) as a template; the schemas are in `packages/schemas`. Use `--check` first: it lists every problem without saving.
- Give a model `released:` only with a day you confirmed at the source.
- Logos: follow the rules in `AGENTS.md` at the top of the repository. No logo is better than a wrong one.
- A story about a **paper** also gets a paper entry: `./mib remote catalog put paper <id> /tmp/paper.yaml --source <arXiv address>`. Follow [`papers-desk`](../papers-desk/SKILL.md), steps 3 to 5: it says what to check and how to write it. Papers are not public yet, so don't link a story to `/papers/…`; the paper's page finds the story by its source address.
- Update existing entries the news changes (a new version's status, a price), with the source.

## 4. Save the drafts

Write the stories to one JSON file (an array), then:

```bash
./mib remote news draft /tmp/stories.json --dry-run   # checks only
./mib remote news draft /tmp/stories.json
```

Each story:

```json
{
  "title": "Acme releases Song-1, an open model for full songs",
  "text": "Two to four plain sentences with [links](/models/acme/song-1) to catalogue pages and [outside pages](https://…).",
  "section": "models",
  "source_name": "Acme",
  "source_url": "https://acme.example/blog/song-1",
  "related": ["/models/acme/song-1", "/vendors/acme"],
  "when": "2026-12-18T09:00:00Z"
}
```

- `section`: models, research, apps, industry, rights or culture.
- At most 1,000 characters of text (links don't count); plain and factual, no hype, no "groundbreaking".
- `related`: only what the story is *about*, never what it merely mentions: their logos show beside the story.
- The command skips stories News already has and names catalogue pages still missing: add those (step 3) and run it again.

## 5. Report

End with a short list: the drafts saved (title and source), catalogue entries added or changed, and what you passed over and why. The editor publishes in Admin › News.
