<script lang="ts">
	// Every maker in the catalog: a directory page like Models, Providers and Apps.
	import Seo from '#lib/components/Seo.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import DirectoryHead from '#lib/components/DirectoryHead.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import SearchIcon from '~icons/iconoir/search';
	import { GITHUB_URL } from '#lib/components/Seo.svelte';
	import type { CatalogEntry, Vendor } from '#lib/api.ts';
	let { data } = $props();

	const best = (e: CatalogEntry) => Math.max(-Infinity, ...Object.values(e.ratings).map((r) => r.rating));
	const order = (e: CatalogEntry) => ({ available: 0, preview: 1, research: 2, announced: 3, discontinued: 4 })[e.status] ?? 5;
	// Each maker's models: rated ones first (best rating first), then by status and newest release.
	const byVendor = $derived.by(() => {
		const m = new Map<string, CatalogEntry[]>();
		for (const e of data.entries) m.set(e.vendor, [...(m.get(e.vendor) ?? []), e]);
		for (const list of m.values())
			list.sort((a, b) => best(b) - best(a) || order(a) - order(b) || (b.meta.released ?? '').localeCompare(a.meta.released ?? '') || a.name.localeCompare(b.name));
		return m;
	});
	const models = (v: Vendor) => byVendor.get(v.id) ?? [];
	const openCount = (v: Vendor) => models(v).filter((e) => e.weights === 'open').length;
	const top = (v: Vendor) => {
		const r = models(v).map(best).filter((x) => x > -Infinity);
		return r.length ? Math.round(Math.max(...r)) : null;
	};
	const latest = (v: Vendor) => models(v).map((e) => e.meta.released ?? '').filter(Boolean).sort().at(-1) ?? '';
	const host = (url?: string) => {
		try {
			return url ? new URL(url).hostname.replace(/^www\./, '') : '';
		} catch {
			return '';
		}
	};
	const year = (d: string) => (d ? d.slice(0, 4) : '–');

	// The side column: the makers with the most models.
	const most = $derived([...data.vendors].sort((a, b) => models(b).length - models(a).length).slice(0, 5));
	const mostMax = $derived(Math.max(1, ...most.map((v) => models(v).length)));

	// Filters and order.
	type Show = 'all' | 'rated' | 'open';
	const SHOWS: { id: Show; label: string; test: (v: Vendor) => boolean }[] = [
		{ id: 'all', label: 'All', test: () => true },
		{ id: 'rated', label: 'Rated by Music Intelligence', test: (v) => top(v) !== null },
		{ id: 'open', label: 'With open weights', test: (v) => openCount(v) > 0 }
	];
	let show = $state<Show>('all');
	let q = $state('');
	type Order = 'models' | 'rating' | 'latest' | 'name';
	const ORDERS: { value: Order; label: string }[] = [
		{ value: 'models', label: 'Most models' },
		{ value: 'rating', label: 'Best rating' },
		{ value: 'latest', label: 'Latest release' },
		{ value: 'name', label: 'Name' }
	];
	let sort = $state<Order>('models');
	const shown = $derived.by(() => {
		const t = q.trim().toLowerCase();
		const test = SHOWS.find((s) => s.id === show)!.test;
		const list = data.vendors.filter(
			(v) => test(v) && (!t || v.name.toLowerCase().includes(t) || models(v).some((e) => e.name.toLowerCase().includes(t)))
		);
		return list.sort(
			(a, b) =>
				(sort === 'models'
					? models(b).length - models(a).length
					: sort === 'rating'
						? (top(b) ?? -1) - (top(a) ?? -1)
						: sort === 'latest'
							? latest(b).localeCompare(latest(a))
							: 0) || a.name.localeCompare(b.name)
		);
	});
	const SHOWN = 3;
</script>

<Seo title="Music AI makers" description="The companies, labs and research groups behind music AI models, apps and tools, with their models and benchmark results." />

