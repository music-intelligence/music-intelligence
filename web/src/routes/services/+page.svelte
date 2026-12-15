<script lang="ts">
	// Where people can use music AI models: each service with the catalog models
	// it offers, then a grid of which model is offered where. A model a service
	// doesn't list is "not listed", never "unavailable": MIB only records what
	// it has checked.
	import Seo from '#lib/components/Seo.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import { OFFER_LEVEL, SERVICE_ACCESS, SERVICE_KIND, offerLevel, priceShort, priceText, type Service, type ServiceKind, type ServiceOffer } from '#lib/api.ts';
	/** A calendar date (YYYY-MM-DD) as words, without shifting it by time zone. */
	const when = (d: string) => new Date(d + 'T00:00:00Z').toLocaleDateString(undefined, { dateStyle: 'medium', timeZone: 'UTC' });

	let { data } = $props();

	const KINDS: (ServiceKind | 'all')[] = ['all', 'official', 'platform', 'aggregator', 'app', 'local'];
	let kind = $state<ServiceKind | 'all'>('all');
	let model = $state('');
	let q = $state('');
	/** The grid shows how sure MIB is of each offer, or its price. */
	let view = $state<'offers' | 'prices'>('offers');
	const level = (o: ServiceOffer) => offerLevel(o.meta, o.testedBy);
	const MARK = { tested: '✓', documented: '●', advertised: '◐', removed: '×' } as const;

	const live = (o: ServiceOffer) => o.meta.status !== 'removed';
	const count = (s: Service) => s.offers.filter(live).length;
	const kindCount = (k: ServiceKind | 'all') => data.services.filter((s) => k === 'all' || s.meta.kinds.includes(k)).length;

	// Every model offered somewhere, for the model filter and the grid.
	const models = $derived.by(() => {
		const m = new Map<string, ServiceOffer>();
		for (const s of data.services) for (const o of s.offers) if (!m.has(o.model)) m.set(o.model, o);
		return [...m.values()].sort((a, b) => a.vendorName.localeCompare(b.vendorName) || a.modelName.localeCompare(b.modelName));
	});
	const modelOptions = $derived([{ value: '', label: 'Any model' }, ...models.map((o) => ({ value: o.model, label: `${o.vendorName} · ${o.modelName}` }))]);

	const shown = $derived(
		data.services
			.filter((s) => kind === 'all' || s.meta.kinds.includes(kind))
			.filter((s) => !model || s.offers.some((o) => o.model === model && live(o)))
			.filter((s) => {
				const t = q.trim().toLowerCase();
				return !t || s.name.toLowerCase().includes(t) || s.offers.some((o) => o.modelName.toLowerCase().includes(t) || o.vendorName.toLowerCase().includes(t));
			})
			// Third-party services first (the point of this page), then makers' own; most models first.
			.sort((a, b) => Number(a.meta.kinds.includes('official')) - Number(b.meta.kinds.includes('official')) || count(b) - count(a) || a.name.localeCompare(b.name))
	);

	// The grid: one column per third-party service, plus one for the makers' own services.
	const thirdParty = $derived(
		data.services
			.filter((s) => !s.meta.kinds.includes('official') && s.offers.length && (kind === 'all' || kind === 'official' || s.meta.kinds.includes(kind)))
			.sort((a, b) => count(b) - count(a))
	);
	const officialOffer = (id: string) => data.services.filter((s) => s.meta.kinds.includes('official')).flatMap((s) => s.offers.filter((o) => o.model === id)).find(live);
	// Rows: models at least one third-party service offers, grouped by maker.
	const gridRows = $derived(models.filter((o) => thirdParty.some((s) => s.offers.some((x) => x.model === o.model))));
	const cell = (s: Service, id: string) => s.offers.find((o) => o.model === id);
	const free = (s: Service) => s.meta.pricing?.model === 'free';
	// In the prices view, only models with a price (or a free runtime) somewhere.
	const priceRows = $derived(
		gridRows.filter((r) =>
			thirdParty.some((s) => {
				const c = cell(s, r.model);
				return c && level(c) !== 'removed' && (c.meta.price || free(s));
			})
		)
	);

	const host = (url: string) => {
		try {
			return new URL(url).hostname.replace(/^www\./, '');
		} catch {
			return url;
		}
	};
</script>

