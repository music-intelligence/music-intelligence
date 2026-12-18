<script lang="ts">
	import Seo from '#lib/components/Seo.svelte';
	import DirectoryHead from '#lib/components/DirectoryHead.svelte';
	// The catalog: models, apps, plugins and libraries, chosen by what they do
	// (the benchmark's families), then narrowed by kind, status and weights.
	// The choice lives in the address, so a view can be shared.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { AREA_LABEL, STATUS_LABEL, seriesHref, type Area, type CatalogEntry, type CatalogKind, type CatalogStatus, type Family } from '#lib/api.ts';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import Checkbox from '#lib/components/ui/Checkbox.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import SearchIcon from '~icons/iconoir/search';
	import { GITHUB_URL } from '#lib/components/Seo.svelte';
	import { ToggleGroup } from '@ark-ui/svelte/toggle-group';

	let { data } = $props();

	const families = $derived<Family[]>(data.families);
	const byCode = $derived(new Map(families.map((f) => [f.code, f])));

	const KINDS: Record<CatalogKind, string> = { model: 'Model', library: 'Library' };
	const STATUS: Record<CatalogStatus, string> = STATUS_LABEL;
	/** Entries picked for the compare page, up to four. */
	let picked = $state<string[]>([]);
	const pick = (id: string) => (picked = picked.includes(id) ? picked.filter((x) => x !== id) : picked.length < 4 ? [...picked, id] : picked);
	const nameOf = (id: string) => data.entries.find((e) => e.id === id)?.name ?? id;
	const WEIGHTS = { open: 'Open weights', closed: 'Closed' } as const;
	/** Licence filters: what you may do, as its licence or terms say (allowed, or with conditions). */
	const allows = (e: CatalogEntry, use: string) => {
		const t = e.meta.terms?.uses.find((u) => u.id === use);
		if (t) return t.answer === 'yes' || t.answer === 'conditions';
		return use === 'outputs-commercial' && (e.meta.rights?.commercial === 'yes' || e.meta.rights?.commercial === 'paid-plans');
	};
	const USES = { 'outputs-commercial': 'Outputs for commercial use', business: 'Self-host in a business' } as const;

	const q = $derived(page.url.searchParams);
	const type = $derived(families.find((f) => f.slug === q.get('type')) ?? null);
	const kind = $derived(q.get('kind') as CatalogKind | null);
	const status = $derived(q.get('status') as CatalogStatus | null);
	const weights = $derived(q.get('weights') as 'open' | 'closed' | null);
	const use = $derived(q.get('use') as keyof typeof USES | null);
	/** A model family (Suno v6, YuE2…), chosen from an entry's family tag. */
	const series = $derived(q.get('series'));

	function set(key: string, value: string | null) {
		const u = new URL(page.url.href);
		if (value === null || u.searchParams.get(key) === value) u.searchParams.delete(key);
		else u.searchParams.set(key, value);
		goto(u, { replace: true, reset: false });
	}

	const inType = $derived(
		data.entries.filter((e) => (!type || e.capabilities.includes(type.code)) && (!series || e.meta.series === series))
	);
	const passes = (e: CatalogEntry, skip?: string) =>
		(skip === 'kind' || !kind || e.kind === kind) &&
		(skip === 'status' || !status || e.status === status) &&
		(skip === 'weights' || !weights || e.weights === weights) &&
		(skip === 'use' || !use || allows(e, use));
	/** Typed into the search box: names, makers and families, ignoring case and punctuation. */
	let query = $state('');
	const fold = (t: string) => t.toLowerCase().replace(/[^a-z0-9]+/g, ' ').trim();
	const matches = (e: CatalogEntry) => {
		const words = fold(query).split(' ').filter(Boolean);
		if (!words.length) return true;
		const hay = fold(`${e.name} ${e.vendorName} ${e.meta.series ?? ''}`);
		return words.every((w) => hay.includes(w));
	};
	const shown = $derived(inType.filter((e) => passes(e) && matches(e)));
	/** A dropdown's options: Any, then each value with how many it would show. */
	const opts = (labels: Record<string, string>, n: (k: string) => number) => [
		{ value: 'any', label: 'Any' },
		...Object.entries(labels).map(([k, label]) => ({ value: k, label: `${label} · ${n(k)}` }))
	];
	/** How many each chip would show, given the other filters. */
	const count = (key: 'kind' | 'status' | 'weights', value: string) =>
		inType.filter((e) => passes(e, key) && e[key] === value).length;
	const perType = (code: string) => data.entries.filter((e) => e.capabilities.includes(code)).length;
	const useCount = (k: string) => inType.filter((e) => passes(e, 'use') && allows(e, k)).length;
	const filtered = $derived(!!(kind || status || weights || use || series));

	const AREAS: Area[] = ['create', 'manipulate', 'understand', 'interact'];
	const makers = $derived(new Set(data.entries.map((e) => e.vendor)).size);
	const openCount = $derived(data.entries.filter((e) => e.weights === 'open').length);
	const ratedCount = $derived(data.entries.filter((e) => Object.keys(e.ratings).length).length);
	/** The side column: the newest releases, and what is announced next. */
	const latest = $derived(
		data.entries
			.filter((e) => e.status !== 'announced' && e.meta.released)
			.sort((a, b) => b.meta.released!.localeCompare(a.meta.released!))
			.slice(0, 4)
	);
	const next = $derived(
		data.entries
			.filter((e) => e.status === 'announced')
			.sort((a, b) => String(a.meta.expected ?? '9999').localeCompare(String(b.meta.expected ?? '9999')))
			.slice(0, 3)
	);
	/** "2026-09-04" → "4 Sep 2026". */
	const day = (d: string) => {
		const [y, m, dd] = d.split('-');
		return m && /^\d+$/.test(m) ? `${dd ? +dd + ' ' : ''}${MONTHS[+m - 1]} ${y}` : d;
	};
	const inArea = (a: Area) => families.filter((f) => f.area === a);
	const upcoming = $derived(shown.filter((e) => e.status === 'announced'));
	const rest = $derived(shown.filter((e) => e.status !== 'announced'));
	const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
	/** "2026-Q4" → "Q4 2026", "2027-03" → "Mar 2027", "2027" → "2027". */
	const expected = (x?: string) => {
		if (!x) return null;
		const [y, p] = x.split('-');
		if (!p) return y;
		return /^\d+$/.test(p) ? `${MONTHS[+p - 1]} ${y}` : `${p} ${y}`;
	};
	// Sorting by a column header; without one, upcoming entries come first.
	// "added" has no column: /models?sort=added lists the newest additions first.
	type SortKey = 'name' | 'kind' | 'weights' | 'date' | 'rating' | 'added';
	const SORTS: SortKey[] = ['name', 'kind', 'weights', 'date', 'rating', 'added'];
	/** Which way a column sorts when first clicked: names A–Z, newest and best first. */
	const FIRST: Record<SortKey, 'asc' | 'desc'> = { name: 'asc', kind: 'asc', weights: 'asc', date: 'desc', rating: 'desc', added: 'desc' };
	const sortKey = $derived(SORTS.find((k) => k === q.get('sort')) ?? null);
	const sortDir = $derived<'asc' | 'desc'>(q.get('dir') === 'asc' || q.get('dir') === 'desc' ? (q.get('dir') as 'asc' | 'desc') : sortKey ? FIRST[sortKey] : 'asc');
	function sortBy(k: SortKey) {
		const u = new URL(page.url.href);
		if (sortKey !== k) {
			u.searchParams.set('sort', k);
			u.searchParams.delete('dir');
		} else if (sortDir === FIRST[k]) u.searchParams.set('dir', FIRST[k] === 'asc' ? 'desc' : 'asc');
		else {
			u.searchParams.delete('sort');
			u.searchParams.delete('dir');
		}
		goto(u, { replace: true, reset: false });
	}
	const SORT_LABEL: Record<string, string> = { '': 'Upcoming, then newest', date: 'Release date', rating: 'Rating', name: 'Name', added: 'Recently added', weights: 'Weights' };
	const setSort = (v: string) => {
		const u = new URL(page.url.href);
		u.searchParams.delete('dir');
		if (v) u.searchParams.set('sort', v);
		else u.searchParams.delete('sort');
		goto(u, { replace: true, reset: false });
	};
	/** The rating shown: in the chosen type, else the best across benchmarks. */
	const ratingOf = (e: CatalogEntry) => {
		if (type) return e.ratings[type.code] ? { code: type.code, ...e.ratings[type.code] } : null;
		let best: { code: string; rating: number; rank: number | null; system: string } | null = null;
		for (const [code, r] of Object.entries(e.ratings)) if (!best || r.rating > best.rating) best = { code, ...r };
		return best;
	};
	const WEIGHT_ORDER: Record<string, number> = { open: 0, closed: 1, announced: 2, pending: 3 };
	/** A comparable date: the release day, or the end of the expected period. */
	const when = (e: CatalogEntry): string | null => {
		if (e.status === 'announced') {
			const x = e.meta.expected;
			if (!x) return null;
			const [y, p] = x.split('-');
			if (!p) return `${y}-12-31`;
			if (/^\d+$/.test(p)) return `${y}-${p}-28`;
			const end = { Q1: '03', Q2: '06', Q3: '09', Q4: '12', H1: '06', H2: '12' }[p] ?? '12';
			return `${y}-${end}-28`;
		}
		return e.meta.released ?? null;
	};
	const sortValue = (e: CatalogEntry, k: SortKey): string | number | null =>
		k === 'name' ? e.name.toLowerCase() : k === 'kind' ? (KINDS[e.kind] ?? e.kind) : k === 'weights' ? (WEIGHT_ORDER[e.weights] ?? 9) : k === 'date' ? when(e) : k === 'added' ? (e.meta.added ?? null) : (ratingOf(e)?.rating ?? null);
	const sorted = $derived.by(() => {
		if (!sortKey) return shown;
		const k = sortKey;
		const sign = sortDir === 'asc' ? 1 : -1;
		return [...shown].sort((a, b) => {
			const x = sortValue(a, k);
			const y = sortValue(b, k);
			if (x === null || y === null) return x === y ? 0 : x === null ? 1 : -1; // empty last, either way
			return (x < y ? -1 : x > y ? 1 : 0) * sign || a.name.localeCompare(b.name);
		});
	});
	/** Without a chosen order: announced first, then one group per release year. */
	const groups = $derived.by(() => {
		if (sortKey) return [{ label: '', rows: sorted }];
		const out: { label: string; rows: CatalogEntry[] }[] = [];
		if (upcoming.length) out.push({ label: 'Announced', rows: [...upcoming].sort((a, b) => (when(a) ?? '9').localeCompare(when(b) ?? '9')) });
		const by = new Map<string, CatalogEntry[]>();
		for (const e of [...rest].sort((a, b) => (b.meta.released ?? '').localeCompare(a.meta.released ?? '') || a.name.localeCompare(b.name))) {
			const k = e.meta.released?.slice(0, 4) ?? 'Undated';
			by.set(k, [...(by.get(k) ?? []), e]);
		}
		for (const [label, rows] of by) out.push({ label, rows });
		return out;
	});
	/** Each benchmark's rating range across the catalog, for the small scale beside a rating. */
	const ranges = $derived.by(() => {
		const r = new Map<string, { lo: number; hi: number }>();
		for (const e of data.entries)
			for (const [code, x] of Object.entries(e.ratings)) {
				const c = r.get(code) ?? { lo: x.rating, hi: x.rating };
				r.set(code, { lo: Math.min(c.lo, x.rating), hi: Math.max(c.hi, x.rating) });
			}
		return r;
	});
	const at = (code: string, v: number) => {
		const r = ranges.get(code);
		return r && r.hi > r.lo ? ((v - r.lo) / (r.hi - r.lo)) * 100 : 50;
	};
	const shortDate = (e: CatalogEntry) =>
		e.status === 'announced' ? (expected(e.meta.expected ? String(e.meta.expected) : undefined) ?? 'Date not given') : e.meta.released ? day(e.meta.released) : '–';
