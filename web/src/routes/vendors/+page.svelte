<script lang="ts">
	// Every maker in the catalog: a directory page like Models, Services and Apps.
	import Seo from '#lib/components/Seo.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import DirectoryHead from '#lib/components/DirectoryHead.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import FilterBar from '#lib/components/FilterBar.svelte';
	import KindRow from '#lib/components/KindRow.svelte';
	import { ask, asked, finds, pick } from '#lib/listFilters.ts';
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


	// Filters and order.
	type Show = 'rated' | 'open';
	const SHOWS: { id: Show; label: string; title: string; test: (v: Vendor) => boolean }[] = [
		{ id: 'rated', label: 'Rated by ear', title: 'Makers rated by ear', test: (v) => top(v) !== null },
		{ id: 'open', label: 'With open weights', title: 'Makers with open weights', test: (v) => openCount(v) > 0 }
	];
	const show = $derived(SHOWS.find((s) => s.id === asked('show')) ?? null);
	let query = $state(asked('q') ?? '');
	const clear = () => {
		query = '';
		ask({ q: null });
	};
	type Order = 'models' | 'rating' | 'latest' | 'name';
	const ORDERS: { value: Order; label: string }[] = [
		{ value: 'models', label: 'Most models' },
		{ value: 'rating', label: 'Best rating' },
		{ value: 'latest', label: 'Latest release' },
		{ value: 'name', label: 'Name' }
	];
	const sort = $derived(ORDERS.find((o) => o.value === asked('sort'))?.value ?? 'models');
	const shown = $derived.by(() => {
		const list = data.vendors.filter(
			(v) => (!show || show.test(v)) && finds(query, [v.name, ...models(v).map((e) => e.name)])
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

<Seo title={show ? `${show.title} · Music AI makers` : 'Music AI makers'} description="The companies, labs and research groups behind music AI models, apps and tools, with their models and benchmark results." />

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
	</DirectoryHead>

	<section class="d-sec" id="all">
		<header class="d-head">
			<p class="n">01</p>
			<h2>{show?.title ?? 'All makers'}</h2>
			<p class="aside"><b>{shown.length}</b> of {data.vendors.length}</p>
		</header>
		<KindRow
			label="Show"
			all={{ title: 'All makers', count: data.vendors.length }}
			kinds={SHOWS.map((s) => ({ id: s.id, title: s.label, count: data.vendors.filter(s.test).length }))}
			value={show?.id ?? null}
			onchange={(v) => pick({ show: v })}
		/>
		<FilterBar bind:query placeholder="Search makers and their models" filtered={false} onclear={clear}>
			{#snippet selects()}<Select label="Order" value={sort} options={ORDERS} onchange={(v) => ask({ sort: v === 'models' ? null : v })} />{/snippet}
		</FilterBar>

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
			<p class="d-nothing">No maker matches. <button type="button" class="d-clear" onclick={clear}>Clear filters</button></p>
		{/if}
	</section>

	<p class="d-correct">
		Every maker is checked against its sources, and each page keeps the history of its changes. Know one that is missing? <a href="{GITHUB_URL}/issues/new" rel="external noopener">Tell us on GitHub</a>, or take <a href="/api/data/catalog.json">the whole catalog as JSON</a>.
	</p>
</div>

<style>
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
