<script lang="ts">
	// Which service offers which model: one row per model (or per model family,
	// folded until opened), one column per service. The header row and the model
	// column stay in view while the grid scrolls. Used by /providers (with a
	// makers' own column and a prices view) and by /apps.
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import Switch from '#lib/components/ui/Switch.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import { OFFER_LEVEL, offerLevel, priceShort, priceText, serviceHref, type OfferLevel, type Service, type ServiceOffer } from '#lib/api.ts';

	let {
		cols,
		official = [],
		prices = false,
		note = ''
	}: {
		/** The services, one column each, in order. */
		cols: Service[];
		/** Makers' own services: with any, a first "Maker’s own" column. */
		official?: Service[];
		/** Offer a prices view. */
		prices?: boolean;
		/** What the grid covers, after its title. */
		note?: string;
	} = $props();

	let view = $state<'offers' | 'prices'>('offers');
	/** Rows grouped by model family ("Suno v6"), each family folded into one row until opened. */
	let grouped = $state(false);
	let open = $state<Record<string, boolean>>({});
	/** The column under the pointer, highlighted down the grid. */
	let hc = $state(-1);

	const level = (o: ServiceOffer) => offerLevel(o.meta, o.testedBy);
	const MARK = { tested: '✓', documented: '●', advertised: '◐', removed: '×' } as const;
	const RANK: Record<OfferLevel, number> = { tested: 3, documented: 2, advertised: 1, removed: 0 };
	const live = (o: ServiceOffer) => o.meta.status !== 'removed';

	type Col = { id: string; name: string; logo: string | null; svc: Service | null };
	const columns = $derived<Col[]>([
		...(official.length ? [{ id: '', name: 'Maker’s own', logo: null, svc: null }] : []),
		...cols.map((s) => ({ id: s.id, name: s.name, logo: s.logo, svc: s }))
	]);
	const at = (c: Col, id: string) => (c.svc ? c.svc.offers.find((o) => o.model === id) : official.flatMap((s) => s.offers.filter((o) => o.model === id)).find(live));
	const free = (c: Col) => c.svc?.meta.pricing?.model === 'free';

	// Rows: every model a column service offers, by maker then name.
	const models = $derived.by(() => {
		const m = new Map<string, ServiceOffer>();
		for (const s of cols) for (const o of s.offers) if (!m.has(o.model)) m.set(o.model, o);
		return [...m.values()].sort((a, b) => a.vendorName.localeCompare(b.vendorName) || a.modelName.localeCompare(b.modelName, undefined, { numeric: true }));
	});
	// In the prices view, only models with a price (or a free runtime) somewhere.
	const priced = $derived(
		models.filter((r) =>
			columns.some((c) => {
				const o = at(c, r.model);
				return o && level(o) !== 'removed' && (o.meta.price || free(c));
			})
		)
	);

	type Row = { type: 'model'; r: ServiceOffer; sub: boolean } | { type: 'family'; key: string; name: string; first: ServiceOffer; members: ServiceOffer[]; open: boolean };
	const familyKey = (o: ServiceOffer) => (o.series ? `${o.vendor}/${o.series}` : o.model);
	const rows = $derived.by<Row[]>(() => {
		const base = view === 'prices' ? priced : models;
		if (!grouped) return base.map((r) => ({ type: 'model', r, sub: false }));
		const groups = new Map<string, ServiceOffer[]>();
		for (const r of base) groups.set(familyKey(r), [...(groups.get(familyKey(r)) ?? []), r]);
		const out: Row[] = [];
		for (const [key, members] of groups) {
			if (members.length === 1) {
				out.push({ type: 'model', r: members[0], sub: false });
				continue;
			}
			out.push({ type: 'family', key, name: members[0].series ?? members[0].modelName, first: members[0], members, open: !!open[key] });
			if (open[key]) for (const r of members) out.push({ type: 'model', r, sub: true });
		}
		return out;
	});
	const families = $derived(rows.filter((r) => r.type === 'family').map((r) => (r as { key: string }).key));
	const allOpen = $derived(families.length > 0 && families.every((k) => open[k]));

	/** A family's offers at one column, and the surest level among them. */
	function familyAt(c: Col, members: ServiceOffer[]) {
		const offers = members.map((m) => at(c, m.model)).filter((o): o is ServiceOffer => !!o);
		const best = offers.reduce<OfferLevel | null>((b, o) => (!b || RANK[level(o)] > RANK[b] ? level(o) : b), null);
		return { offers, best };
	}
	/** A family's prices at one column in a few characters: one price, the lowest of one unit, or how many. */
	function familyPrice(offers: ServiceOffer[]) {
		const ps = offers.filter((o) => level(o) !== 'removed' && o.meta.price).map((o) => o.meta.price!);
		if (!ps.length) return null;
		const unit = (p: (typeof ps)[number]) => `${p.currency}/${p.per}`;
		if (ps.every((p) => unit(p) === unit(ps[0]))) {
			const low = ps.reduce((a, b) => (b.amount < a.amount ? b : a));
			return (ps.some((p) => p.amount !== low.amount) ? 'from ' : '') + priceShort(low);
		}
		return `${ps.length} prices`;
	}
	const names = (offers: ServiceOffer[]) => offers.map((o) => o.modelName).join(', ');
	const toggleAll = () => (open = allOpen ? {} : Object.fromEntries(families.map((k) => [k, true])));
