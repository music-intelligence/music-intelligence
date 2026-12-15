<script lang="ts">
	// Online services that offer music AI models: makers' own apps and APIs,
	// platforms, aggregators and creative apps, each with the catalog models it
	// offers, then a grid of which model is offered where and at what price.
	// Software that runs on your own machine is under /apps. A model a service
	// doesn't list is "not listed", never "unavailable": MIB only records what it
	// has checked.
	import Seo from '#lib/components/Seo.svelte';
	import ViewSwitch, { type ListView } from '#lib/components/ViewSwitch.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import OfferGrid from '#lib/components/OfferGrid.svelte';
	import ServiceTabs from '#lib/components/ServiceTabs.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import { OFFER_LEVEL, SERVICE_ACCESS, SERVICE_KIND, isLocalService, offerLevel, priceShort, priceText, serviceHref, type Service, type ServiceAccess, type ServiceKind, type ServiceOffer } from '#lib/api.ts';
	/** A calendar date (YYYY-MM-DD) as words, without shifting it by time zone. */
	const when = (d: string) => new Date(d + 'T00:00:00Z').toLocaleDateString(undefined, { dateStyle: 'medium', timeZone: 'UTC' });

	let { data } = $props();
	const providers = $derived(data.services.filter((s) => !isLocalService(s)));
	const apps = $derived(data.services.filter(isLocalService).length);

	const KINDS: (ServiceKind | 'all')[] = ['all', 'official', 'platform', 'aggregator', 'app'];
	let kind = $state<ServiceKind | 'all'>('all');
	let model = $state('');
	let q = $state('');
	// How you reach it (API, Web, MCP…): each one picked narrows the list to providers offering all of them.
	let ways = $state<ServiceAccess[]>([]);
	const toggleWay = (a: ServiceAccess) => (ways = ways.includes(a) ? ways.filter((x) => x !== a) : [...ways, a]);
	const hasWays = (s: Service, need: ServiceAccess[]) => need.every((a) => s.meta.access?.includes(a));
	const level = (o: ServiceOffer) => offerLevel(o.meta, o.testedBy);

	const live = (o: ServiceOffer) => o.meta.status !== 'removed';
	const count = (s: Service) => s.offers.filter(live).length;
	const kindCount = (k: ServiceKind | 'all') => providers.filter((s) => k === 'all' || s.meta.kinds.includes(k)).length;
	// The ways some provider offers, most common first; counts follow the kind filter and the other picked ways.
	const WAYS = $derived.by(() => {
		const n = new Map<ServiceAccess, number>();
		for (const s of providers) for (const a of s.meta.access ?? []) n.set(a, (n.get(a) ?? 0) + 1);
		return [...n.keys()].sort((a, b) => n.get(b)! - n.get(a)!);
	});
	const wayCount = (a: ServiceAccess) =>
		providers.filter((s) => (kind === 'all' || s.meta.kinds.includes(kind)) && hasWays(s, ways.includes(a) ? ways : [...ways, a])).length;
	const official = $derived(providers.filter((s) => s.meta.kinds.includes('official')));

	// Every model offered somewhere, for the model filter.
	const models = $derived.by(() => {
		const m = new Map<string, ServiceOffer>();
		for (const s of providers) for (const o of s.offers) if (!m.has(o.model)) m.set(o.model, o);
		return [...m.values()].sort((a, b) => a.vendorName.localeCompare(b.vendorName) || a.modelName.localeCompare(b.modelName));
	});
	const modelOptions = $derived([{ value: '', label: 'Any model' }, ...models.map((o) => ({ value: o.model, label: `${o.vendorName} · ${o.modelName}` }))]);

	const shown = $derived(
		providers
			.filter((s) => kind === 'all' || s.meta.kinds.includes(kind))
			.filter((s) => hasWays(s, ways))
			.filter((s) => !model || s.offers.some((o) => o.model === model && live(o)))
			.filter((s) => {
				const t = q.trim().toLowerCase();
				return !t || s.name.toLowerCase().includes(t) || s.offers.some((o) => o.modelName.toLowerCase().includes(t) || o.vendorName.toLowerCase().includes(t));
			})
			// Third-party services first (the point of this page), then makers' own; most models first.
			.sort((a, b) => Number(a.meta.kinds.includes('official')) - Number(b.meta.kinds.includes('official')) || count(b) - count(a) || a.name.localeCompare(b.name))
	);

	// The grid: one column per third-party service of the chosen kind, after the makers' own.
	const thirdParty = $derived(
		providers
			.filter((s) => !s.meta.kinds.includes('official') && s.offers.length && (kind === 'all' || kind === 'official' || s.meta.kinds.includes(kind)))
			.sort((a, b) => count(b) - count(a) || a.name.localeCompare(b.name))
	);

	let layout = $state<ListView>('table');

	/** A provider's cheapest dollar price, preferring per-song and per-generation prices (comparable), then any. */
	function cheapest(s: Service) {
		const ps = s.offers.filter((o) => live(o) && o.meta.price?.currency === 'USD').map((o) => o.meta.price!);
		const whole = ps.filter((p) => p.per === 'song' || p.per === 'generation' || p.per === 'run');
		const pool = whole.length ? whole : ps;
		return pool.length ? pool.reduce((a, b) => (b.amount < a.amount ? b : a)) : null;
	}
	const testedCount = (s: Service) => s.offers.filter((o) => level(o) === 'tested').length;
	/**
	 * The makers whose models it offers, for the table's logo stack: by their best-rated
	 * model it offers (best across benchmarks, as on Models), then makers with no rated
	 * model by how many of their models it offers.
	 */
	const makers = (s: Service) => {
		const m = new Map<string, { o: ServiceOffer; best: number; n: number }>();
		for (const o of s.offers.filter(live)) {
			const r = data.best[o.model] ?? -Infinity;
			const x = m.get(o.vendor);
			if (!x) m.set(o.vendor, { o, best: r, n: 1 });
			else {
				x.n++;
				x.best = Math.max(x.best, r);
			}
		}
		return [...m.values()].sort((a, b) => b.best - a.best || b.n - a.n || a.o.vendorName.localeCompare(b.o.vendorName)).map((x) => x.o);
	};

	type SortKey = 'name' | 'models' | 'price' | 'checked';
	let sortKey = $state<SortKey | null>(null);
	let sortDir = $state<1 | -1>(1);
	const sortBy = (k: SortKey) => {
		if (sortKey === k) sortDir = sortDir === 1 ? -1 : 1;
		else {
			sortKey = k;
			sortDir = k === 'models' || k === 'checked' ? -1 : 1;
		}
	};
	const tableRows = $derived.by(() => {
		if (!sortKey) return shown;
		const k = sortKey;
		const val = (s: Service): number | string =>
			k === 'name' ? s.name.toLowerCase() : k === 'models' ? count(s) : k === 'checked' ? s.meta.verified : (cheapest(s)?.amount ?? Infinity);
		return [...shown].sort((a, b) => {
			const x = val(a),
				y = val(b);
			if (k === 'price' && (x === Infinity || y === Infinity)) return x === y ? 0 : x === Infinity ? 1 : -1;
			return (x < y ? -1 : x > y ? 1 : 0) * sortDir;
		});
	});
	const aria = (k: SortKey) => (sortKey === k ? (sortDir === 1 ? 'ascending' : 'descending') : 'none');

	const host = (url: string) => {
		try {
			return new URL(url).hostname.replace(/^www\./, '');
		} catch {
			return url;
		}
	};
