<script lang="ts">
	import { formatLine } from '#lib/audioFormat.ts';
	import FamilyChip from '#lib/components/FamilyChip.svelte';
	// A model family's page: its models side by side (status, ratings with
	// intervals, what each can do), how they did against each other and
	// against everyone else, their shared history, and the families they
	// compete with. Everything is derived from the members' own profiles.
	import Seo, { GITHUB_URL } from '#lib/components/Seo.svelte';
	import { page } from '$app/state';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import WeightsBadge from '#lib/components/WeightsBadge.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import Switch from '#lib/components/ui/Switch.svelte';
	import SectionBar from '#lib/components/SectionBar.svelte';
	import {
		ACCESS_LABEL,
		STATUS_LABEL,
		SUPPORT_LABEL,
		durationText,
		familyWeights,
		featureState,
		mibEvidence,
		seriesHref,
		specClaim,
		specText,
		type Access,
		type CatalogEntry,
		type LeaderboardRow,
		type Weights
	} from '#lib/api.ts';

	let { data } = $props();
	const name = $derived(data.name);
	const meta = (i: number) => data.members[i].model.meta as Record<string, any>;

	// ── Members, best first ──────────────────────────────────────
	/** A member's best rating on a benchmark (best variant). */
	const best = (fams: { code: string; row: LeaderboardRow }[], code: string) =>
		fams.filter((f) => f.code === code && f.row.rating != null).sort((a, b) => b.row.rating! - a.row.rating!)[0]?.row ?? null;
	const codes = $derived([...new Set(data.members.flatMap((m) => m.families.map((f) => f.code)))]);
	const mainCode = $derived(codes[0] ?? (data.members[0]?.entry.capabilities[0] as string | undefined));
	const members = $derived(
		[...data.members].sort((a, b) => {
			const ra = mainCode ? best(a.families, mainCode)?.rating ?? -1 : -1;
			const rb = mainCode ? best(b.families, mainCode)?.rating ?? -1 : -1;
			if (ra !== rb) return rb - ra;
			if ((a.entry.status === 'announced') !== (b.entry.status === 'announced')) return a.entry.status === 'announced' ? 1 : -1;
			return (b.entry.meta.released ?? '').localeCompare(a.entry.meta.released ?? '');
		})
	);
	const ids = $derived(members.map((m) => m.model.id));
	const makers = $derived([...new Map(members.map((m) => [m.entry.vendor, { id: m.entry.vendor, name: m.entry.vendorName, logo: m.entry.logo }])).values()]);
	const familyOf = (code: string) => data.allFamilies.find((f) => f.code === code);
	const does = $derived([...new Set(members.flatMap((m) => m.entry.capabilities))].map(familyOf).filter((f) => !!f));
	const access = $derived([...new Set(members.flatMap((m) => ((m.model.meta as any).access ?? []) as Access[]))]);
	const released = $derived(
		members
			.map((m) => m.entry.meta.released)
			.filter((d): d is string => !!d)
			.sort()
	);
	const upcoming = $derived(members.filter((m) => m.entry.status === 'announced'));
	const memberWeights = $derived(members.map((m) => m.model.weights as Weights));

	const MONTHS = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];
	function when(d: string): string {
		const [y, p, day] = d.split('-');
		if (!p) return y;
		if (!/^\d+$/.test(p)) return `${p} ${y}`;
		return `${day ? +day + ' ' : ''}${MONTHS[+p - 1]} ${y}`;
	}
	const monthYear = (d: string) => when(d.slice(0, 7));

	/** The family's best on each benchmark. */
	const leaders = $derived(
		codes.map((code) => {
			const rows = members.map((m) => ({ m, row: best(m.families, code) })).filter((x) => x.row);
			rows.sort((a, b) => b.row!.rating! - a.row!.rating!);
			return { family: familyOf(code), code, top: rows[0], rows };
		})
	);

	const summary = $derived.by(() => {
		const parts = [`${name} is a family of ${members.length} music AI ${members.length === 1 ? 'model' : 'models'} by ${makers.map((v) => v.name).join(' and ')}`];
		if (released.length) parts[0] += released.length > 1 && monthYear(released[0]) !== monthYear(released.at(-1)!) ? `, released between ${monthYear(released[0])} and ${monthYear(released.at(-1)!)}` : `, released ${monthYear(released[0])}`;
		parts[0] += '.';
		const l = leaders.find((x) => x.top);
		if (l?.top) parts.push(`Its best in ${l.family?.title ?? l.code} is ${l.top.m.model.name}${l.top.row!.rank ? `, ranked #${l.top.row!.rank}` : ''} with a rating of ${Math.round(l.top.row!.rating!)} in blind listening tests.`);
		if (upcoming.length) parts.push(`${upcoming.map((m) => m.model.name).join(' and ')} ${upcoming.length === 1 ? 'is' : 'are'} announced.`);
		return parts.join(' ');
	});

	// ── Ratings chart: each member's rating and 95% interval ─────
	const scale = (rows: { row: LeaderboardRow | null }[]) => {
		const lo = Math.min(...rows.map((r) => r.row!.ci_low ?? r.row!.rating!));
		const hi = Math.max(...rows.map((r) => r.row!.ci_high ?? r.row!.rating!));
		const pad = (hi - lo) * 0.08 || 20;
		return { lo: lo - pad, hi: hi + pad };
	};
	const pos = (v: number, s: { lo: number; hi: number }) => `${((v - s.lo) / (s.hi - s.lo)) * 100}%`;

	// ── Head to head ─────────────────────────────────────────────
	const h2h = (i: number, j: number) => members[i].profile.headToHead.find((o) => o.id === ids[j]) ?? null;
	const anyInside = $derived(members.some((_, i) => members.some((_, j) => i !== j && h2h(i, j))));
	const seriesOf = $derived(new Map(data.catalog.map((e: CatalogEntry) => [e.id, e.meta.series])));
	/** The family against everyone else, by opponent family (or model, if it has none). */
	const outside = $derived.by(() => {
		// An opponent's rating: its best on a benchmark this family's models are rated on.
		const codes = new Set(members.flatMap((m) => Object.keys(m.entry.ratings ?? {})));
		const byId = new Map(data.catalog.map((e: CatalogEntry) => [e.id, e]));
		const ratingOf = (id: string) => {
			const r = Object.entries(byId.get(id)?.ratings ?? {}).filter(([c]) => codes.has(c)).map(([, v]) => v.rating);
			return r.length ? Math.max(...r) : null;
		};
		const by = new Map<string, { key: string; name: string; href: string; logo: string | null; wins: number; losses: number; ties: number; rating: number | null }>();
		for (const m of members)
			for (const o of m.profile.headToHead) {
				if (ids.includes(o.id)) continue;
				const s = o.model ? seriesOf.get(o.id) : undefined;
				const key = s ? `s:${s}` : o.id;
				const cur = by.get(key) ?? { key, name: s ?? o.name, href: s ? seriesHref(s) : o.model ? `/models/${o.id}` : `/systems/${o.id}`, logo: o.logo, wins: 0, losses: 0, ties: 0, rating: null as number | null };
				cur.wins += o.wins;
				cur.losses += o.losses;
				cur.ties += o.ties;
				const r = ratingOf(o.id);
				if (r != null && (cur.rating == null || r > cur.rating)) cur.rating = r;
				by.set(key, cur);
			}
		// Strongest rated first; those without a rating follow, most battles first.
		return [...by.values()]
			.filter((x) => x.wins + x.losses + x.ties > 0)
			.sort((a, b) => (b.rating ?? -Infinity) - (a.rating ?? -Infinity) || b.wins + b.losses + b.ties - (a.wins + a.losses + a.ties));
	});
	const total = $derived(outside.reduce((a, o) => ({ w: a.w + o.wins, l: a.l + o.losses, t: a.t + o.ties }), { w: 0, l: 0, t: 0 }));
	const pct = (n: number, o: { wins: number; losses: number; ties: number }) => (100 * n) / (o.wins + o.losses + o.ties);

	// ── Capabilities and specs ───────────────────────────────────
	let onlyDiff = $state(false);
	const mib = $derived(members.map((m) => mibEvidence(m.profile)));
	const famCodes = $derived(new Set(members.flatMap((m) => m.entry.capabilities)));
	const capGroups = $derived(
		data.registry.groups
			.map((g) => ({
				...g,
				rows: data.registry.features
					.filter((f) => f.group === g.id && (!famCodes.size || f.families.some((c) => famCodes.has(c))))
					.map((f) => ({ ...f, cells: members.map((m, i) => featureState((m.model.meta as any).features, mib[i], f.id)) }))
					.filter((r) => r.cells.some((c) => c) && (!onlyDiff || new Set(r.cells.map((c) => c?.status ?? '?')).size > 1))
			}))
			.filter((g) => g.rows.length)
	);
	const specRows = $derived(
		data.registry.specs
			.map((c) => ({
				...c,
				cells: members.map((m) => {
					const s = specClaim(((m.model.meta as any).specs ?? {})[c.id]);
					return s ? specText(c, s.value) : null;
				})
			}))
			.filter((r) => r.cells.some((x) => x))
	);
	const measured = $derived(
		members.map((m) => {
			const o = m.profile.observed;
			if (!o.length) return null;
			const outputs = o.reduce((a, x) => a + x.outputs, 0);
			const lossless = o.reduce((a, x) => a + x.lossless, 0);
			const main = o.slice().sort((a, b) => b.outputs - a.outputs)[0];
			return {
				format: formatLine(outputs, lossless, o.flatMap((x) => x.lossy)),
				rate: [...new Set(o.flatMap((x) => x.sampleRates))].map((r) => `${+(r / 1000).toFixed(1)} kHz`).join(', '),
				median: durationText(main.medianS),
				range: `${durationText(Math.min(...o.map((x) => x.minS)))}–${durationText(Math.max(...o.map((x) => x.maxS)))}`
			};
		})
	);

	// ── History ──────────────────────────────────────────────────
	const history = $derived.by(() => {
		const out: { date: string; title: string; model: string; id: string; url?: string; future?: boolean }[] = [];
		for (const m of members) {
			const mm = m.model.meta as Record<string, any>;
			if (mm.released) out.push({ date: mm.released, title: 'released', model: m.model.name, id: m.model.id });
			if (mm.expected && m.entry.status === 'announced') out.push({ date: mm.expected, title: 'expected', model: m.model.name, id: m.model.id, future: true });
			for (const e of (mm.events ?? []) as { date: string; title: string; url?: string }[]) out.push({ ...e, model: m.model.name, id: m.model.id });
		}
		return out.sort((a, b) => b.date.localeCompare(a.date));
	});

	// ── Related ──────────────────────────────────────────────────
	/** Relations that leave the family (a member based on, or succeeding, something outside it). */
	const links = $derived(
		members.flatMap((m) => m.profile.relations.filter((r) => !ids.includes(r.id)).map((r) => ({ ...r, from: m.model.name })))
	);
	const REL: Record<string, string> = {
		succeeds: 'succeeds',
		'succeeded-by': 'is succeeded by',
		'based-on': 'is based on',
		'basis-for': 'is the basis for',
		uses: 'uses',
		'used-by': 'is used by',
		'alternative-to': 'is an alternative to'
	};
	/** Other families rated on the main benchmark, by their best model. */
	const rivals = $derived.by(() => {
		if (!mainCode) return [];
		const by = new Map<string, { name: string; href: string; best: CatalogEntry; rating: number; rank: number | null; n: number }>();
		for (const e of data.catalog as CatalogEntry[]) {
			const r = e.ratings[mainCode];
			if (!r || e.meta.series === name) continue;
			const key = e.meta.series ?? e.id;
			const cur = by.get(key);
			if (!cur) by.set(key, { name: e.meta.series ?? e.name, href: e.meta.series ? seriesHref(e.meta.series) : `/models/${e.id}`, best: e, rating: r.rating, rank: r.rank, n: 1 });
			else {
				cur.n++;
				if (r.rating > cur.rating) Object.assign(cur, { best: e, rating: r.rating, rank: r.rank });
			}
		}
		return [...by.values()].sort((a, b) => b.rating - a.rating).slice(0, 6);
	});

	// ── The verdict: the family's best, among every rated model ──
	const lead = $derived(leaders.find((x) => x.top));
	const field = $derived.by(() => {
		const l = lead;
		if (!l?.top) return null;
		const rated = (data.catalog as CatalogEntry[]).filter((e) => e.ratings[l.code]);
		const vals = [...rated.map((e) => e.ratings[l.code].rating), l.top.row!.rating!];
		const lo = Math.floor((Math.min(...vals) - 10) / 100) * 100;
		const hi = Math.ceil((Math.max(...vals) + 10) / 100) * 100;
		const x = (r: number) => ((r - lo) / (hi - lo || 1)) * 100;
		return {
			count: rated.length,
			others: rated.filter((e) => !ids.includes(e.id)).map((e) => x(e.ratings[l.code].rating)),
			ours: l.rows.filter((r) => r !== l.top).map((r) => x(r.row!.rating!)),
			me: x(l.top.row!.rating!)
		};
	});
	const h2hMax = $derived(Math.max(1, ...outside.map((o) => Math.max(o.wins, o.losses))));

	const sections = $derived(
		(
			[
				['models', 'Models', true],
				['ratings', 'Performance', leaders.some((l) => l.rows.length)],
				['battles', 'Battles', anyInside || outside.length > 0],
				['capabilities', 'Capabilities', capGroups.length > 0 || specRows.length > 0 || measured.some((x) => x)],
				['history', 'History', history.length > 0],
				['related', 'Related', rivals.length > 0 || links.length > 0]
			] as [string, string, boolean][]
		).filter((x) => x[2])
	);
	const num = (id: string) => String(sections.findIndex(([x]) => x === id) + 1).padStart(2, '0');

	const compareIds = $derived(members.filter((m) => m.entry.status !== 'announced').slice(0, 4).map((m) => m.model.id));

	const ld = $derived([
		{
			'@context': 'https://schema.org',
			'@type': 'CollectionPage',
			name: `${name} model family`,
			description: summary,
			url: page.url.origin + page.url.pathname,
			mainEntity: {
				'@type': 'ItemList',
				itemListElement: members.map((m, i) => ({
					'@type': 'ListItem',
					position: i + 1,
					item: { '@type': 'SoftwareApplication', name: m.model.name, applicationCategory: 'MultimediaApplication', url: `${page.url.origin}/models/${m.model.id}` }
				}))
			}
		},
		{
			'@context': 'https://schema.org',
			'@type': 'BreadcrumbList',
			itemListElement: [
				{ '@type': 'ListItem', position: 1, name: 'Models', item: page.url.origin + '/models' },
				{ '@type': 'ListItem', position: 2, name: `${name} family`, item: page.url.origin + page.url.pathname }
			]
		}
	]);
</script>

<Seo title="{name} model family" description={summary} jsonld={ld} />

<div class="wrap d-page">
	<header class="d-hero">
		<div>
			<p class="d-kicker">
				<a href="/models">Model family</a><span>{#each makers as v, i (v.id)}{i ? ' & ' : ''}<a href="/vendors/{v.id}">{v.name}</a>{/each}</span><span>{members.length} model{members.length === 1 ? '' : 's'}</span>
			</p>
			<div class="d-titled">
				<MakerLogo logo={makers[0]?.logo} name={makers[0]?.name ?? name} size={64} />
				<h1>{name}</h1>
			</div>
			<div class="d-flags">
				<WeightsBadge weights={familyWeights(memberWeights)} members={memberWeights} full />
				{#if upcoming.length}<span class="d-flag hi">{upcoming.length} announced</span>{/if}
			</div>
			<p class="d-desc">{summary}</p>
			<div class="d-actions">
				{#if compareIds.length >= 2}<a class="btn btn-primary" href="/compare?m={compareIds.join(',')}">{compareIds.length === 2 && members.length === 2 ? 'Compare both' : `Compare ${compareIds.length === members.length ? 'all' : 'the top'} ${compareIds.length}`}</a>{/if}
				<a class="d-link" href="/models?series={encodeURIComponent(name)}">Show in the model list →</a>
			</div>
		</div>

		{#if lead?.top && field}
			{@const r = lead.top.row!}
			<a class="d-verdict tone-{lead.family?.area ?? 'create'}" href="#ratings">
				<span class="d-v-k">Best · {lead.code} {lead.family?.title ?? ''}</span>
				<span class="d-v-n">{Math.round(r.rating!)}</span>
				<span class="d-v-place">{#if r.rank}<b>#{r.rank}</b> of {field.count} with {lead.top.m.model.name}{:else}{lead.top.m.model.name}{/if}</span>
				<span class="d-strip small" aria-hidden="true">
					{#each field.others as x, k (k)}<i class="o" style:left="{x}%"></i>{/each}
					{#each field.ours as x, k (k)}<i class="me alt" style:left="{x}%"></i>{/each}
					<i class="me" style:left="{field.me}%"></i>
				</span>
				<span class="d-v-sub">Coloured dots: the family’s rated models. Grey: everyone else’s.</span>
			</a>
		{:else}
			<div class="d-verdict quiet">
				<span class="d-v-k">Benchmarks</span>
				<span class="d-v-none">Not rated yet</span>
				<span class="d-v-sub">None of its models has a rating from blind battles yet.</span>
			</div>
		{/if}
	</header>

	<dl class="d-sheet">
		<div>
			<dt>{makers.length > 1 ? 'Makers' : 'Maker'}</dt>
			<dd>{#each makers as v, i (v.id)}{i ? ', ' : ''}<a href="/vendors/{v.id}">{v.name}</a>{/each}</dd>
		</div>
		{#if does.length}
			<div><dt>What it does</dt><dd class="does">{#each does as f (f!.code)}<FamilyChip family={f!} />{/each}</dd></div>
		{/if}
		{#if released.length}
			<div>
				<dt>Released</dt>
				<dd>{released[0] !== released.at(-1) ? `${monthYear(released[0])} – ${monthYear(released.at(-1)!)}` : when(released[0])}{#if released.length > 1 && released[0] === released.at(-1)}<span class="sub">All on the same day</span>{/if}</dd>
			</div>
		{/if}
		{#if access.length}
			<div><dt>Ways to use it</dt><dd>{access.map((a) => ACCESS_LABEL[a] ?? a).join(', ')}</dd></div>
		{/if}
		{#each leaders.filter((l) => l.top) as l (l.code)}
			<div>
				<dt>Best in {l.family?.title ?? l.code}</dt>
				<dd>
					<a href="/models/{l.top!.m.model.id}">{l.top!.m.model.name}</a>
					<span class="sub">Rating {Math.round(l.top!.row!.rating!)}{l.top!.row!.rank ? ` · #${l.top!.row!.rank}` : ''}</span>
				</dd>
			</div>
		{/each}
	</dl>

	<SectionBar {sections} />

	<!-- ── Models ── -->
	<section class="d-sec" id="models">
		<header class="d-head">
			<p class="n">{num('models')}</p>
			<h2>Models</h2>
			<p class="aside">Best rated first</p>
		</header>
		<ul class="d-rows members">
			{#each members as m (m.model.id)}
				{@const r = mainCode ? best(m.families, mainCode) : null}
				{@const acc = ((m.model.meta as any).access ?? []) as Access[]}
				<li>
					<span class="mn">
						<MakerLogo logo={m.entry.logo} name={m.entry.vendorName} size={28} />
						<span class="mt">
							<a class="d-row-link" href="/models/{m.model.id}">{m.model.name}</a>
							{#if m.entry.meta.description}<span class="md">{m.entry.meta.description}</span>{/if}
						</span>
					</span>
					<span class="mw">{#if m.entry.weights !== 'announced'}<WeightsBadge weights={m.entry.weights} planned={m.entry.status === 'announced'} />{/if}</span>
					<span class="mdate">
						{#if m.entry.status !== 'available'}<span class="d-flag" class:hi={m.entry.status === 'announced' || m.entry.status === 'preview'}>{STATUS_LABEL[m.entry.status]}</span>{/if}
						{#if m.entry.status === 'announced'}{m.entry.meta.expected ? `Expected ${when(m.entry.meta.expected)}` : ''}{:else if m.entry.meta.released}{monthYear(m.entry.meta.released)}{/if}
						{#if acc.length}<span class="acc">{acc.map((a) => ACCESS_LABEL[a] ?? a).join(' · ')}</span>{/if}
					</span>
					<span class="mr tone-{familyOf(mainCode ?? '')?.area ?? 'create'}">
						{#if r}<span class="code">{mainCode}</span> <b>{Math.round(r.rating!)}</b>{#if r.rank}<span class="rk">#{r.rank}</span>{/if}{:else}<span class="none">–</span>{/if}
					</span>
				</li>
			{/each}
		</ul>
	</section>

	<!-- ── Ratings ── -->
	{#if leaders.some((l) => l.rows.length)}
		<section class="d-sec" id="ratings">
			<header class="d-head">
				<p class="n">{num('ratings')}</p>
				<h2>Performance</h2>
				<p class="aside">Blind listening battles, people’s votes only.</p>
			</header>
			<p class="d-note lead">Each model’s rating with its 95% interval. Overlapping intervals mean the order between them is not settled yet.</p>
			{#each leaders.filter((l) => l.rows.length) as l (l.code)}
				{@const s = scale(l.rows)}
				<div class="bench tone-{l.family?.area ?? 'create'}">
					<a class="bname" href="/benchmarks/{l.family?.slug}#ranking"><span class="code">{l.code}</span>{l.family?.title ?? l.code}</a>
					<ul class="forest">
						{#each l.rows as x (x.m.model.id)}
							{@const row = x.row!}
							<li>
								<a class="fn" href="/models/{x.m.model.id}">{x.m.model.name}</a>
								<span class="plot" role="img" aria-label="{x.m.model.name}: {Math.round(row.rating!)}{row.ci_low != null ? `, 95% interval ${Math.round(row.ci_low)} to ${Math.round(row.ci_high!)}` : ''}">
									{#if row.ci_low != null}<i class="ci" style:left={pos(row.ci_low, s)} style:width="calc({pos(row.ci_high!, s)} - {pos(row.ci_low, s)})"></i>{/if}
									<i class="pt" style:left={pos(row.rating!, s)}></i>
								</span>
								<span class="fv">{Math.round(row.rating!)}</span>
								<span class="fr">{row.rank ? `#${row.rank}` : ''}</span>
								<span class="fb">{row.battles}</span>
							</li>
						{/each}
					</ul>
					<p class="axis"><span>{Math.round(s.lo)}</span><span>{Math.round(s.hi)}</span></p>
				</div>
			{/each}
		</section>
	{/if}

	<!-- ── Battles ── -->
	{#if anyInside || outside.length}
		<section class="d-sec" id="battles">
			<header class="d-head">
				<p class="n">{num('battles')}</p>
				<h2>Battles</h2>
				{#if outside.length}<p class="aside record"><b class="w">{total.w} won</b> · <b class="l">{total.l} lost</b> · {total.t} tied</p>{/if}
			</header>
			{#if anyInside}
				<h3 class="d-grp">Within the family</h3>
				<p class="d-note">The row’s wins–losses–ties against the column, in counted blind battles.</p>
				<div class="scroll">
					<table class="matrix">
						<thead>
							<tr><th></th>{#each members as m (m.model.id)}<th class="name">{m.model.name}</th>{/each}</tr>
						</thead>
						<tbody>
							{#each members as m, i (m.model.id)}
								<tr>
									<th scope="row">{m.model.name}</th>
									{#each members as n, j (n.model.id)}
										{@const o = i !== j ? h2h(i, j) : null}
										<td class:won={o && o.wins > o.losses} class:lost={o && o.wins < o.losses}>
											{#if i === j}<span class="none">·</span>{:else if o}{o.wins}–{o.losses}–{o.ties}{:else}<span class="none">–</span>{/if}
										</td>
									{/each}
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{/if}
			{#if outside.length}
				<h3 class="d-grp" class:gap={anyInside}>Against other families</h3>
				<p class="d-note">All its models together, by opponent, strongest rated first: losses to the left, wins to the right.</p>
				<ul class="h2h">
					{#each outside as o (o.key)}
						<li>
							<a class="opp" href={o.href}
								><MakerLogo logo={o.logo} name={o.name} size={22} /><span>{o.name}</span>{#if o.rating != null}<b class="orat mono" title="Its best rating">{Math.round(o.rating)}</b>{/if}</a
							>
							<span class="dv" role="img" aria-label="{o.wins} won, {o.ties} tied, {o.losses} lost">
								<span class="half left">{#if o.losses}<i class="l" style:width="{(100 * o.losses) / h2hMax}%"></i>{/if}</span>
								<span class="mid" class:tie={o.ties > 0} title={o.ties ? `${o.ties} tied` : undefined}></span>
								<span class="half right">{#if o.wins}<i class="w" style:width="{(100 * o.wins) / h2hMax}%"></i>{/if}</span>
							</span>
							<span class="wlt"><b class="w">{o.wins}</b>–<b class="l">{o.losses}</b>{#if o.ties}<span class="none">–{o.ties}</span>{/if}</span>
						</li>
					{/each}
				</ul>
			{/if}
		</section>
	{/if}

	<!-- ── Capabilities and specs ── -->
	{#if capGroups.length || specRows.length || measured.some((x) => x)}
		<section class="d-sec" id="capabilities">
			<header class="d-head">
				<p class="n">{num('capabilities')}</p>
				<h2>Capabilities and specs</h2>
				{#if members.length > 1}<div class="aside"><Switch bind:checked={onlyDiff} label="Only differences" /></div>{/if}
			</header>
			<p class="d-note lead">As each maker documents it; <span class="mib-dot" aria-hidden="true"></span> marks what Music Intelligence saw in its own experiments. A question mark means unknown.</p>
			<div class="scroll">
				<table class="matrix caps">
					<thead>
						<tr><th></th>{#each members as m (m.model.id)}<th class="name"><a href="/models/{m.model.id}">{m.model.name}</a></th>{/each}</tr>
					</thead>
					{#each capGroups as g (g.id)}
						<tbody>
							<tr class="grp"><th colspan={members.length + 1} scope="colgroup">{g.label}</th></tr>
							{#each g.rows as r (r.id)}
								<tr>
									<th scope="row"><Tip text={r.definition}>{r.label}</Tip></th>
									{#each r.cells as c, i (ids[i])}
										<td>
											{#if c}<span class="mark st-{c.status}" title={SUPPORT_LABEL[c.status]} aria-label={SUPPORT_LABEL[c.status]}></span>{#if c.evidence === 'mib'}<span class="mib-dot" title="Verified by Music Intelligence"></span>{/if}{:else}<span class="mark unknown" aria-label="Unknown"></span>{/if}
										</td>
									{/each}
								</tr>
							{/each}
						</tbody>
					{/each}
					{#if specRows.length || measured.some((x) => x)}
						<tbody>
							<tr class="grp"><th colspan={members.length + 1} scope="colgroup">Specifications</th></tr>
							{#each specRows as sr (sr.id)}
								<tr>
									<th scope="row"><Tip text={sr.definition}>{sr.label}</Tip></th>
									{#each sr.cells as c, i (ids[i])}<td class:text={sr.type === 'text'}>{c ?? '–'}</td>{/each}
								</tr>
							{/each}
							{#if measured.some((x) => x)}
								<tr>
									<th scope="row"><Tip text="Measured by Music Intelligence in the audio each model delivered for its experiments">Delivered format</Tip></th>
									{#each measured as x, i (ids[i])}<td>{x?.format ?? '–'}{#if x}<span class="sub">{x.rate}</span>{/if}</td>{/each}
								</tr>
								<tr>
									<th scope="row"><Tip text="Measured by Music Intelligence: shortest to longest, and the median">Song length</Tip></th>
									{#each measured as x, i (ids[i])}<td>{#if x}<span class="mono">{x.range}</span><span class="sub">median {x.median}</span>{:else}–{/if}</td>{/each}
								</tr>
							{/if}
						</tbody>
					{/if}
				</table>
			</div>
		</section>
	{/if}

	<!-- ── History ── -->
	{#if history.length}
		<section class="d-sec" id="history">
			<header class="d-head">
				<p class="n">{num('history')}</p>
				<h2>History</h2>
			</header>
			<ol class="d-timeline">
				{#each history as e, i (e.date + e.id + i)}
					<li class:future={e.future} class:minor={e.title !== 'released' && e.title !== 'expected'}>
						<span class="d-when">{when(e.date)}</span>
						<span>
							<a href="/models/{e.id}">{e.model}</a>
							{#if e.title === 'released' || e.title === 'expected'}{e.title}{:else}·
								{#if e.url}<a href={e.url} rel="external noopener">{e.title}</a>{:else}{e.title}{/if}{/if}
						</span>
					</li>
				{/each}
			</ol>
		</section>
	{/if}

	<!-- ── Related ── -->
	{#if rivals.length || links.length}
		<section class="d-sec" id="related">
			<header class="d-head">
				<p class="n">{num('related')}</p>
				<h2>Related</h2>
			</header>
			{#if links.length}
				<ul class="d-tiles">
					{#each links as r, i (r.id + i)}
						<li>
							<a href="/models/{r.id}">
								<span class="rk">{r.from} {REL[r.type] ?? r.type}</span>
								<span class="rn"><MakerLogo logo={r.logo} name={r.vendorName} size={28} /><span>{r.name}</span></span>
								{#if r.note}<span class="rs">{r.note}</span>{/if}
							</a>
						</li>
					{/each}
				</ul>
			{/if}
			{#if rivals.length}
				<h3 class="d-grp" class:gap={links.length > 0}>Other families in {familyOf(mainCode!)?.title ?? mainCode}</h3>
				<ul class="d-tiles">
					{#each rivals as rv (rv.href)}
						<li>
							<a href={rv.href}>
								<span class="rk">{rv.n > 1 ? `${rv.n} models` : 'Model'}</span>
								<span class="rn"><MakerLogo logo={rv.best.logo} name={rv.best.vendorName} size={28} /><span>{rv.name}</span></span>
								<span class="rs">Best {rv.best.name !== rv.name ? `${rv.best.name} ` : ''}{Math.round(rv.rating)}{rv.rank ? ` · #${rv.rank}` : ''}</span>
							</a>
						</li>
					{/each}
				</ul>
			{/if}
		</section>
	{/if}

	<p class="d-correct">
		A model family groups the catalog entries that share a <span class="mono">series</span> in their declarations. Something wrong or missing? Edit
		{#each members as m, i (m.model.id)}{i ? ', ' : ''}<a href="{GITHUB_URL}/edit/main/benchmark/models/{m.model.id}.yaml" rel="external noopener" class="mono">{m.model.id}</a>{/each}
		on GitHub.
	</p>
</div>

<style>
	.none {
		color: var(--muted);
	}
	.does {
		display: flex;
		flex-wrap: wrap;
		gap: 2px 14px;
	}
	.d-grp.gap {
		margin-top: 36px;
	}

	/* ── Models ── */
	.members > li {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 140px 190px 120px;
		align-items: center;
		gap: 18px;
		padding: 12px 0;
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
	.acc {
		font-size: 0.76rem;
		color: var(--muted);
	}
	.mr {
		text-align: right;
		font-size: 0.9rem;
		white-space: nowrap;
	}
	.mr .code,
	.bname .code {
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

	/* ── Performance: one scale per benchmark ── */
	.bench + .bench {
		margin-top: 40px;
	}
	.bname {
		display: inline-flex;
		align-items: baseline;
		gap: 8px;
		margin-bottom: 10px;
		font-size: 1.15rem;
		font-weight: 650;
		color: var(--ink);
		text-decoration: none;
	}
	.bname:hover {
		color: var(--c);
	}
	.forest {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.forest li {
		display: grid;
		grid-template-columns: minmax(120px, 220px) minmax(0, 1fr) 52px 40px 40px;
		align-items: center;
		gap: 14px;
		min-height: 38px;
		border-top: 1px solid var(--line);
	}
	.fn {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: var(--ink);
		font-size: 0.92rem;
		text-decoration: none;
	}
	.fn:hover {
		color: var(--c);
	}
	.plot {
		position: relative;
		align-self: stretch;
	}
	.plot i {
		position: absolute;
		top: 50%;
	}
	.plot .ci {
		height: 8px;
		margin-top: -4px;
		border-radius: 4px;
		background: color-mix(in srgb, var(--c) 30%, transparent);
	}
	.plot .pt {
		width: 11px;
		height: 11px;
		margin: -5.5px 0 0 -5.5px;
		border-radius: 50%;
		background: var(--c);
	}
	.fv,
	.fr,
	.fb {
		text-align: right;
		font-family: var(--font-mono);
		font-size: 0.86rem;
	}
	.fv {
		font-weight: 600;
	}
	.fr,
	.fb {
		color: var(--muted);
	}
	.axis {
		display: flex;
		justify-content: space-between;
		margin: 4px 0 0;
		padding: 4px 0 0;
		border-top: 1px solid var(--rule);
		font-family: var(--font-mono);
		font-size: 0.66rem;
		color: var(--muted);
	}

	/* ── Battles ── */
	b.w {
		color: var(--ok);
		font-weight: 600;
	}
	b.l {
		color: var(--bad);
		font-weight: 600;
	}
	.record {
		font-family: var(--font-mono);
		font-size: 0.8rem;
	}
	.scroll {
		overflow-x: auto;
		margin-top: 14px;
	}
	.matrix {
		width: 100%;
		border-collapse: collapse;
		font-size: 0.88rem;
	}
	.matrix th,
	.matrix td {
		padding: 8px 12px;
		border-top: 1px solid var(--line);
		text-align: left;
		vertical-align: top;
	}
	.matrix thead th {
		border-top: 0;
		font-size: 0.82rem;
		font-weight: 600;
		color: var(--ink);
		white-space: nowrap;
	}
	.matrix thead th a {
		color: inherit;
		text-decoration: none;
	}
	.matrix thead th a:hover {
		color: var(--signal-ink);
	}
	.matrix th[scope='row'] {
		font-weight: 400;
		color: var(--ink-2);
		white-space: nowrap;
	}
	.matrix td {
		font-family: var(--font-mono);
		font-size: 0.84rem;
	}
	.matrix td.won {
		color: var(--ok);
		font-weight: 600;
	}
	.matrix td.lost {
		color: var(--bad);
	}
	.matrix td.text {
		font-family: var(--font-sans);
		color: var(--ink-2);
	}
	.matrix .sub {
		display: block;
		font-family: var(--font-sans);
		font-size: 0.76rem;
		color: var(--muted);
	}
	.matrix tr.grp th {
		padding-top: 22px;
		border-top: 0;
		font-family: var(--font-mono);
		font-size: 0.68rem;
		font-weight: 500;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.h2h {
		list-style: none;
		margin: 16px 0 0;
		padding: 0;
	}
	.h2h li {
		display: grid;
		grid-template-columns: minmax(150px, 240px) minmax(0, 1fr) 72px;
		align-items: center;
		gap: 16px;
		min-height: 38px;
		border-top: 1px solid var(--line);
	}
	.orat {
		flex: none;
		margin-left: auto;
		font-size: 0.74rem;
		font-weight: 500;
		color: var(--muted);
	}
	.opp {
		display: flex;
		align-items: center;
		gap: 9px;
		min-width: 0;
		color: var(--ink);
		font-size: 0.92rem;
		text-decoration: none;
	}
	.opp span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.opp:hover span {
		color: var(--signal-ink);
	}
	.dv {
		display: grid;
		grid-template-columns: 1fr 9px 1fr;
		align-items: center;
		height: 100%;
	}
	.half {
		display: flex;
		height: 8px;
	}
	.half.left {
		justify-content: flex-end;
	}
	.half i {
		height: 100%;
	}
	.half i.l {
		border-radius: 4px 0 0 4px;
		background: color-mix(in srgb, var(--bad) 75%, transparent);
	}
	.half i.w {
		border-radius: 0 4px 4px 0;
		background: var(--ok);
	}
	.mid {
		justify-self: center;
		width: 1px;
		height: 22px;
		background: var(--rule);
	}
	.mid.tie {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--muted);
	}
	.wlt {
		text-align: right;
		font-family: var(--font-mono);
		font-size: 0.86rem;
	}

	/* ── Capabilities: a mark per cell ── */
	.caps td {
		font-family: var(--font-sans);
	}
	.mark::before {
		font-weight: 700;
	}
	.mark.st-yes::before {
		content: '✓';
		color: var(--ok);
	}
	.mark.st-partial::before {
		content: '◐';
		color: var(--ok);
	}
	.mark.st-no::before {
		content: '✕';
		font-weight: 400;
		color: var(--muted);
	}
	.mark.st-planned::before {
		content: '○';
		color: var(--signal);
	}
	.mark.unknown::before {
		content: '?';
		font-weight: 400;
		color: var(--line-strong);
	}
	.mib-dot {
		display: inline-block;
		width: 7px;
		height: 7px;
		margin-left: 6px;
		border-radius: 50%;
		background: var(--signal);
		vertical-align: 1px;
	}

	@media (max-width: 760px) {
		.members > li {
			grid-template-columns: minmax(0, 1fr) auto;
			gap: 4px 14px;
		}
		.mw,
		.mdate {
			display: none;
		}
		.forest li {
			grid-template-columns: minmax(0, 1fr) minmax(80px, 1fr) 44px;
			gap: 10px;
		}
		.fr,
		.fb {
			display: none;
		}
		.h2h li {
			grid-template-columns: minmax(0, 1fr) minmax(90px, 1fr) 52px;
			gap: 10px;
		}
	}
</style>
