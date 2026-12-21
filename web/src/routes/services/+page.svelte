<script lang="ts">
	// Online services that offer music AI models: makers' own apps and APIs,
	// platforms, aggregators and creative apps, each with the catalog models it
	// offers, then a grid of which model is offered where and at what price.
	// Software that runs on your own machine is under /apps. A model a service
	// doesn't list is "not listed", never "unavailable": Music Intelligence only records what it
	// has checked.
	import Seo from '#lib/components/Seo.svelte';
	import SearchIcon from '~icons/iconoir/search';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import OfferGrid from '#lib/components/OfferGrid.svelte';
	import DirectoryHead from '#lib/components/DirectoryHead.svelte';
	import { GITHUB_URL } from '#lib/components/Seo.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import { page } from '$app/state';
	import { untrack } from 'svelte';
	import { replaceState } from '$app/navigation';
	import { OFFER_LEVEL, SERVICE_ACCESS, SERVICE_KIND, isLocalService, isOnlineService, offerLevel, priceShort, priceText, serviceHref, type Service, type ServiceAccess, type ServiceKind, type ServiceOffer } from '#lib/api.ts';
	/** A calendar date (YYYY-MM-DD) as words, without shifting it by time zone. */
	const when = (d: string) => new Date(d + 'T00:00:00Z').toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' });

	let { data } = $props();
	const services = $derived(data.services.filter(isOnlineService));
	const apps = $derived(data.services.filter(isLocalService).length);

	const KINDS: (ServiceKind | 'all')[] = ['all', 'official', 'platform', 'aggregator', 'app'];
	// The filters start from the address (?kind=…&model=…&via=api,web&order=…&q=…) and are
	// written back to it, so a copied link opens the same view.
	const asked = page.url.searchParams;
	const askedKind = asked.get('kind');
	let kind = $state<ServiceKind | 'all'>(askedKind && askedKind in SERVICE_KIND ? (askedKind as ServiceKind) : 'all');
	let model = $state(asked.get('model') ?? '');
	let q = $state(asked.get('q') ?? '');
	// How you reach it (API, Web, MCP…): each one picked narrows the list to services offering all of them.
	let ways = $state<ServiceAccess[]>((asked.get('via') ?? '').split(',').filter((a): a is ServiceAccess => a in SERVICE_ACCESS));
	const toggleWay = (a: ServiceAccess) => (ways = ways.includes(a) ? ways.filter((x) => x !== a) : [...ways, a]);
	const hasWays = (s: Service, need: ServiceAccess[]) => need.every((a) => s.meta.access?.includes(a));
	const level = (o: ServiceOffer) => offerLevel(o.meta, o.testedBy);

	const live = (o: ServiceOffer) => o.meta.status !== 'removed';
	const count = (s: Service) => s.offers.filter(live).length;
	const kindCount = (k: ServiceKind | 'all') => services.filter((s) => k === 'all' || s.meta.kinds.includes(k)).length;
	// The ways some service offers, most common first; counts follow the kind filter and the other picked ways.
	const WAYS = $derived.by(() => {
		const n = new Map<ServiceAccess, number>();
		for (const s of services) for (const a of s.meta.access ?? []) n.set(a, (n.get(a) ?? 0) + 1);
		return [...n.keys()].sort((a, b) => n.get(b)! - n.get(a)!);
	});
	const wayCount = (a: ServiceAccess) =>
		services.filter((s) => (kind === 'all' || s.meta.kinds.includes(kind)) && hasWays(s, ways.includes(a) ? ways : [...ways, a])).length;
	const official = $derived(services.filter((s) => s.meta.kinds.includes('official')));

	// Every model offered somewhere, for the model filter.
	const models = $derived.by(() => {
		const m = new Map<string, ServiceOffer>();
		for (const s of services) for (const o of s.offers) if (!m.has(o.model)) m.set(o.model, o);
		return [...m.values()].sort((a, b) => a.vendorName.localeCompare(b.vendorName) || a.modelName.localeCompare(b.modelName));
	});
	const modelOptions = $derived([{ value: '', label: 'Any model' }, ...models.map((o) => ({ value: o.model, label: `${o.vendorName} · ${o.modelName}` }))]);

	const shown = $derived(
		services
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
		services
			.filter((s) => !s.meta.kinds.includes('official') && s.offers.length && (kind === 'all' || kind === 'official' || s.meta.kinds.includes(kind)))
			.sort((a, b) => count(b) - count(a) || a.name.localeCompare(b.name))
	);



	/** A service's cheapest dollar price, preferring per-song and per-generation prices (comparable), then any. */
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

	type Order = 'models' | 'price' | 'name' | 'checked';
	const ORDERS: { value: Order; label: string }[] = [
		{ value: 'models', label: 'Most models' },
		{ value: 'price', label: 'Cheapest' },
		{ value: 'name', label: 'Name' },
		{ value: 'checked', label: 'Recently checked' }
	];
	const askedOrder = asked.get('order');
	let order = $state<Order>(ORDERS.some((o) => o.value === askedOrder) ? (askedOrder as Order) : 'models');

	$effect(() => {
		const want: [string, string][] = [
			['kind', kind === 'all' ? '' : kind],
			['model', model],
			['via', ways.join(',')],
			['order', order === 'models' ? '' : order],
			['q', q.trim()]
		];
		// The address itself is not tracked: writing it must not run this again.
		untrack(() => {
			const u = new URL(location.href);
			for (const [k, v] of want) v ? u.searchParams.set(k, v) : u.searchParams.delete(k);
			u.search = u.search.replaceAll('%2C', ',').replaceAll('%2F', '/'); // via=web,api and model=maker/model, readable
			if (u.href !== location.href) replaceState(u, page.state);
		});
	});
	const ordered = (list: Service[]) => {
		const val = (s: Service): number | string =>
			order === 'name' ? s.name.toLowerCase() : order === 'models' ? -count(s) : order === 'checked' ? -Date.parse(s.meta.verified) : (cheapest(s)?.amount ?? Infinity);
		return [...list].sort((a, b) => {
			const x = val(a),
				y = val(b);
			return (x < y ? -1 : x > y ? 1 : 0) || a.name.localeCompare(b.name);
		});
	};
	/** Third-party services first (the point of this page), then makers' own. */
	const sections = $derived([
		{ label: 'Platforms, aggregators and apps', rows: ordered(shown.filter((s) => !s.meta.kinds.includes('official'))) },
		{ label: 'Makers’ own', rows: ordered(shown.filter((s) => s.meta.kinds.includes('official'))) }
	]);

	const host = (url: string) => {
		try {
			return new URL(url).hostname.replace(/^www\./, '');
		} catch {
			return url;
		}
	};
