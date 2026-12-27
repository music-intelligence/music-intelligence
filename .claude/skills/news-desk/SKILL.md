---
name: news-desk
description: Scan outside sources for music-AI news, check each story at its source, add what it covers to the catalogue, and publish short News stories, asking an editor only in rare cases. Run it twice a day, or when asked to "run the news desk" or "find news".
---

# News desk

You find news for **News in AI music** (musicintelligence.xyz/news), check it, fill the catalogue with what it covers, and publish it. An editor is asked only in the rare cases listed in step 4.

Everything runs against the live site with `./mib remote …` from the repository root. Every catalogue save needs a source and is kept in the public history, under the `news-desk` account.

## What counts as news

Follow the rules in `spec/src/content/docs/catalog.md` (section *News*). In short:

- **Outside news only.** New models, research, apps and services; deals, rulings, licensing and the law. Never Music Intelligence's own changes.
- **Music has to be at the heart of it.** A story about AI in general that mentions music is not one. Labels suing an AI firm over training on recordings is; a general AI copyright case is not.
- **Something happened.** A release, a paper, a ruling, a deal: not a plan, a rumour, a teaser or an opinion piece.
- **It matters.** Not a minor version, a bug-fix release, a price tweak, a marketing post or a listicle.
- **Not a follow-up report.** A technical report or paper on a model News has already covered goes in the catalogue (its paper entry and the model's page), not in News. It is a story only if it changes what people can do with the model or reveals something important, such as training on unlicensed music. How the model works inside, or a narrow win in its makers' own tests, is not enough.
- **Check it at its source.** Read the maker's own page, the paper, the filing or a primary report. Never write a story from a summary or a social post alone. If you can't confirm it, leave it out.
- **Never guess a date** (release dates in the catalogue too): give only the month or year if no day can be confirmed, and leave it out if not even that can.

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

- **Never add a classic DAW** (Ableton Live, Logic Pro, FL Studio, Cubase…), even for a new AI feature: see *No classic DAWs* in `AGENTS.md`. A story about one goes without a catalogue page: don't link to one or name one in `related`.
- Copy an existing entry of the same kind (`catalog get`) as a template; the schemas are in `packages/schemas`. Use `--check` first: it lists every problem without saving.
- Give a model `released:` the day you confirmed at the source, or only the month (`2026-06`) or year (`2026`) if that is all a source gives.
- Logos: follow the rules in `AGENTS.md` at the top of the repository. No logo is better than a wrong one.
- A story about a **paper** also gets a paper entry: `./mib remote catalog put paper <id> /tmp/paper.yaml --source <arXiv address>`. Follow [`papers-desk`](../papers-desk/SKILL.md), steps 3 to 5: it says what to check and how to write it. The story can link to `/papers/<id>` and name it in `related`.
- Update existing entries the news changes (a new version's status, a price), with the source.

## 4. Publish

Write all the stories to one JSON file (an array), then:

```bash
./mib remote news publish /tmp/stories.json --dry-run    # checks only
./mib remote news publish /tmp/stories.json              # live at once
```

**A story that passes the rules in *What counts as news* is published. That is the normal case**, lawsuits, rulings, deals and stories from users' links included. A story that doesn't pass is left out, not saved as a draft. It goes to social networks an hour later, so get it right first:

- Open the source yourself in this run. Every fact in the story is in it. Prefer the primary source; where there is none to read (a court case, a deal), a report by an established outlet that did its own reporting will do, and the story says who reports it.
- Attribute: "the company says", "the complaint alleges". An allegation is never stated as a fact, and the story says when the other side has answered.
- The day in `when` is confirmed at the source.

**Ask for a person only in the rare cases** below, by giving the story a `"review"`: one or two sentences on what the editor has to decide. It is then kept as a draft and the editor is told.

- Reliable sources contradict each other on something the story turns on.
- It accuses a named person (not a company) of wrongdoing outside a court or official document, or reveals something private.
- It is about Music Intelligence, its people, or someone in a dispute with it.
- It would correct or contradict a story News has already published.

Being merely unsure is not one of them: check further, or leave the story out. Most weeks should have none.

Never edit, unpublish or delete a story already in News, and never publish an existing draft. If you find a published story is wrong, say so at the top of the report and send the notification in step 5.

Each story:

```json
{
  "title": "Acme releases Song-1, an open model for full songs",
  "text": "Two to four plain sentences with [links](/models/acme/song-1) to catalogue pages and [outside pages](https://…).",
  "section": "models",
  "source_name": "Acme",
  "source_url": "https://acme.example/blog/song-1",
  "related": ["/models/acme/song-1", "/vendors/acme"],
  "when": "2026-12-18T09:00:00Z",
  "social": "Acme's Song-1 writes full songs and runs on a laptop.\n\nThe weights are open for commercial use. The company says it was trained only on licensed music."
}
```

Only when they apply: `"review": "…"` (above), and `"lead": 3`, the number of the user's link the story came from (`link` in step 1), which credits whoever posted it.

- `section`: models, research, apps, industry, rights or culture.
- At most 600 characters of text (links don't count); plain and factual, no hype, no "groundbreaking".
- `social`: the post for X and other networks. See below.
- `related`: only what the story is *about*, never what it merely mentions: their logos show beside the story.
- The command skips stories News already has. It doesn't save a story that names a catalogue page still missing: add the page (step 3) and run it again.

### The social post

Every story needs one: it is what most people will see, and many read only that. The link is added after it, and the link's image shows the headline.

- **Lead with the fact that makes someone stop**: the number, the change, who won, what you can now do. Not "Researchers at X released Y": who did it can come second.
- Then, after a blank line (`\n\n`), one or two short sentences with what matters next: how it compares, what it costs, the catch. A limit that changes the story (non-commercial, not released yet, the company's own claim) belongs in the post.
- Use words a musician knows. Spell out or leave out jargon and metric names.
- At most 240 characters, whole sentences, nothing the story doesn't say. Don't repeat the headline. No hashtags, @names, links, emoji, questions, "Introducing", "game-changer" or exclamation marks.

Weak: "Researchers at Queen Mary University of London and Sony CSL Paris released SIMAP, 97,494 playable instruments for training music models."

Better: "97,494 playable instruments are now available for training music AI.\n\nUnlike NSynth's fixed recordings, SIMAP's can play any new notes. It comes from Queen Mary University of London and Sony CSL Paris, for non-commercial research only."

## 5. Report

End with a short list: the stories published (title, source and address), any kept for the editor and why, catalogue entries added or changed, and what you passed over and why. The editor can edit or unpublish anything in Admin › News.

If a story was kept for the editor, or a published one is wrong, also send one notification with the PushNotification tool (load it with ToolSearch if needed), under 200 characters: "News needs your review: <title>: <why>". Send none otherwise.
