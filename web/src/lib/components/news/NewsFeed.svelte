<script lang="ts">
	// The feed: short stories, newest first, each one whole (its text and the line under it), with
	// the day in a gutter on the left. The newest story is set a size larger.
	import { NEWS_SECTIONS, NEWS_TONE, type NewsItem } from '#lib/api.ts';
	import { inline, markdown } from '#lib/markdown.ts';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import type { NewsPics } from '#lib/news.ts';
	import ArrowIcon from '~icons/iconoir/arrow-up-right';
	import LinkIcon from '~icons/iconoir/link';
	import CheckIcon from '~icons/iconoir/check';
	import ChatIcon from '~icons/iconoir/chat-bubble';

	let { items, seen = null, pics = {} }: { items: NewsItem[]; seen?: number | null; pics?: NewsPics } = $props();
	/** The logos of what a story covers in the catalogue, the first one large. */
	const picsOf = (n: NewsItem) =>
		(n.related ?? [])
			.map((h) => pics[h])
			.filter((p, i, all) => p && all.findIndex((q) => q?.logo === p.logo) === i)
			.slice(0, 3);

	const dayKey = (d: Date) => d.toLocaleDateString('en-CA');
	function dayLabel(iso: string) {
		const d = new Date(iso);
		const today = new Date();
		const y = new Date(today);
		y.setDate(today.getDate() - 1);
		if (dayKey(d) === dayKey(today)) return { big: 'Today', small: d.toLocaleDateString('en-GB', { day: 'numeric', month: 'short' }) };
		if (dayKey(d) === dayKey(y)) return { big: 'Yesterday', small: d.toLocaleDateString('en-GB', { day: 'numeric', month: 'short' }) };
		return {
			big: d.toLocaleDateString('en-GB', { day: 'numeric', month: 'short' }),
			small: d.toLocaleDateString('en-GB', { weekday: 'long', ...(d.getFullYear() !== today.getFullYear() ? { year: 'numeric' } : {}) })
		};
	}
	const time = (iso: string) => new Date(iso).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' });
	const days = $derived.by(() => {
		const out: { key: string; label: { big: string; small: string }; items: NewsItem[] }[] = [];
		for (const n of items) {
			if (!n.publishedAt) continue;
			const k = dayKey(new Date(n.publishedAt));
			if (out.at(-1)?.key !== k) out.push({ key: k, label: dayLabel(n.publishedAt), items: [] });
			out.at(-1)!.items.push(n);
		}
		return out;
	});
	const host = (u: string) => {
		try {
			return new URL(u).hostname.replace(/^www\./, '');
		} catch {
			return u;
		}
	};

	let copied = $state<number | null>(null);
	async function copy(n: NewsItem) {
		try {
			await navigator.clipboard.writeText(`${location.origin}/news/${n.slug}`);
			copied = n.id;
			setTimeout(() => copied === n.id && (copied = null), 1600);
		} catch {
			location.href = `/news/${n.slug}`;
		}
	}
</script>

