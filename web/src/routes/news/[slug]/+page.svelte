<script lang="ts">
	// One story: an article (a long read, with its contents and the wire beside it) or a
	// brief (short news, with where it was reported).
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import Seo from '#lib/components/Seo.svelte';
	import Avatar from '#lib/components/Avatar.svelte';
	import Logo from '#lib/components/Logo.svelte';
	import NewsDiscussion from '#lib/components/news/NewsDiscussion.svelte';
	import NewsRelated from '#lib/components/news/NewsRelated.svelte';
	import NewsPlate from '#lib/components/news/NewsPlate.svelte';
	import NewsWire from '#lib/components/news/NewsWire.svelte';
	import NewsProse from '#lib/components/news/NewsProse.svelte';
	import { inline, markdown, plain } from '#lib/markdown.ts';
	import { NEWS_SECTIONS, NEWS_TONE, readingMinutes, type NewsItem } from '#lib/api.ts';
	import ArrowIcon from '~icons/iconoir/arrow-up-right';
	import LinkIcon from '~icons/iconoir/link';

	let { data } = $props();
	const n = $derived(data.item);
	const article = $derived(n.kind === 'article');
	const tone = $derived(NEWS_TONE[n.section]);
	const body = $derived(markdown(n.body ?? ''));
	const minutes = $derived(readingMinutes(n.words));
	const longDate = (iso: string | null) => (iso ? new Date(iso).toLocaleDateString('en-GB', { day: 'numeric', month: 'long', year: 'numeric' }) : '');
	const date = (iso: string | null) => (iso ? new Date(iso).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' }) : '');
	const edited = $derived(n.publishedAt && +new Date(n.updatedAt) - +new Date(n.publishedAt) > 36e5);
	const who = $derived(n.author ? n.author.name || `@${n.author.username}` : 'Music Intelligence');
	const host = (u: string) => {
		try {
			return new URL(u).hostname.replace(/^www\./, '');
		} catch {
			return u;
		}
	};

	// Sharing: the link, or a post with it.
	const url = $derived(page.url.origin + `/news/${n.slug}`);
	let copied = $state(false);
	async function copy() {
		await navigator.clipboard.writeText(url);
		copied = true;
		setTimeout(() => (copied = false), 1600);
	}
	const enc = encodeURIComponent;

	// How far through the piece the reader is: a thin line under the top bar.
	let progress = $state(0);
	let bodyEl = $state<HTMLElement>();
	onMount(() => {
		const update = () => {
			if (!bodyEl) return;
			const r = bodyEl.getBoundingClientRect();
			const total = r.height - window.innerHeight * 0.6;
			progress = total > 0 ? Math.min(1, Math.max(0, (60 - r.top + window.innerHeight * 0.1) / total)) : 0;
		};
		update();
		window.addEventListener('scroll', update, { passive: true });
		window.addEventListener('resize', update);
		return () => {
			window.removeEventListener('scroll', update);
			window.removeEventListener('resize', update);
		};
	});

	const jsonld = $derived({
		'@context': 'https://schema.org',
		'@type': 'NewsArticle',
		headline: n.title,
		description: n.dek ? plain(n.dek) : undefined,
		datePublished: n.publishedAt,
		dateModified: n.updatedAt,
		articleSection: NEWS_SECTIONS[n.section],
		wordCount: n.words || undefined,
		author: n.author ? { '@type': 'Person', name: who, url: `${page.url.origin}/u/${n.author.username}` } : { '@type': 'Organization', name: 'Music Intelligence' },
		publisher: { '@type': 'Organization', name: 'Music Intelligence', url: page.url.origin },
		mainEntityOfPage: url,
		image: n.imageUrl ? (n.imageUrl.startsWith('http') ? n.imageUrl : page.url.origin + n.imageUrl) : `${page.url.origin}/og/news/${n.slug}.png`
	});
</script>

<!-- v: raised when the image's design changes, as X and others keep the one they fetched. -->
<Seo title={n.title} description={n.dek ? plain(n.dek) : n.title} type="article" image={n.imageUrl || `/og/news/${n.slug}.png?v=2`} imageAlt={n.title} {jsonld} />

{#if article}<div class="progress" style:transform="scaleX({progress})" style:--tone={tone} aria-hidden="true"></div>{/if}

<div class="wrap story" class:brief={!article} style:--tone={tone}>
	<nav class="crumbs mono" aria-label="Breadcrumb">
		<a href="/news">News</a><a href="/news?section={n.section}" class="sec">{NEWS_SECTIONS[n.section]}</a>{#if !article}<span>Short news</span>{/if}
	</nav>

	<header class="head">
		<h1>{n.title}</h1>
		{#if article && n.dek}<p class="standfirst">{@html inline(n.dek)}</p>{/if}
		<div class="byline">
			{#if n.author}
				<a class="who" href="/u/{n.author.username}">
					<Avatar username={n.author.username} url={n.author.avatarUrl} size={36} />
					<span><b>{who}</b>{#if n.author.admin}<span class="team"><Logo />Team</span>{/if}</span>
				</a>
			{:else}
				<span class="who"><span><b>Music Intelligence</b></span></span>
			{/if}
			<span class="facts mono">
				<time datetime={n.publishedAt}>{longDate(n.publishedAt)}</time>
				{#if article}<span>{minutes} min read</span>{/if}
				{#if edited}<span title="Last changed {longDate(n.updatedAt)}">Updated</span>{/if}
			</span>
		</div>
	</header>

	{#if article}
		<figure class="cover">
			{#if n.imageUrl}
				<img src={n.imageUrl} alt={n.imageCaption || ''} />
			{:else}
				<NewsPlate seed={n.slug} {tone} label={NEWS_SECTIONS[n.section]} ratio="21 / 9" />
			{/if}
			{#if n.imageCaption}<figcaption>{n.imageCaption}</figcaption>{/if}
		</figure>
	{/if}

	<div class="cols">
		<div class="main">
			{#if !article}
				<p class="lede">{@html inline(n.dek)}</p>
			{/if}
			{#if body.html}
				<div bind:this={bodyEl}><NewsProse html={body.html} drop={article} small={!article} /></div>
			{/if}
			{#if n.sourceUrl}
				<a class="source" href={n.sourceUrl} target="_blank" rel="noopener noreferrer">
					<span class="mono">{article ? 'Source' : 'Reported by'}</span>
					<b>{n.sourceName || host(n.sourceUrl)}</b>
					<ArrowIcon />
				</a>
			{/if}
			{#if n.lead}
				<p class="lead-credit">Spotted by <a href="/u/{encodeURIComponent(n.lead.username)}">{n.lead.name || '@' + n.lead.username}</a>, who <a href="/news/links/{n.lead.link}">posted the link</a> for News.</p>
			{/if}

			<NewsRelated items={data.related} />

			<div class="share">
				<span class="mono">Share</span>
				<button onclick={copy}><LinkIcon />{copied ? 'Copied' : 'Copy link'}</button>
				<a href="https://x.com/intent/post?text={enc(n.title)}&url={enc(url)}" target="_blank" rel="noopener noreferrer">X</a>
				<a href="https://bsky.app/intent/compose?text={enc(`${n.title} ${url}`)}" target="_blank" rel="noopener noreferrer">Bluesky</a>
				<a href="https://www.linkedin.com/sharing/share-offsite/?url={enc(url)}" target="_blank" rel="noopener noreferrer">LinkedIn</a>
				<a href="#discussion" class="chat">{n.comments ? `Discussion (${n.comments})` : 'Discuss'}</a>
			</div>

			<NewsDiscussion path="/news/{encodeURIComponent(n.slug)}" me={data.me} />
		</div>

		<aside class="side">
			{#if article && body.headings.length >= 3}
				<nav class="toc" aria-label="In this story">
					<p class="side-h mono">In this story</p>
					<ol>
						{#each body.headings as h (h.id)}<li><a href="#{h.id}">{h.text}</a></li>{/each}
					</ol>
				</nav>
			{/if}
			{#if data.wire.length}
				<div class="side-wire">
					<p class="side-h mono">The wire <a href="/news">All news</a></p>
					<NewsWire items={article ? data.wire.slice(0, 4) : data.wire} compact />
				</div>
			{/if}
		</aside>
	</div>

	{#if data.more.length}
		<section class="more">
			<h2>More from News</h2>
			<div class="more-grid">
				{#each data.more as a (a.id)}
					<a class="card" href="/news/{a.slug}" style:--tone={NEWS_TONE[a.section]}>
						{#if a.imageUrl}<img src={a.imageUrl} alt="" />{:else}<NewsPlate seed={a.slug} tone={NEWS_TONE[a.section]} size="sm" ratio="3 / 2" />{/if}
						<span class="c-sec mono">{NEWS_SECTIONS[a.section]}</span>
						<b>{a.title}</b>
						<span class="c-meta mono">{date(a.publishedAt)} · {readingMinutes(a.words)} min</span>
					</a>
				{/each}
			</div>
		</section>
	{/if}
</div>

<style>
	.lead-credit {
		margin: 14px 0 0;
		font-size: 0.85rem;
		color: var(--muted);
	}
	.lead-credit a {
		color: var(--ink-2);
	}
	.progress {
		position: fixed;
		top: 59px;
		left: 0;
		right: 0;
		z-index: 30;
		height: 2px;
		background: var(--tone);
		transform-origin: 0 50%;
		pointer-events: none;
	}
	.story {
		padding-top: 34px;
		padding-bottom: 72px;
	}
	.crumbs {
		display: flex;
		gap: 10px;
		font-size: 0.7rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.crumbs > * + *::before {
		content: '/';
		margin-right: 10px;
		color: var(--line-strong);
	}
	.crumbs a {
		color: inherit;
		text-decoration: none;
	}
	.crumbs a:hover {
		color: var(--ink);
	}
	.crumbs .sec {
		color: color-mix(in srgb, var(--tone) 85%, var(--ink));
	}
	.head {
		max-width: 920px;
		margin-top: 22px;
	}
	h1 {
		margin: 0;
		font-size: clamp(2.3rem, 5.2vw, 4.1rem);
		font-weight: 760;
		line-height: 1.02;
		letter-spacing: -0.045em;
		text-wrap: balance;
	}
	.brief h1 {
		font-size: clamp(1.9rem, 3.6vw, 2.8rem);
		max-width: 26ch;
	}
	/* Hypertext: the catalogue's pages and the things the story names, linked in its words. */
	.standfirst :global(a),
	.lede :global(a) {
		color: var(--ink);
		font-weight: 520;
		text-decoration: underline;
		text-decoration-color: color-mix(in srgb, var(--signal) 70%, transparent);
		text-decoration-thickness: 1px;
		text-underline-offset: 4px;
		transition: color 0.12s, text-decoration-color 0.12s;
	}
	.standfirst :global(a:hover),
	.lede :global(a:hover) {
		color: var(--signal-ink);
		text-decoration-color: currentColor;
	}
	.standfirst :global(a[target='_blank'])::after,
	.lede :global(a[target='_blank'])::after {
		content: '↗';
		margin-left: 1px;
		font-size: 0.7em;
		vertical-align: 0.3em;
		color: var(--muted);
	}
	.standfirst {
		max-width: 58ch;
		margin: 20px 0 0;
		font-size: clamp(1.12rem, 1.7vw, 1.32rem);
		line-height: 1.48;
		color: var(--ink-2);
		text-wrap: pretty;
	}
	.byline {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 12px 24px;
		margin-top: 26px;
		padding: 14px 0;
		border-top: 1px solid var(--line);
		border-bottom: 1px solid var(--line);
	}
	.who {
		display: flex;
		align-items: center;
		gap: 12px;
		color: var(--ink);
		text-decoration: none;
	}
	.who > span {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.who b {
		font-weight: 620;
	}
	a.who:hover b {
		text-decoration: underline;
	}
	.team {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		padding: 3px 8px 3px 6px;
		border: 1px solid color-mix(in srgb, var(--signal) 40%, transparent);
		border-radius: 999px;
		background: var(--signal-soft);
		color: var(--signal);
		font: 600 0.62rem/1 var(--font-mono);
		letter-spacing: 0.08em;
		text-transform: uppercase;
	}
	.team :global(.logo) {
		width: 12px;
		height: 12px;
		color: var(--ink);
	}
	.facts {
		display: flex;
		gap: 10px;
		font-size: 0.72rem;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.facts > * + *::before {
		content: '·';
		margin-right: 10px;
	}
	.cover {
		margin: 30px 0 0;
	}
	.cover img {
		display: block;
		width: 100%;
		max-height: 620px;
		object-fit: cover;
	}
	.cover figcaption {
		margin-top: 8px;
		font-size: 0.8rem;
		color: var(--muted);
	}
	/* ── Text and its rail ─────────────────────────────────── */
	.cols {
		display: grid;
		grid-template-columns: minmax(0, 700px) minmax(0, 300px);
		justify-content: space-between;
		gap: 56px;
		margin-top: 38px;
	}
	.brief .cols {
		margin-top: 28px;
	}
	.lede {
		margin: 0;
		font-size: 1.22rem;
		line-height: 1.6;
		color: var(--ink);
		text-wrap: pretty;
	}
	.source {
		display: flex;
		align-items: center;
		gap: 12px;
		margin-top: 26px;
		padding: 14px 16px;
		border: 1px solid var(--line);
		color: var(--ink);
		text-decoration: none;
		transition: border-color 0.15s;
	}
	.source:hover {
		border-color: var(--tone);
	}
	.source .mono {
		font-size: 0.66rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.source b {
		flex: 1;
		font-weight: 620;
	}
	.source :global(svg) {
		width: 16px;
		height: 16px;
		color: var(--muted);
	}
	.share {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 8px 16px;
		margin-top: 36px;
		padding-top: 16px;
		border-top: 1px solid var(--line);
		font-size: 0.86rem;
	}
	.share .mono {
		font-size: 0.66rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.share a,
	.share button {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		padding: 0;
		border: 0;
		background: none;
		color: var(--ink-2);
		font: inherit;
		text-decoration: none;
		cursor: pointer;
	}
	.share a:hover,
	.share button:hover {
		color: var(--signal-ink);
	}
	.share :global(svg) {
		width: 14px;
		height: 14px;
	}
	.share .chat {
		margin-left: auto;
		color: var(--signal-ink);
		font-weight: 550;
	}
	/* The contents and the wire stay in view together while the text scrolls. */
	.side {
		position: sticky;
		top: 84px;
		align-self: start;
		display: flex;
		flex-direction: column;
		gap: 30px;
		max-height: calc(100vh - 104px);
		overflow-y: auto;
		scrollbar-width: none;
	}
	.side-h {
		display: flex;
		justify-content: space-between;
		margin: 0 0 6px;
		font-size: 0.68rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--ink);
	}
	.side-h a {
		color: var(--muted);
		text-decoration: none;
	}
	.side-h a:hover {
		color: var(--ink);
	}
	.toc ol {
		list-style: none;
		margin: 0;
		padding: 0;
		counter-reset: toc;
	}
	.toc li {
		counter-increment: toc;
		border-bottom: 1px solid var(--line);
	}
	.toc a {
		display: flex;
		gap: 10px;
		padding: 9px 0;
		font-size: 0.88rem;
		line-height: 1.35;
		color: var(--ink-2);
		text-decoration: none;
	}
	.toc a::before {
		content: counter(toc, decimal-leading-zero);
		font: 0.7rem/1.9 var(--font-mono);
		color: var(--muted);
	}
	.toc a:hover {
		color: var(--ink);
	}
	.side-wire :global(.day) {
		position: static;
	}
	/* ── More ─────────────────────────────────────────────── */
	.more {
		margin-top: 64px;
		padding-top: 18px;
		border-top: 1px solid var(--line);
	}
	.more h2 {
		margin: 0 0 18px;
		font-size: 1.25rem;
		letter-spacing: -0.02em;
	}
	.more-grid {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 26px;
	}
	.card {
		display: flex;
		flex-direction: column;
		gap: 8px;
		color: var(--ink);
		text-decoration: none;
	}
	.card img {
		aspect-ratio: 3 / 2;
		width: 100%;
		object-fit: cover;
	}
	.card b {
		font-size: 1.08rem;
		font-weight: 650;
		line-height: 1.25;
		letter-spacing: -0.012em;
		text-wrap: balance;
	}
	.card:hover b {
		text-decoration: underline;
		text-decoration-thickness: 1px;
		text-underline-offset: 3px;
	}
	.c-sec {
		margin-top: 4px;
		font-size: 0.66rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: color-mix(in srgb, var(--tone) 85%, var(--ink));
	}
	.c-meta {
		font-size: 0.68rem;
		color: var(--muted);
	}
	@media (max-width: 980px) {
		.cols {
			grid-template-columns: minmax(0, 1fr);
			gap: 40px;
		}
		.side {
			position: static;
			max-height: none;
		}
	}
	@media (max-width: 640px) {
		.more-grid {
			grid-template-columns: 1fr;
		}
		.share .chat {
			margin-left: 0;
		}
	}
</style>
