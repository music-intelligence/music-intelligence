<script lang="ts">
	// News: the front page. Short stories first: a feed of them, newest at the top, each one whole.
	// Long reads, when there are any, sit in the rail beside it. Written by the team in /admin/news.
	import { onMount } from 'svelte';
	import Seo from '#lib/components/Seo.svelte';
	import NewsPlate from '#lib/components/news/NewsPlate.svelte';
	import NewsFeed from '#lib/components/news/NewsFeed.svelte';
	import Ago from '#lib/components/Ago.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import { api, changeHref, changeKind, NEWS_SECTIONS, NEWS_TONE, readingMinutes, type NewsItem, type NewsSection } from '#lib/api.ts';
	import { newsPics, type NewsPics } from '#lib/news.ts';
	import RssIcon from '~icons/iconoir/rss-feed';
	import ChatIcon from '~icons/iconoir/chat-bubble';
	import ArrowIcon from '~icons/iconoir/arrow-right';

	let { data } = $props();

	// The rail stays in view; one taller than the window scrolls to its end first.
	let railHeight = $state(0);
	let windowHeight = $state(0);
	const railTop = $derived(windowHeight ? Math.min(84, windowHeight - railHeight - 24) : 84);

	const SECTIONS = Object.keys(NEWS_SECTIONS) as NewsSection[];
	const PAGE = 30;

	// More of the feed, older than what is shown.
	// svelte-ignore state_referenced_locally
	let older = $state<NewsItem[]>([]);
	let loading = $state(false);
	let done = $state(false);
	$effect(() => {
		void data.briefs;
		older = [];
		done = data.briefs.length < PAGE;
	});
	const feed = $derived([...data.briefs, ...older]);
	let morePics = $state<NewsPics>({});
	const pics = $derived({ ...data.pics, ...morePics });
	async function loadOlder() {
		const last = feed.at(-1)?.publishedAt;
		if (!last || loading) return;
		loading = true;
		try {
			const q = data.section ? `&section=${data.section}` : '';
			const { items } = await api<{ items: NewsItem[] }>(`/news?kind=brief&limit=${PAGE}&before=${encodeURIComponent(last)}${q}`);
			older = [...older, ...items];
			morePics = { ...morePics, ...(await newsPics(items, fetch)) };
			done = items.length < PAGE;
		} finally {
			loading = false;
		}
	}

	// What is new since the last visit: marked in the feed, and remembered on this device.
	let seen = $state<number | null>(null);
	onMount(() => {
		const prev = Number(localStorage.getItem('news-seen')) || null;
		seen = prev;
		const newest = Math.max(0, ...[...data.articles, ...data.briefs].map((n) => +new Date(n.publishedAt ?? 0)));
		if (newest) localStorage.setItem('news-seen', String(Math.max(newest, prev ?? 0)));
	});

	const today = new Date().toLocaleDateString('en-GB', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' });
	const date = (iso: string | null) => (iso ? new Date(iso).toLocaleDateString('en-GB', { day: 'numeric', month: 'short' }) : '');
	const title = $derived(data.section ? `${NEWS_SECTIONS[data.section]} · News in AI music` : 'News in AI music');
	const empty = $derived(!data.articles.length && !data.briefs.length);
</script>

<Seo
	{title}
	description="News in AI music: new models, research, apps, and the deals and rulings that matter, each story in a few lines with its source."
	path={data.section ? `/news?section=${data.section}` : '/news'}
/>
<svelte:head>
	<link rel="alternate" type="application/rss+xml" title="News in AI music · Music Intelligence" href="/news/rss.xml" />
</svelte:head>

<svelte:window bind:innerHeight={windowHeight} />

<div class="wrap news">
	<header class="mast">
		<div class="mast-top mono">
			<span>{today}</span>
			<a class="rss" href="/news/rss.xml" title="Follow News in a feed reader"><RssIcon />RSS</a>
		</div>
		<h1><a href="/news">News in AI music</a></h1>
		<p class="tag">What changes in music and audio AI: new models, research, apps, and the deals and rulings that matter. Each story in a few lines, with its source.</p>
		<nav class="sections" aria-label="Sections">
			<a href="/news" class:on={!data.section} data-sveltekit-noscroll>All</a>
			{#each SECTIONS as s (s)}
				<a href="/news?section={s}" class:on={data.section === s} style:--tone={NEWS_TONE[s]} data-sveltekit-noscroll>{NEWS_SECTIONS[s]}</a>
			{/each}
			<a class="to-links" href="/news/links">Links from users<ArrowIcon /></a>
		</nav>
	</header>

	{#if empty}
		<div class="empty">
			<NewsPlate seed="the-first-edition" tone="var(--signal)" ratio="5 / 1" size="sm" />
			<p class="e-h">{data.section ? `Nothing in ${NEWS_SECTIONS[data.section]} yet.` : 'The first stories are being written.'}</p>
			<p class="e-s">{#if data.section}<a href="/news">See all the news</a>{:else}Follow along with <a href="/news/rss.xml">RSS</a>, or talk about music AI in the <a href="/chat">Chat</a> meanwhile.{/if}</p>
		</div>
	{:else}
		<div class="paper">
			<main class="front">
				{#if feed.length}
					<NewsFeed items={feed} {seen} {pics} />
					{#if !done}
						<button class="older" onclick={loadOlder} disabled={loading}>{loading ? 'Loading…' : 'Older stories'}</button>
					{/if}
				{:else}
					<p class="quiet">No short stories{data.section ? ` in ${NEWS_SECTIONS[data.section]}` : ''} yet.</p>
				{/if}
			</main>

			<aside class="rail" bind:offsetHeight={railHeight} style:top="{railTop}px">
				{#if data.articles.length}
					<section>
						<h2 class="rule-h">Long reads</h2>
						<ol class="reads">
							{#each data.articles as a (a.id)}
								<li style:--tone={NEWS_TONE[a.section]}>
									<p class="kick"><span class="sec">{NEWS_SECTIONS[a.section]}</span><span>{date(a.publishedAt)}</span></p>
									<h3><a href="/news/{a.slug}">{a.title}</a></h3>
									<p class="mins mono">{readingMinutes(a.words)} min read</p>
								</li>
							{/each}
						</ol>
					</section>
				{/if}
				{#if data.added.length}
					<section>
						<h2 class="rule-h">New in the directory</h2>
						<ul class="added">
							{#each data.added as c (c.id)}
								<li>
									<MakerLogo logo={c.logo} name={c.name} size={24} />
									<div>
										<a class="lt" href={changeHref(c)}>{c.name}</a>
										<span class="lm mono">{changeKind(c)} · <Ago at={c.at} /></span>
									</div>
								</li>
							{/each}
						</ul>
						<a class="post-link" href="/history">All directory changes<ArrowIcon /></a>
					</section>
				{/if}
				<section class="judges">
					<h2 class="rule-h">Top links</h2>
					{#if data.links.length}
						<ol class="leads">
							{#each data.links as l, i (l.id)}
								<li>
									<span class="lr mono">{i + 1}</span>
									<div>
										<a class="lt" href={l.url} target="_blank" rel="noopener noreferrer ugc">{l.title}</a>
										<span class="lm mono"><b>{l.votes}</b> {l.votes === 1 ? 'vote' : 'votes'} · {l.site} · <a href="/news/links/{l.id}">{l.comments ? `${l.comments} comments` : 'discuss'}</a></span>
									</div>
								</li>
							{/each}
						</ol>
						<a class="post-link" href="/news/links">All links, or post one<ArrowIcon /></a>
					{:else}
						<p class="quiet">Users post what they find and vote; the best links become stories.</p>
						<a class="post-link" href="/news/links">Post the first link<ArrowIcon /></a>
					{/if}
				</section>
				<section class="follow">
					<h2 class="rule-h">Follow</h2>
					<a href="/news/rss.xml"><RssIcon /><span><b>RSS feed</b>Every story in your feed reader</span><ArrowIcon class="go" /></a>
					<a href="/chat"><ChatIcon /><span><b>Talk about it</b>Music AI news in the Chat</span><ArrowIcon class="go" /></a>
				</section>
			</aside>
		</div>
	{/if}
</div>

<style>
	/* The layout follows the width the page actually has (the sidebar may be open or folded), not the window's. */
	.news {
		container: news / inline-size;
		padding-top: 36px;
		padding-bottom: 64px;
	}
	/* ── Links from users ──────────────────────────────────── */
	.sections .to-links {
		margin-left: auto;
		display: inline-flex;
		align-items: center;
		gap: 6px;
		color: var(--ink-2);
	}
	.sections .to-links :global(svg) {
		width: 15px;
		height: 15px;
	}
	.leads li {
		display: grid;
		grid-template-columns: 18px minmax(0, 1fr);
		gap: 8px;
	}
	.lr {
		padding-top: 2px;
		font-size: 11.5px;
		color: var(--muted);
		text-align: right;
	}
	.lm b {
		font-weight: 600;
		color: var(--ink-2);
	}
	.added li {
		display: grid;
		grid-template-columns: 24px minmax(0, 1fr);
		gap: 10px;
	}
	/* A paper's title can be long. */
	.added .lt {
		display: -webkit-box;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		overflow: hidden;
	}
	.added,
	.leads {
		margin: 12px 0 14px;
		padding: 0;
		list-style: none;
		display: grid;
		gap: 14px;
	}
	.lt {
		display: block;
		color: var(--ink);
		font-weight: 600;
		font-size: 14.5px;
		line-height: 1.35;
		text-decoration: none;
	}
	.lt:hover {
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	.lm {
		display: block;
		margin-top: 3px;
		font-size: 11.5px;
		color: var(--muted);
	}
	.lm a {
		color: inherit;
	}
	.post-link {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		color: var(--signal-ink);
		font-size: 14px;
		text-decoration: none;
	}
	.post-link:hover {
		text-decoration: underline;
	}
	.post-link :global(svg) {
		width: 15px;
		height: 15px;
	}
	/* ── Masthead ─────────────────────────────────────────── */
	.mast {
		margin-bottom: 40px;
	}
	.mast-top {
		display: flex;
		justify-content: space-between;
		align-items: center;
		font-size: 0.7rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.rss {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		color: inherit;
		text-decoration: none;
	}
	.rss:hover {
		color: var(--ink);
	}
	.rss :global(svg) {
		width: 13px;
		height: 13px;
	}
	h1 {
		margin: 18px 0 0;
		font-size: clamp(2.6rem, 5.4vw, 4.4rem);
		font-weight: 740;
		letter-spacing: -0.045em;
		line-height: 1;
	}
	h1 a {
		color: inherit;
		text-decoration: none;
	}
	.tag {
		max-width: 64ch;
		margin: 16px 0 30px;
		font-size: 1.05rem;
		color: var(--ink-2);
		text-wrap: pretty;
	}
	.sections {
		display: flex;
		gap: 2px 22px;
		flex-wrap: wrap;
		border-bottom: 1px solid var(--line);
		overflow-x: auto;
		overflow-y: hidden;
		scrollbar-width: none;
	}
	.sections a {
		position: relative;
		padding: 0 0 13px;
		font-size: 0.9rem;
		font-weight: 520;
		color: var(--muted);
		text-decoration: none;
		white-space: nowrap;
	}
	.sections a:hover {
		color: var(--ink);
	}
	.sections a.on {
		color: var(--ink);
	}
	.sections a.on::after {
		content: '';
		position: absolute;
		left: 0;
		right: 0;
		bottom: 0;
		height: 2px;
		background: var(--tone, var(--signal));
	}
	/* ── The paper: the feed and the rail ──────────────────── */
	.paper {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 300px;
		gap: 0 48px;
		align-items: start;
	}
	.rail {
		position: sticky;
		top: 84px;
		display: flex;
		flex-direction: column;
		gap: 36px;
	}
	.rule-h {
		margin: 0;
		padding: 24px 0 4px;
		border-top: 1px solid var(--line);
		font: 500 0.66rem/1 var(--font-mono);
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.rail section:first-child .rule-h {
		padding-top: 0;
		border-top: 0;
	}
	.kick {
		display: flex;
		gap: 10px;
		margin: 0;
		font: 500 0.64rem/1 var(--font-mono);
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.kick > * + *::before {
		content: '·';
		margin-right: 10px;
	}
	.sec {
		color: color-mix(in srgb, var(--tone) 85%, var(--ink));
	}
	.reads {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.reads li {
		padding: 14px 0;
		border-bottom: 1px solid color-mix(in srgb, var(--line) 60%, transparent);
	}
	.reads h3 {
		margin: 8px 0 0;
		font-size: 1.04rem;
		font-weight: 660;
		line-height: 1.25;
		letter-spacing: -0.012em;
		text-wrap: balance;
	}
	.reads h3 a {
		color: var(--ink);
		text-decoration: none;
	}
	.reads h3 a:hover {
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	.mins {
		margin: 8px 0 0;
		font-size: 0.66rem;
		color: var(--muted);
	}
	.follow a {
		display: grid;
		grid-template-columns: 18px minmax(0, 1fr) 14px;
		align-items: center;
		gap: 12px;
		margin: 0 -12px;
		padding: 12px;
		border-radius: 10px;
		color: var(--ink-2);
		transition: background 0.15s;
		text-decoration: none;
		font-size: 0.84rem;
	}
	.follow a span {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.follow b {
		font-weight: 600;
		color: var(--ink);
	}
	.follow a > :global(svg) {
		width: 17px;
		height: 17px;
		color: var(--muted);
	}
	.follow a :global(.go) {
		width: 14px;
		height: 14px;
		opacity: 0;
		transform: translateX(-4px);
		transition:
			opacity 0.15s,
			transform 0.15s;
	}
	.follow a:hover :global(.go) {
		opacity: 1;
		transform: none;
	}
	.follow a:hover {
		background: var(--surface-2);
	}
	.follow a:hover b {
		color: var(--signal-ink);
	}
	.older {
		display: block;
		width: calc(100% - 160px);
		margin: 18px 0 0 160px;
		padding: 10px;
		border: 1px solid var(--line);
		border-radius: 8px;
		background: none;
		color: var(--ink-2);
		font: inherit;
		font-size: 0.88rem;
		cursor: pointer;
	}
	.older:hover:not(:disabled) {
		border-color: var(--line-strong);
		color: var(--ink);
	}
	.quiet {
		color: var(--muted);
	}
	/* Empty */
	.empty {
		max-width: 720px;
	}
	.e-h {
		margin: 24px 0 0;
		font-size: 1.6rem;
		font-weight: 700;
		letter-spacing: -0.02em;
	}
	.e-s {
		margin: 8px 0 0;
		color: var(--ink-2);
	}
	/* Below ~1020px of page width the side column would squeeze the stories to a narrow strip,
	   so it moves under the feed. */
	@container news (max-width: 1100px) {
		.paper {
			grid-template-columns: minmax(0, 1fr) 250px;
			gap: 0 32px;
		}
	}
	@container news (max-width: 1020px) {
		.paper {
			grid-template-columns: 1fr;
		}
		.rail {
			position: static;
			margin-top: 48px;
		}
	}
	@media (max-width: 720px) {
		.older {
			width: 100%;
			margin-left: 0;
		}
	}
	@media (max-width: 560px) {
		.sections {
			flex-wrap: nowrap;
		}
	}
</style>
