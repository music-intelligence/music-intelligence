<script lang="ts">
	// Papers, one light line each: the topic as an icon, what it is about in plain words, who
	// wrote it, the maker's logo and the day. Its title, every author and the labs are on its page.
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import TopicIcon from '#lib/components/TopicIcon.svelte';
	import { TOPIC, byline, type Paper } from '#lib/papers.ts';

	let { papers }: { papers: Paper[] } = $props();
	const year = new Date().getUTCFullYear();
	/** "21 Dec", with the year when it is not this one. */
	const day = (d: string) =>
		new Date(d).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: +d.slice(0, 4) === year ? undefined : 'numeric', timeZone: 'UTC' });
</script>

<ul class="d-rows rows">
	{#each papers as p (p.id)}
		<li id={p.id}>
			<TopicIcon topic={p.meta.topics[0]} />
			<span class="wt">
				<a class="d-row-link nm" href="/papers/{p.id}">{p.meta.headline}</a>
				<span class="sub">{byline(p)}<span class="visually-hidden">, {TOPIC[p.meta.topics[0]].label}</span></span>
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
