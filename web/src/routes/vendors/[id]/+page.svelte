<script lang="ts">
	import CatalogCorrect from '#lib/components/CatalogCorrect.svelte';
	import { page } from '$app/state';
	import Seo from '#lib/components/Seo.svelte';
	import PaperRows from '#lib/components/PaperRows.svelte';
	import { PAPERS_PUBLIC } from '#lib/papers.ts';
	import SectionBar from '#lib/components/SectionBar.svelte';
	import Ranking from '#lib/components/Ranking.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import WeightsBadge from '#lib/components/WeightsBadge.svelte';
	import FamilyChip from '#lib/components/FamilyChip.svelte';
	import ProgressChart from '#lib/components/ProgressChart.svelte';
	import { STATUS_LABEL, seriesHref, systemLabel, type CatalogEntry, type Family, type Model } from '#lib/api.ts';

	let { data } = $props();
	const v = $derived(data.vendor);
	const meta = $derived(v.meta as Record<string, any>);
	const fams = $derived(new Map((data.allFamilies as Family[]).map((f) => [f.code, f])));
	const modelOf = $derived(new Map((data.models as Model[]).map((m) => [m.id, m])));
	const entries = $derived(data.entries as CatalogEntry[]);

	const MONTHS = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];
	/** "2026-03-26" → "26 March 2026"; "2026-03" → "March 2026"; "2026-Q3" → "Q3 2026". */
	function when(d: string): string {
		const [y, p, day] = d.split('-');
		if (!p) return y;
		if (!/^\d+$/.test(p)) return `${p} ${y}`;
		return `${day ? +day + ' ' : ''}${MONTHS[+p - 1]} ${y}`;
	}
	const monthYear = (d: string) => when(d.slice(0, 7));
	const dateOf = (e: CatalogEntry) => e.meta.released ?? '';

	// ── At a glance ──────────────────────────────────────────────
	const best = $derived(
		[...data.families].filter((p) => p.row.rank != null).sort((a, b) => (a.row.rank ?? 99) - (b.row.rank ?? 99) || (b.row.rating ?? 0) - (a.row.rating ?? 0))[0]
	);
	const bestName = $derived(best ? systemLabel(data.boards.find((b) => b.family.code === best.code)?.board?.systems[best.system], best.system) : '');
	const since = $derived(
		entries
			.map(dateOf)
			.filter(Boolean)
			.sort()[0]
			?.slice(0, 4)
	);
	/** How many models (any maker's) a family has; a family of one is just its model. */
	const size = (k: string) => data.catalog.filter((c) => c.meta.series === k).length;
	const familyNames = $derived([...new Set(entries.map((e) => e.meta.series).filter((k) => k && size(k) > 1))] as string[]);
	const open = $derived(entries.filter((e) => e.weights === 'open').length);
	// ── Ratings ──────────────────────────────────────────────────
	const mine = $derived(new Set(data.families.map((p) => p.system)));
	const fmt = (n: number | null | undefined) => (n == null ? '–' : Math.round(n).toString());
	const boards = $derived(data.boards.filter((b) => b.board));

	// ── The verdict: its best placement, among every rated model ──
	const bestFam = $derived(best ? fams.get(best.code) : undefined);
	const bestModel = $derived(best ? data.boards.find((b) => b.family.code === best.code)?.board?.systems[best.system]?.model : undefined);
	/** Every rated model on that benchmark as a dot; this maker's stand out. */
	const field = $derived.by(() => {
		if (!best) return null;
		const rated = data.catalog.filter((e) => e.ratings[best.code]);
		const vals = rated.map((e) => e.ratings[best.code].rating);
		if (!vals.length) return null;
		const lo = Math.floor((Math.min(...vals) - 10) / 100) * 100;
		const hi = Math.ceil((Math.max(...vals) + 10) / 100) * 100;
		const x = (r: number) => ((r - lo) / (hi - lo || 1)) * 100;
		return {
			count: rated.length,
			others: rated.filter((e) => e.vendor !== v.id).map((e) => x(e.ratings[best.code].rating)),
			ours: rated.filter((e) => e.vendor === v.id && e.id !== bestModel).map((e) => x(e.ratings[best.code].rating)),
			me: best.row.rating != null ? x(best.row.rating) : null
		};
	});


	// ── Models by family ─────────────────────────────────────────
	type Group = { name: string | null; members: CatalogEntry[]; others: CatalogEntry[]; latest: string; first: string };
	const groups = $derived.by(() => {
		const by = new Map<string, CatalogEntry[]>();
		// A family of one is just its model: it joins the models without a family.
		for (const e of entries) {
			const k = e.meta.series && size(e.meta.series) > 1 ? e.meta.series : '';
			by.set(k, [...(by.get(k) ?? []), e]);
		}
		const out: Group[] = [];
		for (const [k, es] of by) {
			es.sort((a, b) => dateOf(b).localeCompare(dateOf(a)) || a.name.localeCompare(b.name));
			const dates = es.map(dateOf).filter(Boolean).sort();
			out.push({
				name: k || null,
				members: es,
				// Family members another maker made (a fine-tune of this maker's model).
				others: k ? data.catalog.filter((c) => c.meta.series === k && c.vendor !== v.id) : [],
				first: dates[0] ?? '',
				latest: dates.at(-1) ?? ''
			});
		}
		// Newest family first; models without a family at the end.
		return out.sort((a, b) => (a.name ? 0 : 1) - (b.name ? 0 : 1) || b.latest.localeCompare(a.latest) || (a.name ?? '').localeCompare(b.name ?? ''));
	});
	const span = (g: Group) => {
		const a = g.first.slice(0, 4), b = g.latest.slice(0, 4);
		return !a ? '' : a === b ? a : `${a}–${b}`;
	};
	/** A model's best placement, for its card. */
	const topOf = (e: CatalogEntry) => Object.entries(e.ratings).sort((a, b) => (a[1].rank ?? 99) - (b[1].rank ?? 99))[0];

	// ── Timeline ─────────────────────────────────────────────────
	type Ev = { date: string; kind: 'released' | 'expected' | 'event'; title?: string; url?: string; id: string; model: string };
	const timeline = $derived.by(() => {
		const out: Ev[] = [];
		for (const e of entries) {
			const mm = (modelOf.get(e.id)?.meta ?? e.meta) as Record<string, any>;
			if (mm.released) out.push({ date: mm.released, kind: 'released', id: e.id, model: e.name });
			if (mm.expected && e.status === 'announced') out.push({ date: String(mm.expected), kind: 'expected', id: e.id, model: e.name });
			for (const x of (mm.events ?? []) as { date: string; title: string; url?: string }[])
				if (x.date !== mm.released || !/released/i.test(x.title)) out.push({ date: x.date, kind: 'event', title: x.title, url: x.url, id: e.id, model: e.name });
		}
		out.sort((a, b) => b.date.localeCompare(a.date));
		const years = new Map<string, Ev[]>();
		for (const e of out) years.set(e.date.slice(0, 4), [...(years.get(e.date.slice(0, 4)) ?? []), e]);
		return [...years];
	});
	let allYears = $state(false);

	const sections = $derived(
		(
			[
				['ratings', 'Performance', boards.length > 0],
				['models', 'Models', true],
				['timeline', 'Timeline', timeline.length > 0],
				['papers', 'Papers', data.papers.length > 0]
			] as [string, string, boolean][]
		).filter((x) => x[2])
	);
	const num = (id: string) => String(sections.findIndex(([x]) => x === id) + 1).padStart(2, '0');
	const shownYears = $derived(allYears ? timeline : timeline.slice(0, 2));
