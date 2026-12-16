<script lang="ts">
	import Seo from '#lib/components/Seo.svelte';
	import { PUBLIC_SPEC_URL } from '$app/env/public';
	import { onMount } from 'svelte';

	let { data } = $props();
	const latest = $derived(data.versions[0]);
	const totalChanges = $derived(data.versions.reduce((n, v) => n + v.count, 0));
	const num = (v: string) => Number(v.replace(/^v0\./, ''));

	/** The newest version you had seen here before this visit: later ones are marked new. */
	let seen = $state<number | null>(null);
	onMount(() => {
		const before = localStorage.getItem('mib-changelog-seen');
		seen = before ? num(before) : null;
		localStorage.setItem('mib-changelog-seen', __MIB_VERSION__);
		// A link to one version (#v0.120) opens it, however far down it sits.
		const target = document.getElementById(location.hash.slice(1));
		if (target instanceof HTMLDetailsElement) {
			target.open = true;
			target.scrollIntoView();
		}
	});
	const fresh = (v: string) => seen != null && num(v) > seen;
	const newCount = $derived(seen == null ? 0 : data.versions.filter((v) => num(v.version) > seen!).length);

	function setAll(open: boolean) {
		document.querySelectorAll<HTMLDetailsElement>('details.release, details.more').forEach((d) => (d.open = open));
	}
</script>

<Seo title="Changelog" description="What changed on Music Intelligence Benchmark, version by version: the site, the benchmarks, the catalog and the data." />

