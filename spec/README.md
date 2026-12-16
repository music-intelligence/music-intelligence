# Music Intelligence — specification site

The specification of Music Intelligence, an independent ecosystem for exploring and advancing musical intelligence, built with [Astro](https://astro.build) as a static site.

## Run it

```bash
npm install
```

```bash
npm run dev
```

```bash
npm run build
```

Run these inside `spec/`. The built site is written to `spec/dist/`. Pushing changes under `spec/` to `main` deploys it to GitHub Pages via `.github/workflows/deploy.yml`.

## Versions and changelog

Every published change raises the version by one step (v0.10 → v0.11 → v0.12) and gets an entry at the top of `src/content/docs/changelog.md`. The version shown on the site comes from `VERSION` in `src/lib/nav.ts`.

## Editing the specification

Every chapter is a Markdown file in `src/content/docs/`. Frontmatter controls where it appears:

```yaml
---
title: Stem separation
description: One-sentence summary shown under the title and on the home page.
part: families        # overview | method | families | human | delivery | appendix
order: 23             # position in the navigation
code: M1              # optional family code (C1–I2), drives colour coding
phase: Phase 3        # optional roadmap phase chip
---
```

Callouts use GitHub-style alert syntax, so the files also read well on GitHub:

```md
> [!PRINCIPLE] Optional title
> Body text.
```

Kinds: `NOTE`, `PRINCIPLE`, `EXAMPLE`, `WARNING`, `MVP` (shown as “First release”).

### Diagrams and interactive prototypes

Chapters that contain figures are `.mdx` files. Import a component from `src/components/fig/` and use it like a tag:

```mdx
import Flow from '../../components/fig/Flow.astro';

<Flow
  title="How a separation test works"
  rows={[
    { boxes: [{ t: 'Reference stems → controlled mix', style: 'hl' }] },
    { boxes: [{ t: 'Separation system' }] },
    { boxes: [{ t: 'Compare with references', style: 'ink' }] },
  ]}
/>
```

| Component | What it shows |
| --- | --- |
| `Flow` | Top-to-bottom diagram from rows of boxes (tones: `create`, `manipulate`, `understand`, `interact`, `signal`) |
| `Battle` | A/B listening battle with task switcher, fake playback, votes and reason tags |
| `Checklist` | Instruction-adherence constraints with a live compliance score |
| `ParamChart` | Parameter sweep with a slider |
| `Diversity`, `EditQuadrant`, `RatingDist`, `Frontier`, `Windows`, `Modality` | Illustrative charts |
| `GenreGraph`, `GenreMixer`, `Matchmaking` | Interactive genre tools |
| `Profile`, `Leaderboard`, `Timeline` | Community, results and roadmap prototypes |

## Structure

| Path | Contents |
| --- | --- |
| `src/content/docs/` | Specification chapters (Markdown, MDX where figures are used) |
| `src/components/fig/` | Diagrams and interactive prototypes |
| `src/pages/index.astro` | Home page |
| `src/pages/spec/[...slug].astro` | Chapter layout: sidebar, contents, previous/next |
| `src/layouts/Base.astro` | Header, footer, theme toggle |
| `src/styles/global.css` | Design tokens and page styles |
| `src/styles/figures.css` | Figure and prototype styles |
| `src/lib/` | Navigation helpers and Markdown plugins |