<div class="feed">
	{#each days as d, di (d.key)}
		<section class="day">
			<h3 class="when"><span class="big">{d.label.big}</span><span class="small mono">{d.label.small}</span></h3>
			<ol>
				{#each d.items as n, i (n.id)}
					{@const fresh = seen != null && n.publishedAt && +new Date(n.publishedAt) > seen}
					{@const top = di === 0 && i === 0}
					{@const ps = picsOf(n)}
					<li id="n-{n.slug}" class:top class:pic={ps.length} style:--tone={NEWS_TONE[n.section]}>
						{#if ps.length}
							<a class="pics" href={ps[0].href} title={ps.map((p) => p.title).join(', ')} aria-label={ps[0].title}>
								<span class="pic-main"><MakerLogo logo={ps[0].logo} name={ps[0].title} size={top ? 76 : 60} /></span>
								{#if ps.length > 1}
									<span class="pic-more">
										{#each ps.slice(1) as p (p.href)}<span class="pic-ring"><MakerLogo logo={p.logo} name={p.title} size={24} /></span>{/each}
									</span>
								{/if}
							</a>
						{/if}
						<div class="meta mono">
							<time datetime={n.publishedAt}>{time(n.publishedAt!)}</time>
							<a class="sec" href="/news?section={n.section}" data-sveltekit-noscroll>{NEWS_SECTIONS[n.section]}</a>
							{#if fresh}<span class="new">New</span>{/if}
							<button class="copy" onclick={() => copy(n)} title="Copy a link to this story" aria-label="Copy a link to this story">
								{#if copied === n.id}<CheckIcon /><span>Copied</span>{:else}<LinkIcon />{/if}
							</button>
						</div>
						<h4><a href="/news/{n.slug}">{n.title}</a></h4>
						{#if n.dek}<p class="text">{@html inline(n.dek)}</p>{/if}
						{#if n.body}<div class="more">{@html markdown(n.body).html}</div>{/if}
						<div class="foot">
							{#if n.sourceUrl}
								<a class="src" href={n.sourceUrl} target="_blank" rel="noopener noreferrer"><span class="mono">Source</span>{n.sourceName || host(n.sourceUrl)}<ArrowIcon /></a>
							{/if}
							{#if n.lead}
								<a class="disc lead" href="/news/links/{n.lead.link}" title="This story came from a link they posted">Spotted by {n.lead.name || '@' + n.lead.username}</a>
							{/if}
							<a class="disc" href="/news/{n.slug}#discussion"><ChatIcon />{n.comments ? `${n.comments} comment${n.comments === 1 ? '' : 's'}` : 'Discuss'}</a>
						</div>
					</li>
				{/each}
			</ol>
		</section>
	{/each}
</div>

<style>
	.feed {
		container: feed / inline-size;
	}
	.day {
		display: grid;
		grid-template-columns: 132px minmax(0, 1fr);
		gap: 0 28px;
		padding-top: 22px;
		border-top: 1px solid var(--line);
	}
	.day:first-child {
		padding-top: 0;
		border-top: 0;
	}
	.day + .day {
		margin-top: 30px;
	}
	.when {
		position: sticky;
		top: 76px;
		align-self: start;
		display: flex;
		flex-direction: column;
		gap: 6px;
		margin: 0;
		padding-top: 2px;
	}
	.big {
		font-size: 1.3rem;
		font-weight: 720;
		letter-spacing: -0.025em;
		line-height: 1;
		color: var(--ink);
	}
	.small {
		font-size: 0.66rem;
		font-weight: 500;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	ol {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	li {
		scroll-margin-top: 90px;
	}
	/* A story about something in the catalogue: its logo beside the text. */
	li.pic {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		column-gap: 28px;
	}
	li.pic > :global(*:not(.pics)) {
		grid-column: 1;
	}
	.pics {
		position: relative;
		grid-column: 2;
		grid-row: 1 / span 4;
		align-self: start;
		margin-top: 22px;
		line-height: 0;
		transition: transform 0.2s cubic-bezier(0.2, 0.7, 0.2, 1);
	}
	.pics:hover {
		transform: translateY(-2px);
	}
	.pic-main {
		display: block;
		line-height: 0;
	}
	.pic-main :global(.logo) {
		box-shadow: 0 0 0 1px var(--line);
	}
	.pic-more {
		position: absolute;
		left: -10px;
		bottom: -8px;
		display: flex;
	}
	.pic-ring {
		display: block;
		margin-right: -6px;
		padding: 2px;
		border-radius: 9px;
		background: var(--bg);
		line-height: 0;
	}
	li + li {
		margin-top: 22px;
		padding-top: 22px;
		border-top: 1px solid color-mix(in srgb, var(--line) 60%, transparent);
	}
	li:target {
		margin-inline: -16px;
		padding: 14px 16px;
		border-radius: 12px;
		background: var(--signal-soft);
	}

	.meta {
		display: flex;
		align-items: center;
		gap: 10px;
		font-size: 0.66rem;
		font-weight: 500;
		line-height: 1;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.sec {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		color: color-mix(in srgb, var(--tone) 85%, var(--ink));
		text-decoration: none;
	}
	.sec::before {
		content: '';
		width: 6px;
		height: 6px;
		border-radius: 50%;
		background: var(--tone);
	}
	.sec:hover {
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	.new {
		padding: 2px 5px;
		border-radius: 3px;
		background: var(--signal);
		color: #fff;
		letter-spacing: 0.06em;
	}
	h4 {
		margin: 10px 0 0;
		max-width: 44ch;
		font-size: 1.24rem;
		font-weight: 680;
		line-height: 1.22;
		letter-spacing: -0.018em;
		text-wrap: balance;
	}
	h4 a {
		color: var(--ink);
		text-decoration: none;
	}
	h4 a:hover {
		text-decoration: underline;
		text-decoration-thickness: 2px;
		text-underline-offset: 4px;
	}
	.text {
		margin: 8px 0 0;
		max-width: 66ch;
		font-size: 1rem;
		line-height: 1.55;
		color: var(--ink-2);
		text-wrap: pretty;
	}
	/* Hypertext: the catalogue's pages and the things the story names, linked in its words. */
	.text :global(a),
	.more :global(a) {
		color: var(--ink);
		font-weight: 520;
		text-decoration: underline;
		text-decoration-color: color-mix(in srgb, var(--signal) 70%, transparent);
		text-decoration-thickness: 1px;
		text-underline-offset: 3px;
		transition: color 0.12s, text-decoration-color 0.12s;
	}
	.text :global(a:hover),
	.more :global(a:hover) {
		color: var(--signal-ink);
		text-decoration-color: currentColor;
	}
	.text :global(a[target='_blank'])::after,
	.more :global(a[target='_blank'])::after {
		content: '↗';
		margin-left: 1px;
		font-size: 0.72em;
		vertical-align: 0.25em;
		color: var(--muted);
	}
	.text :global(strong) {
		font-weight: 620;
		color: var(--ink);
	}
	.more {
		max-width: 66ch;
		font-size: 0.94rem;
		line-height: 1.55;
		color: var(--ink-2);
	}
	.more :global(p),
	.more :global(ul),
	.more :global(ol) {
		margin: 8px 0 0;
	}
	.more :global(ul),
	.more :global(ol) {
		padding-left: 1.2em;
	}
	.more :global(code) {
		font-size: 0.88em;
	}
	.foot {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 6px 22px;
		margin-top: 12px;
	}
	.disc {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		font-size: 0.8rem;
		color: var(--muted);
		text-decoration: none;
	}
	.disc:hover {
		color: var(--signal-ink);
	}
	.disc :global(svg) {
		width: 14px;
		height: 14px;
	}
	.src {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		font-size: 0.8rem;
		color: var(--ink-2);
		text-decoration: none;
	}
	.src .mono {
		font-size: 0.62rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.src:hover {
		color: var(--signal-ink);
	}
	.src :global(svg) {
		width: 12px;
		height: 12px;
	}
	.copy {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		margin: -6px 0 -6px auto;
		padding: 4px;
		border: 0;
		border-radius: 6px;
		background: none;
		color: var(--muted);
		font: inherit;
		font-size: 0.62rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		cursor: pointer;
		opacity: 0;
		transition: opacity 0.15s;
	}
	li:hover .copy,
	.copy:focus-visible,
	.copy:has(span) {
		opacity: 1;
	}
	.copy:hover {
		color: var(--ink);
		background: var(--surface-2);
	}
	.copy :global(svg) {
		width: 14px;
		height: 14px;
	}
	/* The newest story, a size up */
	.top h4 {
		font-size: clamp(1.6rem, 2.6vw, 2.1rem);
		font-weight: 730;
		line-height: 1.1;
		letter-spacing: -0.03em;
		max-width: 30ch;
	}
	.top .text {
		font-size: 1.1rem;
	}
	@media (hover: none) {
		.copy {
			opacity: 1;
		}
	}
	/* A narrow feed puts the date above the stories, and one smaller logo. */
	@container feed (max-width: 640px) {
		.pics {
			margin-top: 26px;
		}
		.pics :global(.logo) {
			--s: 40px !important;
		}
		.pic-more {
			display: none;
		}
		li.pic {
			column-gap: 14px;
		}
		.day {
			grid-template-columns: minmax(0, 1fr);
		}
		.day {
			padding-top: 0;
			border-top: 0;
		}
		.day + .day {
			margin-top: 30px;
		}
		.when {
			top: 60px;
			z-index: 1;
			flex-direction: row;
			align-items: baseline;
			gap: 10px;
			margin-bottom: 14px;
			padding: 12px 0 10px;
			background: var(--bg);
			box-shadow: 0 1px 0 var(--line);
		}
		.big {
			font-size: 1.05rem;
		}
	}
</style>