</script>

<Seo title="Where to use music AI models online" description="Online services that offer music AI models: makers' own apps and APIs, hosting platforms, aggregators and creative apps, with the models each offers and their published prices." />

<div class="wrap page">
	<ServiceTabs on="providers" providers={providers.length} {apps} />
	<h1>Where to use the models online</h1>
	<p class="lede">
		The same model can be offered by its maker, by hosting platforms, by aggregators and by creative apps. Each provider here lists the <a href="/models">catalog models</a> it
		offers, with the price where it publishes one, the source and the day MIB checked it. A model missing from a provider means MIB hasn't found it there, not that it isn't
		offered. To run open models on your own machine, see <a href="/apps">Apps</a>.
	</p>

	<div class="filters">
		<div class="left">
			<div class="kinds" role="group" aria-label="Kind of service">
				{#each KINDS as k (k)}
					<button type="button" class="kind" aria-pressed={kind === k} onclick={() => (kind = k)}
						>{k === 'all' ? 'All' : SERVICE_KIND[k].label} <span class="n mono">{kindCount(k)}</span></button
					>
				{/each}
			</div>
			<div class="kinds ways" role="group" aria-label="How you use it">
				<span class="lab mono">Use via</span>
				{#each WAYS as a (a)}
					<button type="button" class="kind sm" aria-pressed={ways.includes(a)} disabled={!ways.includes(a) && !wayCount(a)} onclick={() => toggleWay(a)}
						>{SERVICE_ACCESS[a]} <span class="n mono">{wayCount(a)}</span></button
					>
				{/each}
				{#if ways.length}<button type="button" class="clear small" onclick={() => (ways = [])}>Clear</button>{/if}
			</div>
		</div>
		<div class="right">
			<ViewSwitch bind:value={layout} key="mib.providers.view" label="Show providers as" />
			<Select label="Offers" value={model} options={modelOptions} onchange={(v) => (model = v)} />
			<label class="search">
				<span class="visually-hidden">Search providers and models</span>
				<input type="text" role="searchbox" placeholder="Search providers or models" bind:value={q} />
			</label>
		</div>
	</div>

	{#if layout === 'table'}
		<div class="table-wrap tscroll">
			<table class="dtable">
				<thead>
					<tr>
						<th scope="col" aria-sort={aria('name')}><button type="button" onclick={() => sortBy('name')}>Provider</button></th>
						<th scope="col">Kind</th>
						<th scope="col" class="num" aria-sort={aria('models')}><button type="button" onclick={() => sortBy('models')}>Models</button></th>
						<th scope="col">Makers</th>
						<th scope="col">Access</th>
						<th scope="col" class="num" aria-sort={aria('price')}
							><button type="button" title="Its cheapest dollar price for one song, generation or run, when it states one" onclick={() => sortBy('price')}>From</button></th
						>
						<th scope="col">Free</th>
						<th scope="col" class="num"><Tip text="Offers MIB generates through, for its own benchmark entries">Tested</Tip></th>
						<th scope="col" aria-sort={aria('checked')}><button type="button" onclick={() => sortBy('checked')}>Checked</button></th>
					</tr>
				</thead>
				<tbody>
					{#each tableRows as s (s.id)}
						{@const low = cheapest(s)}
						{@const mk = makers(s)}
						<tr class:hl={!!model && s.offers.some((o) => o.model === model)}>
							<th scope="row"><a class="tname" href={serviceHref(s)}><MakerLogo logo={s.logo} name={s.name} size={22} /><span>{s.name}</span></a></th>
							<td class="small wrap">{s.meta.kinds.map((k) => SERVICE_KIND[k].label).join(', ')}</td>
							<td class="num mono">{count(s)}</td>
							<td>
								<Tip text={mk.map((o) => o.vendorName).join(', ') || 'None in the catalog yet'}
									><span class="stack">{#each mk.slice(0, 5) as o (o.vendor)}<MakerLogo logo={o.logo} name={o.vendorName} size={18} />{/each}{#if mk.length > 5}<span class="more mono">+{mk.length - 5}</span>{/if}</span></Tip
								>
							</td>
							<td class="small">{(s.meta.access ?? []).map((a) => SERVICE_ACCESS[a]).join(', ')}</td>
							<td class="num mono small">{#if low}<Tip text={priceText(low)}>{priceShort(low)}</Tip>{:else}<span class="muted">—</span>{/if}</td>
							<td class="small">{#if s.meta.pricing?.free}Yes{:else}<span class="muted">—</span>{/if}</td>
							<td class="num mono">{#if testedCount(s)}<span class="ok">{testedCount(s)}</span>{:else}<span class="muted">—</span>{/if}</td>
							<td class="small muted">{when(s.meta.verified)}</td>
						</tr>
					{:else}
						<tr><td colspan="9" class="empty muted">No provider matches.</td></tr>
					{/each}
				</tbody>
			</table>
		</div>
	{:else}
	<ul class="services">
		{#each shown as s (s.id)}
			{@const offers = s.offers.filter(live)}
			<li class="service">
				<div class="id">
					<a class="name" href={serviceHref(s)}><MakerLogo logo={s.logo} name={s.name} size={36} /><span>{s.name}</span></a>
					<p class="tags">
						{#each s.meta.kinds as k (k)}<Tip text={SERVICE_KIND[k].tip}><span class="tag" class:own={k === 'official'}>{SERVICE_KIND[k].label}</span></Tip>{/each}
					</p>
					<p class="stats mono">
						{offers.length} catalog {offers.length === 1 ? 'model' : 'models'}{#if s.meta.access?.length}{' · '}{s.meta.access.map((a) => SERVICE_ACCESS[a]).join(', ')}{/if}
					</p>
					<p class="stats">
						{#if s.meta.pricing?.free}<span class="free">Free tier</span>{/if}<a class="site" href={s.meta.url} rel="external noopener">{host(s.meta.url)}</a>
						<span class="muted">checked {when(s.meta.verified)}</span>
					</p>
				</div>
				<div class="body">
					<p class="desc">{s.meta.description}</p>
					{#if offers.length}
						<ul class="models">
							{#each offers as o (o.model)}
								<li>
									<a class="model" class:hl={o.model === model} href="/models/{o.model}"
										><MakerLogo logo={o.logo} name={o.vendorName} size={16} />{o.modelName}{#if level(o) !== 'documented'}<span class="st {level(o)}">{OFFER_LEVEL[level(o)].label.toLowerCase()}</span
											>{/if}</a
									>
								</li>
							{/each}
						</ul>
					{:else if s.meta.note}
						<p class="note muted small">{s.meta.note}</p>
					{/if}
				</div>
			</li>
		{:else}
			<li class="empty muted">No provider matches.</li>
		{/each}
	</ul>
	{/if}

	<section class="grid-sec" aria-labelledby="grid-title">
		<h2 id="grid-title">Which provider offers which model</h2>
		<OfferGrid
			cols={thirdParty}
			{official}
			prices
			note="Models offered outside their maker’s own service{kind !== 'all' && kind !== 'official' ? `, by ${SERVICE_KIND[kind].label.toLowerCase()} providers` : ''}."
		/>
	</section>

	<p class="muted small foot">
		Every service comes from a file in <a href="https://github.com/music-intelligence/music-intelligence-benchmark/tree/main/benchmark/services" rel="external noopener" class="mono"
			>benchmark/services</a
		>, with its sources. No affiliate links, nothing sponsored. Know a service or a price that is missing or out of date? Edit it there or open an issue.
	</p>
</div>

<style>
	.page {
		padding-top: 40px;
	}
	.filters {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: flex-end;
		gap: 12px 20px;
		margin-top: 24px;
	}
	.kinds {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.kind {
		padding: 6px 12px;
		border: 1px solid var(--line-strong);
		border-radius: 999px;
		background: none;
		color: var(--ink-2);
		font: inherit;
		font-size: 0.88rem;
		cursor: pointer;
	}
	.kind[aria-pressed='true'] {
		background: var(--ink);
		border-color: var(--ink);
		color: var(--bg);
	}
	.left {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.ways {
		align-items: center;
	}
	.ways .lab {
		margin-right: 4px;
		font-size: 0.7rem;
		text-transform: uppercase;
		letter-spacing: 0.06em;
		color: var(--muted);
	}
	.kind:disabled {
		opacity: 0.4;
		cursor: default;
	}
	.kind.sm {
		padding: 3px 10px;
		font-size: 0.82rem;
	}
	.clear {
		border: 0;
		background: none;
		color: var(--muted);
		text-decoration: underline;
		cursor: pointer;
		font: inherit;
		font-size: 0.82rem;
	}
	.kind .n {
		opacity: 0.6;
		font-size: 0.78rem;
	}
	.right {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 10px;
	}
	/* The same height as the model picker beside it, so both sit on one line. */
	.search {
		display: flex;
		margin: 0;
	}
	.search input {
		width: 240px;
		height: 36px;
		margin: 0;
		padding: 0 12px;
		font-size: 0.9rem;
	}
	.tscroll {
		margin-top: 20px;
	}
	.dtable td.wrap {
		white-space: normal;
		min-width: 100px;
	}
	.tname {
		display: inline-flex;
		align-items: center;
		gap: 9px;
		color: var(--ink);
		text-decoration: none;
	}
	.tname:hover span {
		text-decoration: underline;
	}
	.stack {
		display: inline-flex;
		align-items: center;
		gap: 3px;
	}
	.stack .more {
		margin-left: 3px;
		font-size: 0.72rem;
		color: var(--muted);
	}
	.ok {
		color: var(--signal-ink, var(--signal));
		font-weight: 600;
	}
	.services {
		list-style: none;
		padding: 0;
		margin: 20px 0 0;
		border-top: 1px solid var(--line);
	}
	.service {
		display: grid;
		grid-template-columns: minmax(220px, 300px) minmax(0, 1fr);
		gap: 8px 32px;
		padding: 18px 0;
		border-bottom: 1px solid var(--line);
	}
	.name {
		display: inline-flex;
		align-items: center;
		gap: 12px;
		color: inherit;
		text-decoration: none;
		font-size: 1.15rem;
		font-weight: 500;
	}
	.name:hover span {
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	.tags {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
		margin: 10px 0 0;
	}
	.tag {
		padding: 1px 7px;
		border-radius: 6px;
		font-size: 0.72rem;
		background: color-mix(in srgb, var(--signal) 14%, transparent);
		color: var(--ink);
	}
	.tag.own {
		background: color-mix(in srgb, var(--ink) 9%, transparent);
	}
	.stats {
		display: flex;
		flex-wrap: wrap;
		gap: 2px 10px;
		margin: 6px 0 0;
		font-size: 0.8rem;
		color: var(--muted);
	}
	.free {
		color: var(--ink-2);
	}
	.site {
		color: var(--muted);
	}
	.desc {
		margin: 0;
		color: var(--ink-2);
		font-size: 0.95rem;
		max-width: 76ch;
	}
	.models {
		list-style: none;
		padding: 0;
		margin: 12px 0 0;
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.model {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 3px 10px 3px 4px;
		border: 1px solid var(--line-strong);
		border-radius: 999px;
		font-size: 0.85rem;
		color: var(--ink);
		text-decoration: none;
		white-space: nowrap;
	}
	.model:hover {
		border-color: var(--ink-2);
	}
	.model.hl {
		border-color: var(--signal);
	}
	.price,
	.st {
		color: var(--muted);
		font-size: 0.74rem;
	}
	.note {
		margin: 10px 0 0;
		max-width: 76ch;
	}
	.empty {
		padding: 24px 0;
	}
	.grid-sec {
		margin-top: 48px;
	}
	.grid-sec h2 {
		margin-bottom: 6px;
	}
	.foot {
		margin-top: 32px;
	}
	@media (max-width: 760px) {
		.service {
			grid-template-columns: 1fr;
		}
		.right,
		.search {
			width: 100%;
		}
		.search input {
			width: 100%;
		}
	}
</style>