<div class="wrap d-page">
	<DirectoryHead
		on="makers"
		title="Makers"
		stats={[
			{ value: data.vendors.length, label: 'makers' },
			{ value: data.entries.length, label: 'models and tools' },
			{ value: data.vendors.filter((v) => openCount(v) > 0).length, label: 'with open weights' },
			{ value: data.vendors.filter((v) => top(v) !== null).length, label: 'rated by ear' }
		]}
	>
		{#snippet lede()}The companies, labs and communities behind the <a href="/models">models</a>. Each has a page with what it makes and how it does in the benchmarks.{/snippet}
		{#snippet aside()}
			<p class="tag">Most models</p>
			<ul class="d-bars">
				{#each most as v (v.id)}
					<li>
						<a href="/vendors/{v.id}"><MakerLogo logo={v.meta.logo} name={v.name} size={22} /><span>{v.name}</span></a>
						<span class="v">{models(v).length} models</span>
						<span class="b" aria-hidden="true"><i style:width="{(models(v).length / mostMax) * 100}%"></i></span>
					</li>
				{/each}
			</ul>
		{/snippet}
	</DirectoryHead>

	<section class="d-sec" id="all">
		<header class="d-head">
			<p class="n">01</p>
			<h2>All makers</h2>
			<p class="aside"><b>{shown.length}</b> of {data.vendors.length}</p>
		</header>
		<div class="d-filter" role="group" aria-label="Show">
			{#each SHOWS as s (s.id)}
				<button type="button" aria-pressed={show === s.id} onclick={() => (show = s.id)}>{s.label}<span class="n">{data.vendors.filter(s.test).length}</span></button>
			{/each}
		</div>
		<div class="narrow">
			<label class="search">
				<SearchIcon aria-hidden="true" />
				<input type="text" role="searchbox" placeholder="Search makers or their models" bind:value={q} aria-label="Search makers and models" />
			</label>
			<div class="d-quiet"><Select label="Order" value={sort} options={ORDERS} onchange={(v) => (sort = v as Order)} /></div>
		</div>

		{#if shown.length}
			<div class="cols" aria-hidden="true"><span>Maker</span><span>Models</span><span class="r">Open</span><span class="r">Latest</span><span class="r">Best rating</span></div>
			<ul class="d-rows mk">
				{#each shown as v (v.id)}
					{@const ms = models(v)}
					<li>
						<span class="who">
							<MakerLogo logo={v.meta.logo} name={v.name} size={32} />
							<span class="wt">
								<a class="d-row-link nm" href="/vendors/{v.id}">{v.name}</a>
								<span class="sub">{v.meta.description ?? host(v.meta.url)}</span>
							</span>
						</span>
						<span class="ms">
							<b>{ms.length}</b>
							<span class="names">{#each ms.slice(0, SHOWN) as e, i (e.id)}{#if i}{', '}{/if}<a href="/models/{e.id}">{e.name}</a>{/each}{ms.length > SHOWN ? ` +${ms.length - SHOWN}` : ''}</span>
						</span>
						<span class="r num">{openCount(v) || '–'}</span>
						<span class="r yr">{year(latest(v))}</span>
						<span class="r rt">{top(v) ?? '–'}</span>
					</li>
				{/each}
			</ul>
		{:else}
			<p class="nothing">No maker matches. <button class="clear" onclick={() => ((show = 'all'), (q = ''))}>Clear filters</button></p>
		{/if}
	</section>

	<p class="d-correct">
		Every maker is checked against its sources, and each page keeps the history of its changes. Know one that is missing? <a href="{GITHUB_URL}/issues/new" rel="external noopener">Tell us on GitHub</a>, or take <a href="/api/data/catalog.json">the whole catalog as JSON</a>.
	</p>
</div>

<style>
	.narrow {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 12px 20px;
		margin-top: 22px;
		padding-top: 18px;
		border-top: 1px solid var(--line);
	}
	.search {
		display: flex;
		align-items: center;
		gap: 8px;
		flex: 1 1 260px;
		min-width: 220px;
		margin: 0;
		padding-bottom: 6px;
		border-bottom: 1px solid var(--line-strong);
		color: var(--muted);
	}
	.search:focus-within {
		border-bottom-color: var(--signal);
	}
	.search :global(svg) {
		width: 18px;
		height: 18px;
		flex: none;
	}
	.search input {
		flex: 1;
		min-width: 0;
		height: auto;
		margin: 0;
		padding: 4px 0;
		border: 0;
		border-radius: 0;
		background: none;
		box-shadow: none;
		font-size: 0.95rem;
		outline: none;
	}
	.cols,
	.mk > li {
		display: grid;
		grid-template-columns: minmax(0, 1.3fr) minmax(0, 1.2fr) 60px 70px 100px;
		align-items: center;
		gap: 16px;
	}
	.cols {
		margin-top: 32px;
		padding-bottom: 8px;
		border-bottom: 1px solid var(--rule);
		font-family: var(--font-mono);
		font-size: 0.64rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.r {
		text-align: right;
	}
	.mk > li {
		padding: 11px 0;
	}
	.mk > li:first-child {
		border-top: 0;
	}
	.who {
		display: flex;
		align-items: center;
		gap: 12px;
		min-width: 0;
	}
	.wt {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.nm {
		color: var(--ink);
		font-weight: 600;
		text-decoration: none;
	}
	.mk > li:hover .nm {
		color: var(--signal-ink);
	}
	.sub,
	.names {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 0.8rem;
		color: var(--muted);
	}
	.ms {
		display: flex;
		align-items: baseline;
		gap: 10px;
		min-width: 0;
		font-size: 0.86rem;
	}
	.ms b {
		font-variant-numeric: tabular-nums;
	}
	.names {
		font-size: 0.84rem;
	}
	.names a {
		position: relative;
		z-index: 2;
		color: var(--ink-2);
		text-decoration: none;
	}
	.names a:hover {
		color: var(--signal-ink);
	}
	.num,
	.yr,
	.rt {
		font-family: var(--font-mono);
		font-size: 0.84rem;
		color: var(--muted);
	}
	.rt {
		font-weight: 650;
		color: var(--ink);
	}
	.nothing {
		margin-top: 24px;
		padding: 32px 0;
		border-top: 1px solid var(--line);
		color: var(--muted);
	}
	.clear {
		padding: 0;
		border: 0;
		background: none;
		color: var(--signal-ink);
		font: inherit;
		cursor: pointer;
	}
	@media (max-width: 900px) {
		.cols,
		.mk > li {
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) 70px;
		}
		.cols > :nth-child(3),
		.cols > :nth-child(4),
		.num,
		.yr {
			display: none;
		}
	}
	@media (max-width: 640px) {
		.cols {
			display: none;
		}
		.mk > li {
			grid-template-columns: minmax(0, 1fr) auto;
			gap: 4px 12px;
		}
		.ms {
			grid-column: 1;
			grid-row: 2;
			padding-left: 44px;
		}
	}
</style>
