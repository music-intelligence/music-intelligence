<script lang="ts">
	// Latest directory changes: a changelog for the catalog. Every addition, edit and removal
	// of a maker, model, service, app, device, dataset or paper, newest first, grouped by day, with who made it and
	// its source. Each row opens that entry's own history, where the fields before and after are.
	import Seo from '#lib/components/Seo.svelte';
	import Ago from '#lib/components/Ago.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import { api, catalogPage, isDevice, isLocalService, serviceHref, type CatalogChange, type CatalogChanges } from '#lib/api.ts';
	import { datasetsListed } from '#lib/datasets.ts';
	import { papersListed } from '#lib/papers.ts';
	import { GITHUB_URL } from '#lib/components/Seo.svelte';

	let { data } = $props();

	// Older pages, appended by "Show older"; a new filter starts again from the loaded data.
	let more = $state<CatalogChange[]>([]);
	let next = $state<number | null>(null);
	let loading = $state(false);
	let failed = $state(false);
	$effect.pre(() => {
		void data.items;
		more = [];
		next = data.next;
	});
	const items = $derived([...data.items, ...more]);

	async function older() {
		if (next == null || loading) return;
		loading = true;
		failed = false;
		try {
			const page = await api<CatalogChanges>(`/catalog/history?before=${next}${data.kind ? `&kind=${data.kind}` : ''}`);
			more = [...more, ...page.items];
			next = page.next;
		} catch {
			failed = true;
		} finally {
			loading = false;
		}
	}

	const FILTERS = $derived([
		{ kind: null, label: 'All' },
		{ kind: 'model', label: 'Models' },
		{ kind: 'service', label: 'Services, apps & hardware' },
		...(datasetsListed(data.counts?.datasets) ? [{ kind: 'dataset', label: 'Datasets' }] : []),
		...(papersListed(data.counts?.papers) ? [{ kind: 'paper', label: 'Papers' }] : []),
		{ kind: 'vendor', label: 'Makers' }
	]);
	const ACTION = { create: 'Added', update: 'Changed', delete: 'Removed', import: 'Moved' } as const;

	const place = (c: CatalogChange) => (!c.kinds ? 'Service' : isDevice({ kinds: c.kinds }) ? 'Hardware' : isLocalService({ kinds: c.kinds }) ? 'App' : 'Service');
	const what = (c: CatalogChange) => (c.kind === 'model' ? 'Model' : c.kind === 'vendor' ? 'Maker' : c.kind === 'dataset' ? 'Dataset' : c.kind === 'paper' ? 'Paper' : place(c));
	const href = (c: CatalogChange) =>
		c.action === 'delete' ? null : c.kind === 'service' && c.kinds ? serviceHref({ id: c.itemId, kinds: c.kinds }) : catalogPage(c.kind, c.itemId);
	const who = (c: CatalogChange) => c.byName || c.by || 'an editor';
	const host = (src: string) => {
		try {
			return new URL(src).hostname.replace(/^www\./, '');
		} catch {
			return src;
		}
	};
	// Plain names for the fields people look at most; the rest show as they are stored.
	const FIELD: Record<string, string> = {
		released: 'release date', description: 'description', name: 'name', logo: 'logo', url: 'website', links: 'links',
		pricing: 'pricing', offers: 'models offered', terms: 'licence', features: 'features', specs: 'specs', status: 'status',
		access: 'access', capabilities: 'capabilities', relations: 'related models', screenshots: 'pictures', videos: 'videos', device: 'device facts', platforms: 'platforms',
		weights: 'weights', verified: 'checked date', training: 'training data', music_source: 'source of the music', used_for: 'what it is used for',
		made_from: 'what it is made from', publisher: 'publisher', size: 'size', contents: 'contents', licence: 'licence', authors: 'authors', labs: 'labs', topics: 'topics', summary: 'summary', finding: 'main finding',
		published: 'publication date', venue: 'venue', models: 'models it is about', datasets: 'datasets it is about', vendors: 'makers it is about'
	};
	const fields = (c: CatalogChange) => c.changed.filter((k) => k !== 'verified' || c.changed.length === 1).map((k) => FIELD[k] ?? k);

	// Grouped by day (UTC), like the changelog.
	const dayKey = (iso: string) => iso.slice(0, 10);
	const dayLabel = (key: string) => {
		const today = new Date().toISOString().slice(0, 10);
		const yesterday = new Date(Date.now() - 86_400_000).toISOString().slice(0, 10);
		if (key === today) return 'Today';
		if (key === yesterday) return 'Yesterday';
		return new Date(key + 'T12:00:00Z').toLocaleDateString('en-GB', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' });
	};
	const days = $derived.by(() => {
		const out: { key: string; items: CatalogChange[] }[] = [];
		for (const c of items) {
			const k = dayKey(c.at);
			if (out.at(-1)?.key === k) out.at(-1)!.items.push(c);
			else out.push({ key: k, items: [c] });
		}
		return out;
	});
</script>

<Seo
	title="Latest directory changes"
	description="Every change to the Music Intelligence directory of AI music models, makers, services and apps, newest first: what changed, who changed it and the source it came from."
/>

<div class="wrap d-page">
	<header class="head">
		<p class="d-kicker"><a href="/directory">Directory</a><span>Changes</span></p>
		<h1>Latest directory changes</h1>
		<p class="d-desc">
			Every addition, edit and removal in the directory of <a href="/models">models</a>, <a href="/vendors">makers</a>, <a href="/services">services</a> and
			<a href="/apps">apps</a>, newest first, with who made it and the source it came from. Open a change to see the fields before and after.
		</p>
		<p class="counts mono">
			<span><b>{data.changes.day}</b> today</span><span><b>{data.changes.week}</b> this week</span><span><b>{data.changes.month}</b> in 30 days</span>
		</p>
	</header>

	<nav class="filters" aria-label="Show">
		{#each FILTERS as f (f.label)}
			<a href={f.kind ? `/history?kind=${f.kind}` : '/history'} class:on={data.kind === f.kind} aria-current={data.kind === f.kind ? 'page' : undefined} data-sveltekit-noscroll>{f.label}</a>
		{/each}
		<a class="data" href="/api/data/catalog.json">The whole directory as JSON</a>
	</nav>

	{#if !items.length}
		<p class="empty muted">No changes yet{data.kind ? ' of this kind' : ''}.</p>
	{:else}
		{#each days as d (d.key)}
			<section class="day">
				<h2><span>{dayLabel(d.key)}</span><span class="n mono">{d.items.length}</span></h2>
				<ol>
					{#each d.items as c (c.id)}
						{@const to = href(c)}
						<li class="row">
							<MakerLogo logo={c.logo} name={c.name} size={28} />
							<div class="main">
								<p class="line">
									<span class="act act-{c.action}">{ACTION[c.action]}</span>
									{#if to}<a class="name" href={to}>{c.name}</a>{:else}<span class="name gone">{c.name}</span>{/if}
									<span class="what">{what(c)}</span>
								</p>
								<p class="sub">
									{#if c.action === 'update' && c.changed.length}<span>{fields(c).join(', ')}</span>{/if}
									{#if c.note}<span class="note">{c.note}</span>{/if}
								</p>
								<p class="meta muted">
									by {who(c)}
									{#if /^https?:\/\//.test(c.source)}· source <a href={c.source} target="_blank" rel="noopener noreferrer nofollow">{host(c.source)}</a>{/if}
								</p>
							</div>
							<div class="side">
								<span class="mono muted t"><Ago at={c.at} /></span>
								<a class="hist" href="/history/{c.kind}/{c.itemId}">History</a>
							</div>
						</li>
					{/each}
				</ol>
			</section>
		{/each}
		<div class="foot">
			{#if next != null}
				<button class="btn btn-sm" onclick={older} disabled={loading}>{loading ? 'Loading…' : 'Show older changes'}</button>
				{#if failed}<span class="muted">Couldn't load them. Try again.</span>{/if}
			{:else}
				<p class="muted">That's every change since the directory moved out of git on 16 December 2026. Earlier history is in <a href="{GITHUB_URL}/commits/main/benchmark" rel="external noopener">git</a>.</p>
			{/if}
		</div>
	{/if}
</div>

<style>
	.head h1 {
		margin: 0;
		font-size: clamp(2.4rem, 5vw, 3.8rem);
	}
	.counts {
		display: flex;
		flex-wrap: wrap;
		gap: 6px 22px;
		margin: 22px 0 0;
		font-size: 0.76rem;
		letter-spacing: 0.04em;
		color: var(--muted);
	}
	.counts b {
		margin-right: 6px;
		font-weight: 600;
		color: var(--ink);
	}
	.filters {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 4px 18px;
		margin: 34px 0 8px;
		padding-bottom: 10px;
		border-bottom: 1px solid var(--line);
		font-size: 0.88rem;
	}
	.filters a {
		color: var(--muted);
		text-decoration: none;
		padding: 4px 0;
	}
	.filters a:hover,
	.filters a.on {
		color: var(--ink);
	}
	.filters a.on {
		box-shadow: inset 0 -2px 0 var(--signal);
	}
	.filters .data {
		margin-left: auto;
		font-size: 0.8rem;
	}
	.day {
		max-width: 980px;
		margin-top: 30px;
	}
	h2 {
		display: flex;
		align-items: baseline;
		gap: 10px;
		margin: 0 0 4px;
		font-size: 0.7rem;
		font-family: var(--font-mono);
		font-weight: 500;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	h2 .n {
		color: var(--muted-2, var(--muted));
		opacity: 0.7;
	}
	ol {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.row {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		gap: 14px;
		align-items: start;
		padding: 12px 0;
		border-top: 1px solid var(--line);
	}
	.main p {
		margin: 0;
	}
	.line {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 4px 10px;
		font-size: 0.95rem;
	}
	.act {
		font: 500 0.66rem var(--font-mono);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.act-create {
		color: var(--ok);
	}
	.act-delete {
		color: var(--bad);
	}
	.name {
		font-weight: 600;
		color: var(--ink);
		text-decoration: none;
	}
	a.name:hover {
		text-decoration: underline;
	}
	.name.gone {
		text-decoration: line-through;
		color: var(--muted);
	}
	.what {
		font-size: 0.78rem;
		color: var(--muted);
	}
	.sub {
		display: flex;
		flex-direction: column;
		gap: 2px;
		margin-top: 3px !important;
		font-size: 0.85rem;
		color: var(--ink-2);
	}
	.sub:empty {
		display: none;
	}
	.note {
		color: var(--muted);
	}
	.meta {
		margin-top: 4px !important;
		font-size: 0.78rem;
		overflow-wrap: anywhere;
	}
	.meta a,
	.d-desc a,
	.foot a {
		color: inherit;
	}
	.side {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		gap: 6px;
		white-space: nowrap;
	}
	.t {
		font-size: 0.74rem;
	}
	.hist {
		font-size: 0.78rem;
		color: var(--muted);
		text-decoration: none;
	}
	.hist:hover {
		color: var(--ink);
	}
	.foot {
		display: flex;
		align-items: center;
		gap: 12px;
		max-width: 980px;
		margin-top: 18px;
		padding-top: 16px;
		border-top: 1px solid var(--line);
		font-size: 0.85rem;
	}
	.foot p {
		margin: 0;
	}
	.empty {
		margin-top: 30px;
	}
	@media (max-width: 600px) {
		.row {
			grid-template-columns: auto minmax(0, 1fr);
		}
		.side {
			grid-column: 2;
			flex-direction: row;
			align-items: baseline;
			gap: 14px;
		}
		.filters .data {
			margin-left: 0;
		}
	}
</style>