<Seo title="Where to use music AI models" description="Services that offer music AI models: makers' own apps and APIs, hosting platforms, aggregators and local runtimes, with the models each offers and their published prices." />

<div class="wrap page">
	<p class="eyebrow">Services</p>
	<h1>Where to use the models</h1>
	<p class="lede">
		The same model can be offered by its maker, by hosting platforms, by aggregators and by local software. Each service here lists the <a href="/models">catalog models</a> it
		offers, with the price where it publishes one, the source and the day MIB checked it. A model missing from a service means MIB hasn't found it there, not that it isn't
		offered.
	</p>

	<div class="filters">
		<div class="kinds" role="group" aria-label="Kind of service">
			{#each KINDS as k (k)}
				<button type="button" class="kind" aria-pressed={kind === k} onclick={() => (kind = k)}
					>{k === 'all' ? 'All' : SERVICE_KIND[k].label} <span class="n mono">{kindCount(k)}</span></button
				>
			{/each}
		</div>
		<div class="right">
			<Select label="Offers" value={model} options={modelOptions} onchange={(v) => (model = v)} />
			<label class="search">
				<span class="visually-hidden">Search services and models</span>
				<input type="text" role="searchbox" placeholder="Search services or models" bind:value={q} />
			</label>
		</div>
	</div>

	<ul class="services">
		{#each shown as s (s.id)}
			{@const offers = s.offers.filter(live)}
			<li class="service">
				<div class="id">
					<a class="name" href="/services/{s.id}"><MakerLogo logo={s.logo} name={s.name} size={36} /><span>{s.name}</span></a>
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
			<li class="empty muted">No service matches.</li>
		{/each}
	</ul>

	{#if gridRows.length}
		<section class="grid-sec" aria-labelledby="grid-title">
			<div class="grid-head">
				<h2 id="grid-title">{view === 'prices' ? 'Prices by model and service' : 'Which service offers which model'}</h2>
				<div class="kinds" role="group" aria-label="The grid shows">
					<button type="button" class="kind" aria-pressed={view === 'offers'} onclick={() => (view = 'offers')}>Who offers what</button>
					<button type="button" class="kind" aria-pressed={view === 'prices'} onclick={() => (view = 'prices')}>Prices</button>
				</div>
			</div>
			{#if view === 'offers'}
				<p class="muted">
					Models offered outside their maker’s own service{kind !== 'all' && kind !== 'official' ? `, by ${SERVICE_KIND[kind].label.toLowerCase()} services` : ''}.
					{#each ['tested', 'documented', 'advertised', 'removed'] as const as l (l)}<Tip text={OFFER_LEVEL[l].tip}
							><span class="key"><span class="lv {l}">{MARK[l]}</span> {OFFER_LEVEL[l].label.toLowerCase()}</span></Tip
						>{' '}{/each}<span class="key"><span class="lv none">·</span> not listed (not known)</span>
				</p>
			{:else}
				<p class="muted">
					Each service’s price for one unit, as it states it. <span class="mono">gen</span> is one generation (one request’s result), <span class="mono">min</span> and
					<span class="mono">s</span> are per minute or second of output, ≈ is an estimate. Credits are the service’s own, so see its page for what they cost. Units differ: compare
					with care. <span class="mono">—</span> means offered without a recorded price; models with no price anywhere are left out. Hover a price for its conditions.
				</p>
			{/if}
			<div class="scroll">
				<table class="grid" class:prices={view === 'prices'}>
					<thead>
						<tr>
							<th scope="col" class="m">Model</th>
							<th scope="col"><span class="colh"><span class="vt">Maker’s own</span></span></th>
							{#each thirdParty as s (s.id)}<th scope="col"><a class="colh" href="/services/{s.id}"><span class="vt">{s.name}</span><MakerLogo logo={s.logo} name={s.name} size={18} /></a></th>{/each}
						</tr>
					</thead>
					<tbody>
						{#each view === 'prices' ? priceRows : gridRows as r (r.model)}
							{@const own = officialOffer(r.model)}
							<tr>
								<th scope="row" class="m"><a href="/models/{r.model}"><MakerLogo logo={r.logo} name={r.vendorName} size={16} />{r.modelName}</a></th>
								<td>
										{#if !own}<span class="lv none">·</span>
										{:else if view === 'prices'}{#if own.meta.price}<Tip text={[priceText(own.meta.price), own.meta.price.note].filter(Boolean).join(' · ')}><span class="pr mono">{priceShort(own.meta.price)}</span></Tip
											>{:else}<Tip text="Offered by {r.vendorName}; see the model page for its price"><span class="lv none">—</span></Tip>{/if}
										{:else}<Tip text="{OFFER_LEVEL[level(own)].label}: offered by {r.vendorName}"><span class="lv {level(own)}">{MARK[level(own)]}</span></Tip>{/if}
									</td>
									{#each thirdParty as s (s.id)}
										{@const c = cell(s, r.model)}
										{@const l = c && level(c)}
										<td>
											{#if !c || !l}<span class="lv none">·</span>
											{:else if view === 'prices' && l !== 'removed'}{#if c.meta.price}<Tip text={[c.meta.name, priceText(c.meta.price), c.meta.price.note, l === 'advertised' ? 'Advertised, not matched exactly' : ''].filter(Boolean).join(' · ')}
														><span class="pr mono" class:adv={l === 'advertised'}>{priceShort(c.meta.price)}</span></Tip
													>{:else if free(s)}<Tip text="Free software: runs on your own machine"><span class="pr free">free</span></Tip
													>{:else}<Tip text="Offered; no price recorded"><span class="lv none">—</span></Tip>{/if}
											{:else}<Tip text={[OFFER_LEVEL[l].label, c.meta.name, c.meta.note ?? (l === 'tested' ? `MIB’s ${c.testedBy.join(', ')}` : OFFER_LEVEL[l].tip)].filter(Boolean).join(' · ')}
													><span class="lv {l}">{MARK[l]}</span></Tip
												>{/if}
										</td>
									{/each}
								</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</section>
	{/if}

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
	.search input {
		width: 240px;
		margin: 0;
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
	.key {
		white-space: nowrap;
		margin-right: 8px;
	}
	.scroll {
		overflow-x: auto;
		margin-top: 14px;
		border: 1px solid var(--line);
		border-radius: var(--radius);
	}
	.grid {
		border-collapse: collapse;
		width: 100%;
		font-size: 0.86rem;
	}
	.grid th,
	.grid td {
		padding: 6px 10px;
		border-bottom: 1px solid var(--line);
		text-align: center;
		white-space: nowrap;
	}
	.grid thead th {
		font-weight: 500;
		font-size: 0.8rem;
		color: var(--ink-2);
		vertical-align: bottom;
	}
	.grid .m {
		text-align: left;
		position: sticky;
		left: 0;
		background: var(--surface, var(--bg));
	}
	.grid tbody th a,
	.colh {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		color: var(--ink);
		text-decoration: none;
		font-weight: 400;
	}
	.grid tbody th a:hover,
	a.colh:hover {
		text-decoration: underline;
	}
	.grid tbody tr:last-child > * {
		border-bottom: 0;
	}
	.lv.tested {
		color: var(--signal-ink, var(--signal));
		font-weight: 700;
	}
	.lv.documented {
		color: var(--signal-ink, var(--signal));
	}
	.lv.advertised {
		color: var(--ink-2);
	}
	.lv.removed,
	.lv.none {
		color: var(--muted);
	}
	.st.tested {
		color: var(--signal-ink, var(--signal));
		font-style: normal;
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
	.grid tbody th,
	.grid thead th {
		font-family: inherit;
		text-transform: none;
		letter-spacing: normal;
	}
	.grid tbody th {
		font-size: 0.86rem;
		font-weight: 400;
		color: var(--ink);
	}
	.grid-head {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 10px 20px;
	}
	.grid-head h2 {
		margin: 0;
	}
	.grid thead th:not(.m) .colh {
		flex-direction: column;
		gap: 6px;
	}
	.vt {
		writing-mode: vertical-rl;
		transform: rotate(180deg);
		max-height: 150px;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.grid td,
	.grid thead th:not(.m) {
		padding-left: 6px;
		padding-right: 6px;
	}
	.pr {
		font-size: 0.74rem;
		white-space: nowrap;
		color: var(--ink);
	}
	.pr.free {
		color: var(--signal-ink, var(--signal));
	}
	.pr.adv {
		color: var(--ink-2);
		font-style: italic;
	}
	.grid tbody tr:hover > * {
		background: color-mix(in srgb, var(--ink) 4%, var(--surface, var(--bg)));
	}
</style>