</script>

<Seo title="Where to use music AI models online" description="Online services that offer music AI models: makers' own apps and APIs, hosting platforms, aggregators and creative apps, with the models each offers and their published prices." />

<div class="wrap d-page">
	<DirectoryHead
		on="services"
		title="Services"
		stats={[
			{ value: services.length, label: 'online services' },
			{ value: models.length, label: 'catalog models offered' },
			{ value: services.filter((s) => s.meta.pricing?.free).length, label: 'with a free tier' },
			{ value: services.filter((s) => testedCount(s) > 0).length, label: 'tested by Music Intelligence' }
		]}
	>
		{#snippet lede()}Makers, platforms, aggregators and apps offering the <a href="/models">catalog models</a> online, with prices and the day Music Intelligence checked. To run them yourself, see <a href="/apps">Apps</a>.{/snippet}
	</DirectoryHead>

	<section class="d-sec" id="all">
		<header class="d-head">
			<p class="n">01</p>
			<h2>All services</h2>
			<p class="aside"><b>{shown.length}</b> of {services.length}</p>
		</header>

		<div class="d-filter" role="group" aria-label="Kind of service">
			{#each KINDS as k (k)}
				<button type="button" aria-pressed={kind === k} onclick={() => (kind = k)}>{k === 'all' ? 'All' : SERVICE_KIND[k].label}<span class="n">{kindCount(k)}</span></button>
			{/each}
		</div>

		<div class="narrow">
			<label class="search">
				<SearchIcon aria-hidden="true" />
				<input type="text" role="searchbox" placeholder="Search services or the models they offer" bind:value={q} aria-label="Search services and models" />
			</label>
			<div class="selects d-quiet">
				<Select label="Offers" value={model} options={modelOptions} onchange={(v) => (model = v)} />
				<Select label="Order" value={order} options={ORDERS} onchange={(v) => (order = v as Order)} />
			</div>
		</div>
		<div class="d-filter ways" role="group" aria-label="How you use it">
			<span class="lab">Use via</span>
			{#each WAYS as a (a)}
				<button type="button" aria-pressed={ways.includes(a)} disabled={!ways.includes(a) && !wayCount(a)} onclick={() => toggleWay(a)}>{SERVICE_ACCESS[a]}<span class="n">{wayCount(a)}</span></button>
			{/each}
			{#if ways.length}<button type="button" class="clear" onclick={() => (ways = [])}>Clear</button>{/if}
		</div>

		{#if shown.length}
			<div class="cols" aria-hidden="true"><span>Service</span><span>Models offered</span><span>Use via</span><span class="r">From</span><span class="r">Tested</span><span class="r">Checked</span></div>
			{#each sections as g (g.label)}
				{#if g.rows.length}
					<h3 class="grp-h"><span>{g.label}</span><span class="cnt">{g.rows.length}</span></h3>
					<ul class="d-rows svc">
						{#each g.rows as s (s.id)}
							{@const low = cheapest(s)}
							{@const mk = makers(s)}
							<li class:hl={!!model && s.offers.some((o) => o.model === model)}>
								<span class="who">
									<MakerLogo logo={s.logo} name={s.name} size={32} />
									<span class="wt">
										<a class="d-row-link nm" href={serviceHref(s)}>{s.name}</a>
										<span class="sub">{s.meta.kinds.map((k) => SERVICE_KIND[k].label).join(' · ')}{s.meta.pricing?.free ? ' · free tier' : ''}</span>
									</span>
								</span>
								<span class="offers">
									<span class="stack" title={mk.map((o) => o.vendorName).join(', ')}>{#each mk.slice(0, 5) as o (o.vendor)}<MakerLogo logo={o.logo} name={o.vendorName} size={20} />{/each}</span>
									<span class="oc"><b>{count(s)}</b>{mk.length > 5 ? ` · ${mk.length} makers` : ''}</span>
								</span>
								<span class="ways-cell">{(s.meta.access ?? []).map((a) => SERVICE_ACCESS[a]).join(', ')}</span>
								<span class="price">{#if low}<Tip text={priceText(low)}><span>{priceShort(low)}</span></Tip>{:else}<span class="none">–</span>{/if}</span>
								<span class="tested">{#if testedCount(s)}<span class="ok">✓ {testedCount(s)}</span>{:else}<span class="none">–</span>{/if}</span>
								<span class="checked">{when(s.meta.verified)}</span>
							</li>
						{/each}
					</ul>
				{/if}
			{/each}
		{:else}
			<p class="nothing">No service matches. <button class="clear" onclick={() => ((kind = 'all'), (ways = []), (model = ''), (q = ''))}>Clear filters</button></p>
		{/if}
		<p class="d-note">“From” is its cheapest stated dollar price for one song, generation or run. “Tested” counts the models Music Intelligence generates through it for its own benchmark.</p>
	</section>

	<section class="d-sec" id="grid">
		<header class="d-head">
			<p class="n">02</p>
			<h2>Which service offers which model</h2>
		</header>
		<OfferGrid
			cols={thirdParty}
			{official}
			prices
			note="Models offered outside their maker’s own service{kind !== 'all' && kind !== 'official' ? `, by ${SERVICE_KIND[kind].label.toLowerCase()} services` : ''}."
		/>
	</section>

	<p class="d-correct">
		Every service comes with its sources, and each page keeps the history of its changes. No affiliate links, nothing sponsored. Know a
		service or a price that is missing or out of date? <a href="{GITHUB_URL}/issues/new" rel="external noopener">Tell us on GitHub</a>.
	</p>
</div>

<style>
	.d-filter.ways {
		margin-top: 16px;
	}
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
	.selects {
		display: flex;
		flex-wrap: wrap;
		gap: 10px 14px;
	}
	.clear {
		padding: 0;
		border: 0;
		background: none;
		color: var(--signal-ink) !important;
		font: inherit;
		font-size: 0.88rem;
		cursor: pointer;
		box-shadow: none !important;
	}

	/* ── The list ── */
	.cols,
	.svc > li {
		display: grid;
		grid-template-columns: minmax(0, 1.4fr) minmax(160px, 1fr) minmax(120px, 0.9fr) 100px 70px 100px;
		align-items: center;
		gap: 16px;
	}
	.cols {
		margin-top: 32px;
		padding-bottom: 8px;
		font-family: var(--font-mono);
		font-size: 0.64rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.r {
		text-align: right;
	}
	.grp-h {
		display: flex;
		align-items: baseline;
		gap: 10px;
		margin: 26px 0 0;
		padding: 0 0 8px;
		border-bottom: 1px solid var(--rule);
		font-size: 1.05rem;
		font-weight: 650;
	}
	.grp-h .cnt {
		font-family: var(--font-mono);
		font-size: 0.72rem;
		font-weight: 400;
		color: var(--muted);
	}
	.svc > li {
		padding: 11px 0;
	}
	.svc > li:first-child {
		border-top: 0;
	}
	.svc > li.hl {
		background: color-mix(in srgb, var(--signal) 7%, transparent);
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
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: var(--ink);
		font-weight: 600;
		text-decoration: none;
	}
	.svc > li:hover .nm {
		color: var(--signal-ink);
	}
	.sub {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 0.8rem;
		color: var(--muted);
	}
	.offers {
		display: flex;
		align-items: center;
		gap: 10px;
		min-width: 0;
	}
	.stack {
		display: flex;
	}
	.stack :global(.logo + .logo) {
		margin-left: -5px;
	}
	.stack :global(.logo) {
		box-shadow: 0 0 0 2px var(--bg);
		border-radius: 6px;
	}
	.oc {
		font-size: 0.86rem;
		color: var(--muted);
		white-space: nowrap;
	}
	.oc b {
		color: var(--ink);
		font-variant-numeric: tabular-nums;
	}
	.ways-cell {
		font-size: 0.86rem;
		color: var(--ink-2);
	}
	.price,
	.tested,
	.checked {
		text-align: right;
		white-space: nowrap;
	}
	.price {
		position: relative;
		z-index: 2;
		font-family: var(--font-mono);
		font-size: 0.86rem;
		font-weight: 600;
	}
	.tested {
		font-family: var(--font-mono);
		font-size: 0.82rem;
	}
	.ok {
		color: var(--signal-ink);
		font-weight: 600;
	}
	.checked {
		font-size: 0.8rem;
		color: var(--muted);
	}
	.none {
		color: var(--muted);
		font-weight: 400;
	}
	.nothing {
		margin-top: 24px;
		padding: 32px 0;
		border-top: 1px solid var(--line);
		color: var(--muted);
	}
	.d-note {
		margin-top: 16px;
	}

	@media (max-width: 1100px) {
		.cols,
		.svc > li {
			grid-template-columns: minmax(0, 1.4fr) minmax(150px, 1fr) 100px 70px;
		}
		.cols > :nth-child(3),
		.cols > :nth-child(6),
		.ways-cell,
		.checked {
			display: none;
		}
	}
	@media (max-width: 720px) {
		.cols {
			display: none;
		}
		.svc > li {
			grid-template-columns: minmax(0, 1fr) auto;
			gap: 4px 12px;
		}
		.offers {
			grid-column: 1;
			grid-row: 2;
			padding-left: 44px;
		}
		.price {
			grid-row: 1;
			grid-column: 2;
		}
		.tested {
			display: none;
		}
	}
</style>