</script>

<Seo
	title={type ? `${type.title} · Music AI models` : 'Music AI models'}
	description="Every model and library in music AI, released or announced: {data.entries?.length ?? ''} entries grouped into families, with open-weight status and blind benchmark ratings."
	path={type ? `/models?type=${type.slug}` : '/models'}
/>

<div class="wrap d-page">
	<DirectoryHead
		on="models"
		title="Models"
		stats={[
			{ value: data.entries.length, label: 'models and tools' },
			{ value: makers, label: 'makers' },
			{ value: openCount, label: 'with open weights' },
			{ value: ratedCount, label: 'rated by ear' }
		]}
	>
		{#snippet lede()}Every model for making, editing and understanding music, released or announced. To use one, see <a href="/providers">Providers</a> and <a href="/apps">Apps</a>.{/snippet}
		{#snippet aside()}
			<p class="tag">Latest releases</p>
			<ul class="d-bars">
				{#each latest as e (e.id)}
					{@const r = ratingOf(e)}
					<li>
						<a href="/models/{e.id}"><MakerLogo logo={e.logo} name={e.vendorName} size={22} /><span>{e.name}</span></a>
						<span class="v">{#if r}{Math.round(r.rating)} · {/if}{day(e.meta.released!)}</span>
					</li>
				{/each}
			</ul>
			{#if next.length}
				<p class="tag">Announced</p>
				<ul class="d-bars">
					{#each next as e (e.id)}
						<li>
							<a href="/models/{e.id}"><MakerLogo logo={e.logo} name={e.vendorName} size={22} /><span>{e.name}</span></a>
							<span class="v">{expected(e.meta.expected ? String(e.meta.expected) : undefined) ?? 'Date not given'}</span>
						</li>
					{/each}
				</ul>
			{/if}
		{/snippet}
	</DirectoryHead>

	<section class="d-sec" id="browse">
		<header class="d-head">
			<p class="n">01</p>
			<h2>{type ? type.title : 'All models'}{#if series}<span class="muted"> · {series} family</span>{/if}</h2>
			<p class="aside"><b>{shown.length}</b> of {data.entries.length}</p>
		</header>

		<!-- What it does: every benchmark by area, as words, the code in its area's colour. -->
		<ToggleGroup.Root class="d-filter does" value={[type?.slug ?? 'all']} onValueChange={(d) => d.value[0] && set('type', d.value[0] === 'all' ? null : d.value[0])} aria-label="What it does">
			<ToggleGroup.Item value="all">Everything<span class="n">{data.entries.length}</span></ToggleGroup.Item>
			{#each AREAS as a (a)}
				<span class="alab tone-{a}" aria-hidden="true">{AREA_LABEL[a]}</span>
				{#each inArea(a) as f (f.code)}
					{@const n = perType(f.code)}
					<ToggleGroup.Item value={f.slug} class="tone-{f.area}" disabled={!n}><span class="code">{f.code}</span>{f.title}<span class="n">{n}</span></ToggleGroup.Item>
				{/each}
			{/each}
		</ToggleGroup.Root>
		{#if type}<p class="d-note summary">{type.summary}</p>{/if}

		<div class="narrow">
			<label class="search">
				<SearchIcon aria-hidden="true" />
				<input type="text" bind:value={query} placeholder="Search {inType.length} by name, maker or family" aria-label="Search models" />
			</label>
			<div class="selects d-quiet">
				<Select label="Kind" value={kind ?? 'any'} options={opts(KINDS, (k) => count('kind', k))} onchange={(v) => set('kind', v === 'any' ? null : v)} />
				<Select label="Status" value={status ?? 'any'} options={opts(STATUS, (k) => count('status', k))} onchange={(v) => set('status', v === 'any' ? null : v)} />
				<Select label="Weights" value={weights ?? 'any'} options={opts(WEIGHTS, (k) => count('weights', k))} onchange={(v) => set('weights', v === 'any' ? null : v)} />
				<Select label="Licence allows" value={use ?? 'any'} options={opts(USES, useCount)} onchange={(v) => set('use', v === 'any' ? null : v)} />
				<Select label="Order" value={sortKey ?? ''} options={Object.entries(SORT_LABEL).map(([value, label]) => ({ value, label }))} onchange={setSort} />
			</div>
			{#if filtered || query}
				<button
					class="clear"
					onclick={() => {
						const u = new URL(page.url.href);
						for (const k of ['kind', 'status', 'weights', 'use', 'series']) u.searchParams.delete(k);
						query = '';
						goto(u, { replace: true, reset: false });
					}}>Clear filters</button
				>
			{/if}
		</div>
		{#if series}
			<p class="d-note">Only the {series} family. <a href={seriesHref(series)}>About the family →</a> · <button class="inline" onclick={() => set('series', null)}>Show every family</button></p>
		{/if}

		{#if shown.length}
			<div class="cols" aria-hidden="true">
				<span>Model</span><span>Does</span><span>Weights</span><span>{sortKey === 'added' ? 'Added' : 'Released'}</span><span class="r">{type ? `Rating in ${type.code}` : 'Best rating'}</span>
			</div>
			{#each groups as g, gi (g.label || gi)}
				{#if g.rows.length}
					{#if g.label}<h3 class="year"><span>{g.label}</span><span class="cnt">{g.rows.length}</span></h3>{/if}
					<ul class="d-rows cat">
						{#each g.rows as e (e.id)}
							{@const r = ratingOf(e)}
							{@const rf = r ? byCode.get(r.code) : undefined}
							<li class:dim={e.status === 'discontinued'} class:picked={picked.includes(e.id)}>
								<span class="pick">
									<Checkbox
										checked={picked.includes(e.id)}
										disabled={!picked.includes(e.id) && picked.length >= 4}
										label="Compare {e.name}"
										hideLabel
										title={picked.includes(e.id) ? 'Remove from comparison' : picked.length >= 4 ? 'Up to 4 can be compared' : 'Add to comparison'}
										onchange={() => pick(e.id)}
									/>
								</span>
								<span class="who">
									<MakerLogo logo={e.logo} name={e.vendorName} size={32} />
									<span class="wt">
										<a class="d-row-link nm" href="/models/{e.id}">{e.name}</a>
										<span class="sub">
											<a href="/vendors/{e.vendor}">{e.vendorName}</a>{#if e.meta.series}{' · '}<button class="fam" class:here={series === e.meta.series} onclick={() => set('series', e.meta.series!)} title="Show only the {e.meta.series} family">{e.meta.series} family</button>{/if}{#if e.kind !== 'model'}{' · '}{KINDS[e.kind]}{/if}
										</span>
									</span>
								</span>
								<span class="does-cell">
									{#each e.capabilities as c (c)}
										{@const f = byCode.get(c)}
										{#if f}<button class="cap tone-{f.area}" class:here={type?.code === c} title={f.title} onclick={() => set('type', f.slug)}>{c}</button>{/if}
									{/each}
								</span>
								<span class="wcell w-{e.weights}">{e.weights === 'open' ? (e.status === 'announced' ? 'Open, planned' : 'Open') : e.weights === 'closed' ? 'Closed' : e.weights === 'announced' ? 'Not out yet' : 'Not stated'}</span>
								<span class="date">
									{sortKey === 'added' && e.meta.added ? day(e.meta.added.slice(0, 10)) : shortDate(e)}
									{#if e.status !== 'available' && e.status !== 'announced'}<span class="d-flag">{STATUS[e.status] ?? e.status}</span>{/if}
								</span>
								<span class="rate tone-{rf?.area ?? 'create'}">
									{#if r}
										<a class="rv" href="/benchmarks/{rf?.slug}#ranking" title="{rf?.title}{r.rank ? `: rank ${r.rank}` : ''}">
											<span class="rn">{Math.round(r.rating)}</span>
											<span class="rk">{!type ? r.code : ''}{r.rank ? ` #${r.rank}` : ''}</span>
										</a>
										<span class="track" aria-hidden="true"><i style:left="{at(r.code, r.rating)}%"></i></span>
									{:else}<span class="none">–</span>{/if}
								</span>
							</li>
						{/each}
					</ul>
				{/if}
			{/each}
		{:else}
			<div class="nothing">
				<p>{#if filtered || query}Nothing matches these filters{type ? ` in ${type.title}` : ''}.{:else}Nothing listed in {type?.title ?? 'the catalog'} yet.{/if}</p>
				<p class="d-note">Know something that belongs here? <a href="{GITHUB_URL}/issues/new?title={encodeURIComponent('Missing from the catalog: ')}" rel="external">Tell us on GitHub</a>, with a source.</p>
			</div>
		{/if}
	</section>

	<p class="d-correct">
		Every entry comes with its sources, and each page keeps the history of its changes (<a href="/api/data/catalog.json">all as JSON</a>). Tick up to four to compare them side by side.
	</p>

	{#if picked.length}
		<div class="comparebar" role="region" aria-label="Comparison">
			<span class="cmp-names">{#each picked as id, i (id)}{i ? ' · ' : ''}<button class="inline" onclick={() => pick(id)} title="Remove {nameOf(id)}">{nameOf(id)} ×</button>{/each}</span>
			<span class="cmp-actions">
				<button class="inline" onclick={() => (picked = [])}>Clear</button>
				<a class="btn btn-sm btn-primary" href="/compare?m={picked.join(',')}" aria-disabled={picked.length < 2}>{picked.length < 2 ? 'Pick one more' : `Compare ${picked.length}`}</a>
			</span>
		</div>
	{/if}
</div>

<style>
	.muted {
		color: var(--muted);
	}
	.d-head h2 .muted {
		font-weight: 500;
	}

	/* ── What it does ── */
	:global(.d-filter.does) {
		gap: 4px 18px;
	}
	.alab {
		margin-left: 10px;
		padding-left: 18px;
		border-left: 1px solid var(--line);
		font-family: var(--font-mono);
		font-size: 0.64rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--c);
	}
	:global(.d-filter.does .code) {
		margin-right: 6px;
		font-family: var(--font-mono);
		font-size: 0.7rem;
		font-weight: 600;
		color: var(--c);
	}
	.summary {
		margin-top: 14px;
	}

	/* ── Search, narrowing and order: one quiet line ── */
	.narrow {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 12px 20px;
		margin-top: 28px;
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
	.selects :global([data-scope='select'][data-part='root']) {
		width: auto;
		min-width: 120px;
	}
	.clear,
	.inline {
		padding: 0;
		border: 0;
		background: none;
		color: var(--signal-ink);
		font: inherit;
		font-size: 0.88rem;
		cursor: pointer;
	}
	.clear:hover,
	.inline:hover {
		text-decoration: underline;
	}
	.clear {
		align-self: center;
	}

	/* ── The list ── */
	.cols,
	.cat > li {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 132px 130px 104px 150px;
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
	.cols .r {
		text-align: right;
	}
	.year {
		display: flex;
		align-items: baseline;
		gap: 10px;
		margin: 26px 0 0;
		padding: 0 0 8px;
		border-bottom: 1px solid var(--rule);
		font-size: 1.05rem;
		font-weight: 650;
		letter-spacing: -0.01em;
	}
	.year .cnt {
		font-family: var(--font-mono);
		font-size: 0.72rem;
		font-weight: 400;
		color: var(--muted);
	}
	.cat > li {
		padding: 10px 0;
	}
	.cat > li:first-child {
		border-top: 0;
	}
	.cat > li.dim {
		opacity: 0.6;
	}
	.cat > li.picked {
		background: color-mix(in srgb, var(--signal) 7%, transparent);
	}
	/* The compare checkbox floats just left of the row, in the page margin, shown on hover
	   or once ticked, so the list lines up like every other one. */
	.pick {
		position: absolute;
		z-index: 2;
		top: 50%;
		/* The control (16 px) sits 10 px before the row, centred in the page's 32 px margin, clear of the sidebar's edge. */
		left: -26px;
		display: flex;
		padding: 8px 10px 8px 0; /* bridges the gap, so the row stays hovered on the way to it */
		translate: 0 -50%;
		opacity: 0;
		transition: opacity 0.12s;
	}
	.cat > li:hover .pick,
	.cat > li.picked .pick,
	.pick:focus-within {
		opacity: 1;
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
	.cat > li:hover .nm {
		color: var(--signal-ink);
	}
	.sub {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 0.8rem;
		color: var(--muted);
	}
	.sub a,
	.fam {
		position: relative;
		z-index: 2;
		color: inherit;
		text-decoration: none;
	}
	.fam {
		padding: 0;
		border: 0;
		background: none;
		font: inherit;
		cursor: pointer;
	}
	.sub a:hover,
	.fam:hover,
	.fam.here {
		color: var(--signal-ink);
	}
	.does-cell {
		display: flex;
		flex-wrap: wrap;
		gap: 2px 10px;
	}
	.cap {
		position: relative;
		z-index: 2;
		padding: 0;
		border: 0;
		background: none;
		font-family: var(--font-mono);
		font-size: 0.74rem;
		font-weight: 600;
		color: var(--c);
		cursor: pointer;
		opacity: 0.85;
	}
	.cap:hover,
	.cap.here {
		opacity: 1;
		text-decoration: underline;
	}
	.wcell {
		font-size: 0.86rem;
		color: var(--muted);
	}
	.wcell.w-open {
		color: var(--ok);
	}
	.wcell.w-open::before {
		content: '↓ ';
	}
	.date {
		display: flex;
		flex-direction: column;
		font-size: 0.86rem;
		color: var(--ink-2);
		white-space: nowrap;
	}
	/* A rating, and where it sits between its benchmark's lowest and highest. */
	.rate {
		display: grid;
		justify-items: end;
		gap: 5px;
	}
	.rv {
		position: relative;
		z-index: 2;
		display: flex;
		align-items: baseline;
		gap: 6px;
		color: var(--ink);
		text-decoration: none;
	}
	.rn {
		font-size: 1.05rem;
		font-weight: 650;
		font-variant-numeric: tabular-nums;
	}
	.rv:hover .rn {
		color: var(--c);
	}
	.rk {
		font-family: var(--font-mono);
		font-size: 0.7rem;
		color: var(--muted);
	}
	.track {
		position: relative;
		width: 100%;
		max-width: 110px;
		height: 2px;
		background: var(--line);
	}
	.track i {
		position: absolute;
		top: 50%;
		width: 7px;
		height: 7px;
		margin: -3.5px 0 0 -3.5px;
		border-radius: 50%;
		background: var(--c);
	}
	.none {
		color: var(--muted);
	}
	.nothing {
		padding: 40px 0;
		border-top: 1px solid var(--line);
		margin-top: 24px;
	}

	.comparebar {
		position: sticky;
		bottom: 0;
		z-index: 5;
		margin-top: 16px;
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		flex-wrap: wrap;
		padding: 12px 0 calc(12px + env(safe-area-inset-bottom));
		background: var(--bg);
		border-top: 1px solid var(--rule);
	}
	.comparebar a[aria-disabled='true'] {
		pointer-events: none;
		opacity: 0.6;
	}
	.cmp-names {
		font-size: 0.9rem;
	}
	.cmp-names .inline {
		color: var(--ink);
	}
	.cmp-actions {
		display: flex;
		align-items: center;
		gap: 16px;
	}

	@media (max-width: 1100px) {
		.cols,
		.cat > li {
			grid-template-columns: minmax(0, 1fr) 110px 104px 130px;
		}
		.cols > :nth-child(3),
		.wcell {
			display: none;
		}
	}
	@media (max-width: 720px) {
		.alab {
			display: none;
		}
		.cols {
			display: none;
		}
		.cat > li {
			grid-template-columns: minmax(0, 1fr) auto;
			gap: 4px 12px;
		}
		.pick,
		.does-cell,
		.date {
			display: none;
		}
		.selects {
			width: 100%;
		}
	}
</style>