<div class="wrap d-page">
	<header class="d-hero">
		<div>
			<p class="d-kicker"><span>Changelog</span></p>
			<h1 class="ch1">What's new</h1>
			<p class="d-desc">Every change to the site, its benchmarks, catalog and data, grouped by day, newest first. Open a version to read it; long entries fold the rest under View more.</p>
			<div class="d-actions">
				<a class="d-link" href="{PUBLIC_SPEC_URL}/changelog" rel="external">Specification changelog ↗</a>
				<a class="d-link" href="https://github.com/music-intelligence/music-intelligence-benchmark/commits/main" rel="external noopener">Every commit on GitHub ↗</a>
			</div>
		</div>
		{#if latest}
			<div class="d-verdict">
				<span class="d-v-k">You're on</span>
				<span class="d-v-place"><b class="mono">{__MIB_VERSION__}</b></span>
				<span class="d-v-sub">{#if newCount}{newCount} {newCount === 1 ? 'change' : 'changes'} since your last visit{:else}released {__MIB_VERSION_DATE__ || latest.date}{/if}</span>
			</div>
		{/if}
	</header>

	<div class="toolbar">
		<p class="totals mono">{data.versions.length} releases · {data.days.length} days · {totalChanges} changes</p>
		<div class="switches">
			<button type="button" onclick={() => setAll(true)}>Expand all</button>
			<button type="button" onclick={() => setAll(false)}>Collapse all</button>
		</div>
	</div>

	{#each data.days as day (day.date)}
		<section class="day">
			<header class="day-head">
				<h2>{day.date}</h2>
				<span class="mono day-count">{day.versions.length} {day.versions.length === 1 ? 'release' : 'releases'} · {day.versions.reduce((n, v) => n + v.count, 0)} changes</span>
			</header>

			{#each day.versions as v (v.version)}
				<details class="release" class:fresh={fresh(v.version)} id={v.version} open={v.version === latest?.version}>
					<summary>
						<span class="vn mono">{v.version}</span>
						<span class="title">{v.title}</span>
						{#each v.groups.filter((g) => g.toLowerCase() !== v.title.toLowerCase()).slice(0, 3) as g (g)}<span class="chip">{g}</span>{/each}
						<span class="count mono">{v.count} {v.count === 1 ? 'change' : 'changes'}</span>
						{#if v.version === latest?.version}<span class="tag mono">Latest</span>{:else if fresh(v.version)}<span class="tag mono">New</span>{/if}
						<span class="toggle"><span class="more-label">View more</span><span class="less-label">Show less</span></span>
					</summary>
					<div class="what">
						<!-- Our own changelog file, escaped and parsed on the server (lib/server/changelog.ts). -->
						<!-- eslint-disable-next-line svelte/no-at-html-tags -->
						{@html v.previewHtml}
						{#if v.restHtml}
							<details class="more">
								<summary><span class="more-label">View more — {v.restCount} more {v.restCount === 1 ? 'change' : 'changes'}</span><span class="less-label">Show less</span></summary>
								<!-- eslint-disable-next-line svelte/no-at-html-tags -->
								{@html v.restHtml}
							</details>
						{/if}
					</div>
				</details>
			{/each}
		</section>
	{/each}
</div>

<style>
	.ch1 {
		margin: 0;
		font-size: clamp(2.6rem, 5.4vw, 4.2rem);
	}
	.toolbar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 10px 20px;
		padding: 14px 0 4px;
	}
	.totals {
		margin: 0;
		font-size: 0.78rem;
		color: var(--muted);
	}
	.switches {
		display: flex;
		gap: 8px;
	}
	.switches button {
		font: inherit;
		font-size: 0.82rem;
		padding: 5px 12px;
		border: 1px solid var(--line);
		border-radius: 999px;
		background: none;
		color: var(--ink-2);
		cursor: pointer;
	}
	.switches button:hover {
		color: var(--signal-ink);
		border-color: var(--signal-ink);
	}
	.day {
		margin-top: 10px;
	}
	.day-head {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 6px 14px;
		padding: 22px 0 6px;
	}
	.day-head h2 {
		margin: 0;
		font-size: 1.05rem;
		font-weight: 650;
		letter-spacing: -0.01em;
	}
	.day-count {
		font-size: 0.72rem;
		color: var(--muted);
	}
	.release {
		border-top: 1px solid var(--line);
		scroll-margin-top: 80px;
	}
	.release > summary {
		display: flex;
		align-items: baseline;
		gap: 10px;
		padding: 11px 2px;
		cursor: pointer;
		list-style: none;
	}
	.release > summary::-webkit-details-marker {
		display: none;
	}
	.release > summary::before {
		content: '›';
		flex: none;
		color: var(--muted);
		transition: transform 0.15s ease;
	}
	.release[open] > summary::before {
		transform: rotate(90deg);
	}
	.vn {
		flex: none;
		font-size: 0.92rem;
		font-weight: 600;
		color: var(--ink);
		letter-spacing: -0.01em;
	}
	.fresh .vn {
		color: var(--signal-ink);
	}
	.title {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 0.95rem;
		color: var(--ink-2);
	}
	.release[open] .title {
		color: var(--ink);
		font-weight: 600;
	}
	.chip {
		flex: none;
		font-size: 0.68rem;
		padding: 2px 8px;
		border: 1px solid var(--line);
		border-radius: 999px;
		color: var(--muted);
		white-space: nowrap;
	}
	.count {
		flex: none;
		margin-left: auto;
		font-size: 0.72rem;
		color: var(--muted);
		white-space: nowrap;
	}
	.tag {
		flex: none;
		font-size: 0.66rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--signal-ink);
	}
	.toggle {
		flex: none;
		font-size: 0.82rem;
		color: var(--signal-ink);
		white-space: nowrap;
	}
	.less-label {
		display: none;
	}
	details[open] > summary .more-label {
		display: none;
	}
	details[open] > summary .less-label {
		display: inline;
	}
	.what {
		max-width: 78ch;
		padding: 2px 0 18px 26px;
		font-size: 0.95rem;
		line-height: 1.6;
		color: var(--ink-2);
	}
	.what :global(h3) {
		margin: 16px 0 6px;
		font-family: var(--font-mono);
		font-size: 0.7rem;
		font-weight: 500;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.what :global(h3:first-child) {
		margin-top: 2px;
	}
	.what :global(ul) {
		margin: 0;
		padding-left: 18px;
	}
	.what :global(li) {
		margin: 5px 0;
	}
	.what :global(li::marker) {
		color: var(--muted);
	}
	.what :global(ul ul li) {
		margin: 3px 0;
	}
	.what :global(p) {
		margin: 8px 0;
	}
	.what :global(strong) {
		color: var(--ink);
		font-weight: 600;
	}
	.what :global(code) {
		font-family: var(--font-mono);
		font-size: 0.85em;
		padding: 1px 5px;
		border-radius: 5px;
		background: var(--surface-2);
	}
	.what :global(a) {
		color: var(--signal-ink);
	}
	.more {
		margin-top: 4px;
	}
	.more > summary {
		display: inline-flex;
		padding: 6px 0;
		cursor: pointer;
		list-style: none;
		font-size: 0.85rem;
		color: var(--signal-ink);
	}
	.more > summary::-webkit-details-marker {
		display: none;
	}
	@media (max-width: 800px) {
		.chip {
			display: none;
		}
		.title {
			white-space: normal;
		}
		.count {
			margin-left: 0;
		}
		.what {
			padding-left: 18px;
		}
	}
</style>
