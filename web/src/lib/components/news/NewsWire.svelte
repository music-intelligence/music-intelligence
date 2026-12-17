<script lang="ts">
	// The wire: short news, newest first, under a heading for each day.
	import { NEWS_SECTIONS, NEWS_TONE, type NewsItem } from '#lib/api.ts';
	import { plain } from '#lib/markdown.ts';
	import ArrowIcon from '~icons/iconoir/arrow-up-right';

	let { items, seen = null, compact = false }: { items: NewsItem[]; seen?: number | null; compact?: boolean } = $props();

	const dayKey = (iso: string) => new Date(iso).toLocaleDateString('en-CA');
	function dayLabel(iso: string) {
		const d = new Date(iso);
		const today = new Date();
		const y = new Date(today);
		y.setDate(today.getDate() - 1);
		if (dayKey(iso) === dayKey(today.toISOString())) return 'Today';
		if (dayKey(iso) === dayKey(y.toISOString())) return 'Yesterday';
		return d.toLocaleDateString('en-GB', { weekday: 'short', day: 'numeric', month: 'short', ...(d.getFullYear() !== today.getFullYear() ? { year: 'numeric' } : {}) });
	}
	const time = (iso: string) => new Date(iso).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' });
	const days = $derived.by(() => {
		const out: { key: string; label: string; items: NewsItem[] }[] = [];
		for (const n of items) {
			if (!n.publishedAt) continue;
			const k = dayKey(n.publishedAt);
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
</script>

<div class="wire" class:compact>
	{#each days as d (d.key)}
		<h3 class="day">{d.label}</h3>
		<ol>
			{#each d.items as n (n.id)}
				{@const fresh = seen != null && n.publishedAt && +new Date(n.publishedAt) > seen}
				<li id="n-{n.slug}" style:--tone={NEWS_TONE[n.section]}>
					<div class="meta">
						<time datetime={n.publishedAt}>{time(n.publishedAt!)}</time>
						<span class="sec">{NEWS_SECTIONS[n.section]}</span>
						{#if fresh}<span class="new">New</span>{/if}
					</div>
					<a class="hl" href="/news/{n.slug}">{n.title}</a>
					{#if !compact && n.dek}<p class="dek">{plain(n.dek)}</p>{/if}
					{#if n.sourceUrl}
						<a class="src" href={n.sourceUrl} target="_blank" rel="noopener noreferrer">{n.sourceName || host(n.sourceUrl)}<ArrowIcon /></a>
					{/if}
				</li>
			{/each}
		</ol>
	{/each}
</div>

<style>
	.day {
		position: sticky;
		top: 60px;
		z-index: 1;
		margin: 0;
		padding: 14px 0 8px;
		background: var(--bg);
		border-bottom: 1px solid var(--line);
		font: 600 0.7rem/1 var(--font-mono);
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.day:not(:first-child) {
		margin-top: 22px;
	}
	ol {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	li {
		padding: 11px 0;
		scroll-margin-top: 80px;
	}
	li + li {
		border-top: 1px solid color-mix(in srgb, var(--line) 60%, transparent);
	}
	li:target {
		background: linear-gradient(90deg, var(--signal-soft), transparent);
	}
	.meta {
		display: flex;
		align-items: center;
		gap: 10px;
		font: 500 0.66rem/1 var(--font-mono);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.sec {
		color: color-mix(in srgb, var(--tone) 85%, var(--ink));
	}
	.new {
		padding: 2px 5px;
		border-radius: 3px;
		background: var(--signal);
		color: #fff;
		letter-spacing: 0.06em;
	}
	.hl {
		display: block;
		margin-top: 8px;
		font-size: 1.02rem;
		font-weight: 620;
		line-height: 1.28;
		letter-spacing: -0.01em;
		color: var(--ink);
		text-decoration: none;
		text-wrap: pretty;
	}
	.hl:hover {
		text-decoration: underline;
		text-decoration-thickness: 1px;
		text-underline-offset: 3px;
	}
	.dek {
		margin: 6px 0 0;
		font-size: 0.9rem;
		line-height: 1.5;
		color: var(--ink-2);
		text-wrap: pretty;
	}
	.src {
		display: inline-flex;
		align-items: center;
		gap: 3px;
		margin-top: 8px;
		font-size: 0.78rem;
		color: var(--muted);
		text-decoration: none;
	}
	.src:hover {
		color: var(--signal-ink);
	}
	.src :global(svg) {
		width: 12px;
		height: 12px;
	}
	.compact li {
		padding: 8px 0;
	}
	.compact .hl {
		font-size: 0.94rem;
	}
</style>