</script>

<Seo
	title="{v.name}: music AI models"
	description={meta.description ?? `${v.name}'s music AI models and tools, with their blind benchmark results.`}
	image="/og/vendors/{v.id}.png"
	imageAlt="{v.name}, a music AI maker, on Music Intelligence"
	jsonld={{
		'@context': 'https://schema.org',
		'@type': 'Organization',
		name: v.name,
		url: page.url.origin + page.url.pathname,
		...(meta.description ? { description: meta.description } : {}),
		...(meta.url ? { sameAs: meta.url } : {}),
		...(meta.logo ? { logo: `${page.url.origin}/logos/${meta.logo}` } : {})
	}}
/>

<div class="wrap d-page">
	<header class="d-hero">
		<div>
			<p class="d-kicker"><a href="/vendors">Maker</a><span>{entries.length} {entries.length === 1 ? 'model' : 'models and tools'}</span>{#if since}<span>Since {since}</span>{/if}</p>
			<div class="d-titled">
				<MakerLogo logo={meta.logo} name={v.name} size={64} />
				<h1>{v.name}</h1>
			</div>
			{#if meta.description}<p class="d-desc">{meta.description}</p>{/if}
			<div class="d-actions">
				{#if entries.length > 1}<a class="btn btn-primary" href="/compare?m={entries.filter((e) => e.status !== 'announced').slice(0, 4).map((e) => e.id).join(',')}">Compare its models</a>{/if}
				{#if meta.url}<a class="d-link" href={meta.url} rel="external noopener">{meta.url.replace(/^https?:\/\/(www\.)?/, '').replace(/\/$/, '')} ↗</a>{/if}
			</div>
		</div>

		{#if best && field}
			<a class="d-verdict tone-{bestFam?.area ?? 'create'}" href="/benchmarks/{best.slug}#ranking">
				<span class="d-v-k">Best · {best.code} {best.title}</span>
				<span class="d-v-n">{fmt(best.row.rating)}</span>
				<span class="d-v-place"><b>#{best.row.rank}</b> of {field.count} with {bestName}</span>
				<span class="d-strip small" aria-hidden="true">
					{#each field.others as x, k (k)}<i class="o" style:left="{x}%"></i>{/each}
					{#each field.ours as x, k (k)}<i class="me alt" style:left="{x}%"></i>{/each}
					{#if field.me != null}<i class="me" style:left="{field.me}%"></i>{/if}
				</span>
				<span class="d-v-sub">Coloured dots: {v.name}’s rated models. Grey: everyone else’s.</span>
			</a>
		{:else}
			<div class="d-verdict quiet">
				<span class="d-v-k">Benchmarks</span>
				<span class="d-v-none">Not rated yet</span>
				<span class="d-v-sub">None of {v.name}’s models has a rating from blind battles yet.</span>
			</div>
		{/if}
	</header>

	<dl class="d-sheet">
		<div><dt>Models and tools</dt><dd>{entries.length}</dd></div>
		{#if familyNames.length}
			<div>
				<dt>{familyNames.length === 1 ? 'Model family' : 'Model families'}</dt>
				<dd>{#each familyNames as f, i (f)}{i ? ', ' : ''}<a href={seriesHref(f)}>{f}</a>{/each}</dd>
			</div>
		{/if}
		<div><dt>Open weights</dt><dd>{open ? `${open} of ${entries.length}` : 'None'}</dd></div>
		{#if since}<div><dt>First release</dt><dd>{since}</dd></div>{/if}
		{#if data.families.length}
			<div>
				<dt>Rated in</dt>
				<dd>{#each [...new Set(data.families.map((p) => p.code))] as c (c)}{@const f = fams.get(c)}{#if f}<FamilyChip family={f} href="/benchmarks/{f.slug}" />{/if}{/each}</dd>
			</div>
		{/if}
		{#if meta.url}
			<div><dt>Website</dt><dd><a href={meta.url} rel="external noopener">{meta.url.replace(/^https?:\/\/(www\.)?/, '').replace(/\/$/, '')} ↗</a></dd></div>
		{/if}
	</dl>

	<SectionBar {sections} />

	<!-- ── Performance ── -->
	{#if boards.length}
		<section class="d-sec" id="ratings">
			<header class="d-head">
				<p class="n">{num('ratings')}</p>
				<h2>Performance</h2>
				<p class="aside">Blind listening battles, people’s votes only.</p>
			</header>
			{#each boards as b (b.family.code)}
				{@const rows = b.board!.rows.filter((r) => mine.has(r.system))}
				<div class="bench tone-{b.family.area}">
					<div class="bh">
						<a class="bname" href="/benchmarks/{b.family.slug}#ranking"><span class="code">{b.family.code}</span>{b.family.title}</a>
						<span class="bmeta">{rows.filter((r) => r.rating != null).length} of {b.board!.rows.filter((r) => r.rating != null).length} rated models are {v.name}’s</span>
					</div>
					<Ranking {rows} systems={b.board!.systems} views={false} winRate={false} label="{v.name} in {b.family.title}" />
					<h3 class="d-grp over">Over time, against every other model</h3>
					<ProgressChart rows={b.board!.rows} systems={b.board!.systems} focus={[...mine]} focusLabel={v.name} />
				</div>
			{/each}
		</section>
	{/if}

	<!-- ── Models, by family ── -->
	<section class="d-sec" id="models">
		<header class="d-head">
			<p class="n">{num('models')}</p>
			<h2>Models</h2>
			<p class="aside"><b>{entries.length}</b> in the catalog</p>
		</header>
		{#if entries.length === 0}<p class="d-note">No models yet.</p>{/if}
		{#each groups as g (g.name ?? '')}
			<div class="group">
				<div class="gh">
					<h3 class="d-grp">
						{#if g.name}<a href={seriesHref(g.name)}>{g.name} family</a>{:else}{groups.length > 1 ? 'Other models and tools' : 'Models and tools'}{/if}
					</h3>
					<span class="gmeta">
						{g.members.length} {g.members.length === 1 ? 'model' : 'models'}{#if span(g)}{' · '}{span(g)}{/if}{#if g.others.length}{' · also '}{#each g.others as o, i (o.id)}{i ? ', ' : ''}<a href="/models/{o.id}">{o.name}</a> by {o.vendorName}{/each}{/if}
					</span>
				</div>
				<ul class="d-rows models">
					{#each g.members as e (e.id)}
						{@const top = topOf(e)}
						{@const m = modelOf.get(e.id)}
						<li class:dim={e.status === 'discontinued'}>
							<span class="mn">
								<MakerLogo logo={e.logo ?? meta.logo} name={e.name} size={28} />
								<span class="mt">
									<a class="d-row-link" href="/models/{e.id}">{e.name}</a>
									{#if e.meta.description}<span class="md">{e.meta.description}</span>{/if}
								</span>
							</span>
							<span class="mw"><WeightsBadge weights={e.weights} /></span>
							<span class="mdate">
								{#if e.status !== 'available'}<span class="d-flag" class:hi={e.status === 'announced' || e.status === 'preview'}>{STATUS_LABEL[e.status]}</span>{/if}
								{#if e.meta.released}{monthYear(e.meta.released)}{:else if e.meta.expected}Expected {when(String(e.meta.expected))}{/if}
								{#if m && m.variants.length > 1}<span class="mv">{m.variants.length} variants</span>{/if}
							</span>
							<span class="mr">
								{#if top}
									{@const f = fams.get(top[0])}
									<span class="tone-{f?.area ?? 'create'}" title="{f?.title ?? top[0]}: rank {top[1].rank}, rating {fmt(top[1].rating)}"
										><span class="code">{top[0]}</span> <b>{fmt(top[1].rating)}</b>{#if top[1].rank}<span class="rk">#{top[1].rank}</span>{/if}</span
									>
								{:else}<span class="none">–</span>{/if}
							</span>
						</li>
					{/each}
				</ul>
			</div>
		{/each}
	</section>

	<!-- ── Timeline ── -->
	{#if timeline.length}
		<section class="d-sec" id="timeline">
			<header class="d-head">
				<p class="n">{num('timeline')}</p>
				<h2>Timeline</h2>
			</header>
			{#each shownYears as [year, evs] (year)}
				<div class="year">
					<h3 class="yr">{year}</h3>
					<ol class="d-timeline">
						{#each evs as e, i (e.date + e.id + e.kind + i)}
							<li class:future={e.kind === 'expected'} class:minor={e.kind === 'event'}>
								<span class="d-when">{when(e.date).replace(` ${year}`, '') || year}</span>
								<span>
									<a href="/models/{e.id}">{e.model}</a>
									{#if e.kind === 'released'}released{:else if e.kind === 'expected'}expected{:else}·
										{#if e.url}<a href={e.url} rel="external noopener">{e.title}</a>{:else}{e.title}{/if}{/if}
								</span>
							</li>
						{/each}
					</ol>
				</div>
			{/each}
			{#if timeline.length > 2}
				<button class="btn btn-ghost btn-sm more" onclick={() => (allYears = !allYears)}>{allYears ? 'Show fewer years' : `Show all ${timeline.length} years`}</button>
			{/if}
		</section>
	{/if}

	<!-- ── Papers ── -->
	{#if data.papers.length}
		<section class="d-sec" class:admin-only={!PAPERS_PUBLIC} id="papers">
			<header class="d-head">
				<p class="n">{num('papers')}</p>
				<h2>Papers</h2>
				{#if !PAPERS_PUBLIC}<p class="aside"><span class="admin-tag">Admins only</span></p>{/if}
			</header>
			<PaperRows papers={data.papers} />
		</section>
	{/if}

	<CatalogCorrect kind="vendor" id={v.id} name={v.name} lead="Something wrong or missing? Each model has its own page and history." />
</div>

<style>
	/* ── Performance ── */
	.bench + .bench {
		margin-top: 48px;
		padding-top: 28px;
		border-top: 1px solid var(--line);
	}
	.bh {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 6px 14px;
		flex-wrap: wrap;
		margin-bottom: 8px;
	}
	.bname {
		display: inline-flex;
		align-items: baseline;
		gap: 8px;
		font-size: 1.15rem;
		font-weight: 650;
		color: var(--ink);
		text-decoration: none;
	}
	.bname:hover {
		color: var(--c);
	}
	.bmeta {
		font-size: 0.86rem;
		color: var(--muted);
	}
	.over {
		margin-top: 32px;
	}

	/* ── Models ── */
	.group + .group {
		margin-top: 40px;
	}
	.gh {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 4px 16px;
		flex-wrap: wrap;
	}
	.gh .d-grp a {
		color: var(--ink);
		text-decoration: none;
	}
	.gh .d-grp a:hover {
		color: var(--signal-ink);
	}
	.gmeta {
		font-size: 0.8rem;
		color: var(--muted);
	}
	.gmeta a {
		color: inherit;
	}
	.models > li {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 140px 170px 120px;
		align-items: center;
		gap: 18px;
		padding: 12px 0;
	}
	.models > li.dim {
		opacity: 0.6;
	}
	.mn {
		display: flex;
		align-items: center;
		gap: 12px;
		min-width: 0;
	}
	.mt {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.mt a {
		color: var(--ink);
		font-weight: 600;
		text-decoration: none;
	}
	li:hover .mt a {
		color: var(--signal-ink);
	}
	.md {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 0.82rem;
		color: var(--muted);
	}
	.mdate {
		display: flex;
		flex-direction: column;
		font-size: 0.86rem;
		color: var(--ink-2);
	}
	.mv {
		font-size: 0.78rem;
		color: var(--muted);
	}
	.mr {
		text-align: right;
		font-size: 0.9rem;
		white-space: nowrap;
	}
	.mr .code {
		font-family: var(--font-mono);
		font-size: 0.7rem;
		color: var(--c);
	}
	.mr b {
		font-variant-numeric: tabular-nums;
	}
	.mr .rk {
		margin-left: 6px;
		font-family: var(--font-mono);
		font-size: 0.76rem;
		color: var(--muted);
	}
	.none {
		color: var(--muted);
	}

	/* ── Timeline ── */
	.year {
		display: grid;
		grid-template-columns: 80px minmax(0, 1fr);
		gap: 12px;
		margin-top: 18px;
	}
	.yr {
		margin: 4px 0 0;
		font-size: 1.15rem;
		color: var(--muted);
	}
	.more {
		margin-top: 16px;
	}

	@media (max-width: 760px) {
		.models > li {
			grid-template-columns: minmax(0, 1fr) auto;
			gap: 4px 14px;
		}
		.mw,
		.mdate {
			display: none;
		}
		.year {
			grid-template-columns: 1fr;
			gap: 4px;
		}
	}
</style>
