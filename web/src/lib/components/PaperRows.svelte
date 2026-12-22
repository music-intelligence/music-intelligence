<script lang="ts">
	// Papers, one light row each: the topic as an icon, the title, who wrote it, the maker's logo
	// and the day. Detailed, a row adds the labs, our summary, what the authors report and the links.
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import IconTile from '#lib/components/IconTile.svelte';
	import { TOPIC_ICON } from '#lib/kindIcons.ts';
	import { TOPIC, byline, type Paper } from '#lib/papers.ts';

	let { papers, detailed = false }: { papers: Paper[]; detailed?: boolean } = $props();
	const host = (url: string) => new URL(url).hostname.replace(/^www\./, '');
	const year = new Date().getUTCFullYear();
	/** "21 Dec", with the year when it is not this one. */
	const day = (d: string) =>
		new Date(d).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: +d.slice(0, 4) === year ? undefined : 'numeric', timeZone: 'UTC' });
</script>

<ul class="d-rows rows" class:detailed>
	{#each papers as p (p.id)}
		<li id={p.id}>
			<IconTile of={TOPIC_ICON[p.meta.topics[0]]} />
			<span class="wt">
				<a class="d-row-link nm" href="/papers/{p.id}">{p.name}</a>
				<span class="sub">{byline(p)}{#if detailed && p.meta.labs?.length}{' '}· {p.meta.labs.join(', ')}{/if}<span class="visually-hidden">, {TOPIC[p.meta.topics[0]].label}</span></span>
				{#if detailed}
					<span class="text">{p.meta.summary}</span>
					{#if p.meta.finding}<span class="text"><b>The authors report:</b> {p.meta.finding}</span>{/if}
					<span class="more">
						<span>{p.meta.topics.map((t) => TOPIC[t].label).join(', ')}</span>
						{#if p.meta.venue}<span>{p.meta.venue}</span>{/if}
						<a href={p.meta.url} rel="external noopener">{host(p.meta.url)} ↗</a>
						{#each p.meta.links ?? [] as l (l.url)}<a href={l.url} rel="external noopener nofollow">{l.label} ↗</a>{/each}
					</span>
				{/if}
			</span>
			{#if p.logo}<MakerLogo logo={p.logo} name={p.meta.labs?.[0] ?? p.meta.short} size={22} />{:else}<span class="none"></span>{/if}
			<time datetime={p.meta.published}>{day(p.meta.published)}</time>
		</li>
	{/each}
</ul>

<style>
	.rows > li {
		display: grid;
		grid-template-columns: 36px minmax(0, 1fr) 22px minmax(52px, auto);
		align-items: center;
		gap: 4px 16px;
		padding: 10px 0;
		line-height: 1.35;
	}
	.wt {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.nm {
		font-size: 1.04rem;
		font-weight: 600;
		color: var(--ink);
		text-decoration: none;
		text-wrap: pretty;
	}
	.rows > li:hover .nm {
		color: var(--signal-ink);
	}
	.sub,
	time {
		font-size: 0.82rem;
		color: var(--muted);
	}
	time {
		text-align: right;
		white-space: nowrap;
		font-variant-numeric: tabular-nums;
	}
	.detailed > li {
		align-items: start;
		padding: 20px 0;
	}
	.detailed .sub {
		white-space: normal;
	}
	.text {
		max-width: 76ch;
		margin-top: 8px;
		font-size: 0.94rem;
		line-height: 1.55;
		color: var(--ink-2);
	}
	.text b {
		font-weight: 600;
		color: var(--ink);
	}
	.more {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 18px;
		margin-top: 10px;
		font-size: 0.82rem;
		color: var(--muted);
	}
	@media (max-width: 640px) {
		.rows > li {
			display: flex;
			gap: 12px;
		}
		.wt {
			flex: 1;
		}
		.sub {
			white-space: normal;
		}
		.none {
			display: none;
		}
	}
</style>