</script>

{#snippet cellFor(c: Col, r: ServiceOffer)}
	{@const o = at(c, r.model)}
	{@const l = o && level(o)}
	{#if !o || !l}<span class="lv none">·</span>
	{:else if view === 'prices' && l !== 'removed'}{#if o.meta.price}<Tip text={[o.meta.name, priceText(o.meta.price), o.meta.price.note, l === 'advertised' ? 'Advertised, not matched exactly' : ''].filter(Boolean).join(' · ')}
				><span class="pr mono" class:adv={l === 'advertised'}>{priceShort(o.meta.price)}</span></Tip
			>{:else if free(c)}<Tip text="Free software: runs on your own machine"><span class="pr free">free</span></Tip
			>{:else}<Tip text="Offered; no price recorded"><span class="lv none">—</span></Tip>{/if}
	{:else}<Tip
			text={[OFFER_LEVEL[l].label, c.svc ? o.meta.name : `offered by ${r.vendorName}`, o.meta.note ?? (l === 'tested' ? `Music Intelligence’s ${o.testedBy.join(', ')}` : OFFER_LEVEL[l].tip)]
				.filter(Boolean)
				.join(' · ')}><span class="lv {l}">{MARK[l]}</span></Tip
		>{/if}
{/snippet}

{#snippet familyCell(c: Col, members: ServiceOffer[])}
	{@const f = familyAt(c, members)}
	{#if !f.best}<span class="lv none">·</span>
	{:else if view === 'prices'}{@const p = familyPrice(f.offers)}{#if p}<Tip text="{f.offers.length} of {members.length}: {names(f.offers)}"><span class="pr mono">{p}</span></Tip
			>{:else if free(c)}<span class="pr free">free</span>{:else}<span class="lv none">—</span>{/if}
	{:else}<Tip text="{f.offers.length} of {members.length} · {names(f.offers)}"
			><span class="lv {f.best}">{MARK[f.best]}</span>{#if f.offers.length < members.length}<span class="frac mono">{f.offers.length}/{members.length}</span>{/if}</Tip
		>{/if}
{/snippet}

<div class="grid-head">
	<div class="controls">
		{#if prices}
			<div class="seg" role="group" aria-label="The grid shows">
				<button type="button" aria-pressed={view === 'offers'} onclick={() => (view = 'offers')}>Who offers what</button>
				<button type="button" aria-pressed={view === 'prices'} onclick={() => (view = 'prices')}>Prices</button>
			</div>
		{/if}
		<Switch bind:checked={grouped} label="Group by family" />
		{#if grouped && families.length}<button type="button" class="linkish" onclick={toggleAll}>{allOpen ? 'Fold all' : 'Open all'}</button>{/if}
	</div>
	<p class="muted small count mono">{rows.filter((r) => r.type !== 'model' || !r.sub).length} rows · {columns.length} columns</p>
</div>
{#if view === 'offers'}
	<p class="muted legend">
		{note}
		{#each ['tested', 'documented', 'advertised', 'removed'] as const as l (l)}<Tip text={OFFER_LEVEL[l].tip}><span class="key"><span class="lv {l}">{MARK[l]}</span> {OFFER_LEVEL[l].label.toLowerCase()}</span></Tip
			>{' '}{/each}<span class="key"><span class="lv none">·</span> not listed (not known)</span>{#if grouped}<span class="key"
				><span class="frac mono">1/3</span> only some of the family</span
			>{/if}
	</p>
{:else}
	<p class="muted legend">
		Each service’s price for one unit, as it states it. <span class="mono">gen</span> is one generation (one request’s result), <span class="mono">min</span> and
		<span class="mono">s</span> are per minute or second of output, ≈ is an estimate. Credits are the service’s own, so see its page for what they cost. Units differ: compare with care.
		<span class="mono">—</span> means offered without a recorded price; models with no price anywhere are left out. Hover a price for its conditions.
	</p>
{/if}

<div class="scroll" onmouseleave={() => (hc = -1)} role="presentation">
	<table class="grid" class:prices={view === 'prices'}>
		<thead>
			<tr>
				<th scope="col" class="m corner">Model</th>
				{#each columns as c, i (c.id)}
					<th scope="col" class:hc={hc === i} onmouseenter={() => (hc = i)}>
						{#if c.svc}<a class="colh" href={serviceHref(c.svc)}><span class="vt">{c.name}</span><MakerLogo logo={c.logo} name={c.name} size={18} /></a>
						{:else}<span class="colh own"><span class="vt">{c.name}</span></span>{/if}
					</th>
				{/each}
			</tr>
		</thead>
		<tbody>
			{#each rows as row (row.type === 'family' ? 'f:' + row.key : 'm:' + row.r.model)}
				{#if row.type === 'family'}
					<tr class="fam" class:opened={row.open}>
						<th scope="row" class="m">
							<button type="button" class="famb" aria-expanded={row.open} onclick={() => (open[row.key] = !open[row.key])}
								><span class="caret" aria-hidden="true">▸</span><MakerLogo logo={row.first.logo} name={row.first.vendorName} size={16} /><span>{row.name}</span><span class="n mono"
									>{row.members.length}</span
								></button
							>
						</th>
						{#each columns as c, i (c.id)}<td class:hc={hc === i} onmouseenter={() => (hc = i)}>{@render familyCell(c, row.members)}</td>{/each}
					</tr>
				{:else}
					<tr class:sub={row.sub}>
						<th scope="row" class="m"><a href="/models/{row.r.model}">{#if !row.sub}<MakerLogo logo={row.r.logo} name={row.r.vendorName} size={16} />{/if}{row.r.modelName}</a></th>
						{#each columns as c, i (c.id)}<td class:hc={hc === i} onmouseenter={() => (hc = i)}>{@render cellFor(c, row.r)}</td>{/each}
					</tr>
				{/if}
			{:else}
				<tr><td class="empty muted" colspan={columns.length + 1}>Nothing to show.</td></tr>
			{/each}
		</tbody>
	</table>
</div>

<style>
	.grid-head {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 10px 20px;
		margin-top: 14px;
	}
	.controls {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 10px 18px;
	}
	.count {
		margin: 0;
	}
	.seg {
		display: inline-flex;
		border: 1px solid var(--line-strong);
		border-radius: 999px;
		overflow: hidden;
	}
	.seg button {
		padding: 5px 12px;
		border: 0;
		background: none;
		color: var(--ink-2);
		font: inherit;
		font-size: 0.86rem;
		cursor: pointer;
	}
	.seg button[aria-pressed='true'] {
		background: var(--ink);
		color: var(--bg);
	}
	.linkish {
		border: 0;
		background: none;
		padding: 0;
		color: var(--ink-2);
		font: inherit;
		font-size: 0.86rem;
		text-decoration: underline;
		text-underline-offset: 3px;
		cursor: pointer;
	}
	.legend {
		margin: 10px 0 0;
	}
	.key {
		white-space: nowrap;
		margin-right: 8px;
	}
	/* The grid scrolls in its own box, so its header row and model column can stay in view. */
	.scroll {
		overflow: auto;
		max-height: calc(100vh - 140px);
		min-height: 240px;
		margin-top: 14px;
		border-top: 1px solid var(--line);
		border-radius: 0;
		overscroll-behavior: contain;
	}
	.grid {
		border-collapse: separate;
		border-spacing: 0;
		width: 100%;
		font-size: 0.86rem;
	}
	.grid th,
	.grid td {
		padding: 5px 6px;
		border-bottom: 1px solid var(--line);
		text-align: center;
		white-space: nowrap;
		background: var(--surface, var(--bg));
		font-family: inherit;
		text-transform: none;
		letter-spacing: normal;
	}
	.grid thead th {
		position: sticky;
		top: 0;
		z-index: 2;
		font-weight: 500;
		font-size: 0.8rem;
		color: var(--ink-2);
		vertical-align: bottom;
		border-bottom: 1px solid var(--line-strong);
	}
	.grid .m {
		position: sticky;
		left: 0;
		z-index: 1;
		text-align: left;
		padding: 5px 12px 5px 10px;
		border-right: 1px solid var(--line);
		max-width: 240px;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.grid thead .corner {
		z-index: 3;
		vertical-align: bottom;
	}
	.grid tbody th {
		font-size: 0.86rem;
		font-weight: 400;
		color: var(--ink);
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
	.grid thead .colh {
		flex-direction: column;
		gap: 6px;
	}
	.colh.own {
		color: var(--ink-2);
	}
	.vt {
		writing-mode: vertical-rl;
		transform: rotate(180deg);
		max-height: 140px;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.grid tbody tr:last-child > * {
		border-bottom: 0;
	}
	.grid tbody tr:hover > *,
	.grid .hc {
		background: color-mix(in srgb, var(--ink) 5%, var(--surface, var(--bg)));
	}
	.grid tbody tr:hover > .hc {
		background: color-mix(in srgb, var(--ink) 10%, var(--surface, var(--bg)));
	}
	.fam > * {
		background: color-mix(in srgb, var(--ink) 2.5%, var(--surface, var(--bg)));
	}
	.famb {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 0;
		border: 0;
		background: none;
		color: var(--ink);
		font: inherit;
		font-weight: 500;
		cursor: pointer;
	}
	.famb .n {
		font-size: 0.72rem;
		color: var(--muted);
		font-weight: 400;
	}
	.caret {
		display: inline-block;
		width: 10px;
		color: var(--muted);
		transition: transform 0.12s;
	}
	.opened .caret {
		transform: rotate(90deg);
	}
	.sub th.m {
		padding-left: 38px;
		color: var(--ink-2);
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
	.frac {
		margin-left: 2px;
		font-size: 0.66rem;
		color: var(--muted);
		vertical-align: super;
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
	.empty {
		padding: 24px;
	}
</style>
