<script lang="ts">
	import { resultsFor, SCORED_BY, fmtDate } from '#lib/elsewhere.ts';
	import ListenLink from '#lib/components/ListenLink.svelte';
	import { listeningChoices } from '#lib/listening.ts';
	import CatalogCorrect from '#lib/components/CatalogCorrect.svelte';
	import { OFFER_LEVEL, SERVICE_ACCESS, SERVICE_KIND, isDevice, isLocalService, isOnlineService, offerLevel, priceText, serviceHref } from '#lib/api.ts';
	import { PUBLIC_SPEC_URL } from '$app/env/public';
	import { CHECKS, rateText } from '#lib/checks.ts';
	import { formatLine } from '#lib/audioFormat.ts';
	import FamilyChip from '#lib/components/FamilyChip.svelte';
	import ModelDownloads from '#lib/components/ModelDownloads.svelte';
	import LicenceTerms from '#lib/components/LicenceTerms.svelte';
	import PaperRows from '#lib/components/PaperRows.svelte';
	import { PAPERS_PUBLIC } from '#lib/papers.ts';
	import TrainedOn from '#lib/components/TrainedOn.svelte';
	import { DATASETS_PUBLIC, DISCLOSURE, datasetsListed, type Training } from '#lib/datasets.ts';
	// A model's profile: what it is and how to get it (facts), what it can do
	// (capabilities, with where each claim comes from), what it is (specs, and
	// what Music Intelligence measured in the audio it received), how it did (ratings and
	// head-to-head), how Music Intelligence runs it (variants), what judges say about using it
	// (counts, kept apart from the results), its history, its neighbours and its
	// resources. Unknown stays unknown: nothing left out is shown as missing.
	import Seo from '#lib/components/Seo.svelte';
	import { page } from '$app/state';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import WeightsBadge from '#lib/components/WeightsBadge.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import { ToggleGroup } from '@ark-ui/svelte/toggle-group';
	import { Toggle } from '@ark-ui/svelte/toggle';
	import SourceLinks from '#lib/components/SourceLinks.svelte';
	import SectionBar from '#lib/components/SectionBar.svelte';
	import {
		ACCESS_LABEL,
		ApiError,
		FIXED_LENGTH,
		isNew,
		newTip,
		STATUS_LABEL,
		SUPPORT_LABEL,
		TERM_LABEL,
		LICENCE_KIND,
		type TermAnswer,
		type ModelTerms,
		api,
		durationText,
		featureState,
		seriesHref,
		mibEvidence,
		specClaim,
		specText,
		variantAnchor,
		type Access,
		type CatalogEntry,
		type CatalogStatus,
		type Community,
		type InterestStatus,
		type Support,
		type System
	} from '#lib/api.ts';

	let { data } = $props();
	const m = $derived(data.model);
	const meta = $derived(m.meta as Record<string, any>);
	const prof = $derived(data.profile);
	const many = $derived(m.variants.length > 1);
	const label = (s: System) => s.variant ?? 'Default';
	const byId = $derived(Object.fromEntries(m.variants.map((s) => [s.id, s])));
	const sm = (s: System) => s.meta as Record<string, any>;
	const fixedLength = $derived(m.variants.length > 0 && m.variants.every((s) => sm(s).duration === 'requested'));
	const rating = (v: number | null | undefined) => (v != null ? Math.round(v) : '–');
	const KIND: Record<string, string> = { model: 'Model', library: 'Library' };
	/** What it does: the families it covers, linked to the catalog. */
	const familyCodes = $derived((meta.capabilities ?? []) as string[]);
	const does = $derived(familyCodes.map((c) => data.allFamilies.find((f) => f.code === c)).filter((f) => !!f));
	const status = $derived<CatalogStatus>((meta.status as CatalogStatus | undefined) ?? (m.weights === 'announced' ? 'announced' : 'available'));
	const access = $derived((meta.access ?? []) as Access[]);
	const training = $derived(meta.training as Training | undefined);

	// ── Capabilities ─────────────────────────────────────────────
	/** The registry's features that apply to what it does (all, if it declares no family). */
	const relevant = (fams: string[]) => !familyCodes.length || fams.some((f) => familyCodes.includes(f));
	const verifiedBy = $derived(mibEvidence(prof));
	type Row = { id: string; label: string; definition: string; status: Support; evidence: string; note?: string; source?: string; tip: string };
	const capGroups = $derived.by(() => {
		const features = (meta.features ?? {}) as Record<string, any>;
		return data.registry.groups
			.map((g) => {
				const rows: Row[] = [];
				const unknown: { id: string; label: string; definition: string }[] = [];
				for (const f of data.registry.features) {
					if (f.group !== g.id || !(relevant(f.families) || features[f.id] != null)) continue;
					const st = featureState(features, verifiedBy, f.id);
					if (!st) {
						unknown.push(f);
						continue;
					}
					const tip = [f.definition, st.note, st.mib ? `Verified by Music Intelligence: ${st.mib.join(', ')}.` : ''].filter(Boolean).join(' ');
					rows.push({ ...f, ...st, tip });
				}
				return { ...g, rows, unknown };
			})
			.filter((g) => g.rows.length || g.unknown.length);
	});
	const capCounts = $derived.by(() => {
		let known = 0,
			total = 0,
			mib = 0;
		for (const g of capGroups) {
			known += g.rows.length;
			total += g.rows.length + g.unknown.length;
			mib += g.rows.filter((r) => r.evidence === 'mib').length;
		}
		return { known, total, mib };
	});
	const EVIDENCE: Record<string, string> = { mib: 'Verified by Music Intelligence', maker: 'Maker', community: 'Community' };

	// ── Specs ────────────────────────────────────────────────────
	const specRows = $derived.by(() => {
		const specs = (meta.specs ?? {}) as Record<string, any>;
		return data.registry.specs
			.filter((c) => specs[c.id] != null)
			.map((c) => {
				const s = specClaim(specs[c.id])!;
				return { ...c, text: specText(c, s.value), note: s.note, source: s.source, long: c.type === 'text' && String(s.value).length > 60 };
			});
	});
	const hz = (r: number) => `${+(r / 1000).toFixed(1)} kHz`;
	const channels = (c: number[]) => c.map((n) => (n === 1 ? 'mono' : n === 2 ? 'stereo' : `${n} channels`)).join(', ');

	// ── Benchmarks ───────────────────────────────────────────────
	const rated = $derived(data.families.some((p) => p.row.rating != null));
	const evaluation = $derived(
		m.variants.length === 0
			? { key: 'none', text: 'Not benchmarked yet' }
			: rated
				? { key: 'rated', text: `Rated in ${new Set(data.families.map((p) => p.code)).size} benchmark${new Set(data.families.map((p) => p.code)).size === 1 ? '' : 's'}` }
				: { key: 'progress', text: 'Being benchmarked: no ratings yet' }
	);
	const areaOf = (code: string) => data.allFamilies.find((f) => f.code === code)?.area ?? 'create';
	/**
	 * Where a rating stands in its benchmark: every other rated model's rating from the
	 * catalog as faint dots, on a round scale wide enough for this model's interval.
	 */
	const standingOf = (code: string, row: { rating?: number | null; ci_low?: number | null; ci_high?: number | null }) => {
		const field = data.catalog.filter((e) => e.id !== m.id && e.ratings?.[code]).map((e) => e.ratings[code].rating);
		const vals = [...field, row.ci_low ?? row.rating, row.ci_high ?? row.rating].filter((v): v is number => v != null);
		const span = Math.max(...vals) - Math.min(...vals);
		const step = span > 900 ? 200 : span > 400 ? 100 : 50;
		const lo = Math.floor((Math.min(...vals) - 10) / step) * step;
		const hi = Math.ceil((Math.max(...vals) + 10) / step) * step;
		const ticks: number[] = [];
		for (let t = lo; t <= hi; t += step) ticks.push(t);
		return { field, ticks, count: field.length + 1, x: (v: number) => ((v - lo) / (hi - lo || 1)) * 100 };
	};
	/** Task rows that belong to no benchmark shown above (a variant without a pooled rating). */
	const looseTasks = $derived(data.placements.filter((t) => !data.families.some((p) => p.slug === t.familySlug && p.system === t.system)));

	/**
	 * Opponents by their own rating, best first, on the benchmark where this
	 * model's battles were held (its most-judged one, falling back to the
	 * others); opponents without a rating there follow, most battles first.
	 */
	const h2hCodes = $derived([...data.families].sort((a, b) => (b.row.battles ?? 0) - (a.row.battles ?? 0)).map((p) => p.code));
	const catalogById = $derived(new Map(data.catalog.map((e: CatalogEntry) => [e.id, e])));
	const oppRating = (id: string): number | null => {
		const e = catalogById.get(id);
		for (const c of h2hCodes) if (e?.ratings?.[c]) return e.ratings[c].rating;
		return null;
	};
	const h2h = $derived(
		prof.headToHead
			.filter((o) => o.wins + o.losses + o.ties > 0)
			.map((o) => ({ ...o, rating: oppRating(o.id) }))
			.sort((a, b) => (b.rating ?? -Infinity) - (a.rating ?? -Infinity) || b.wins + b.losses + b.ties - (a.wins + a.losses + a.ties))
	);
	const h2hTotal = $derived(h2h.reduce((a, o) => ({ w: a.w + o.wins, l: a.l + o.losses, t: a.t + o.ties }), { w: 0, l: 0, t: 0 }));
	const pct = (n: number, o: { wins: number; losses: number; ties: number }) => (100 * n) / (o.wins + o.losses + o.ties);

	// ── Community ────────────────────────────────────────────────
	let community = $state<Community | null>(null);
	const comm = $derived(community ?? prof.community);
	const person = $derived(page.data.me?.kind === 'person');
	let saving = $state(false);
	let commError = $state('');
	async function setInterest(next: { status?: InterestStatus | null; request?: boolean }) {
		const cur = comm.mine ?? { status: null, request: false };
		saving = true;
		commError = '';
		try {
			community = await api<Community>(`/models/${m.id}/interest`, {
				method: 'PUT',
				json: { status: next.status !== undefined ? next.status : cur.status, request: next.request ?? cur.request }
			});
		} catch (e) {
			commError = e instanceof ApiError ? e.message : 'Could not save.';
		} finally {
			saving = false;
		}
	}
	const INTEREST: { id: InterestStatus; label: string; count: (c: Community) => number }[] = [
		{ id: 'using', label: 'I use it', count: (c) => c.using },
		{ id: 'tried', label: 'I’ve tried it', count: (c) => c.tried },
		{ id: 'want', label: 'I want to try it', count: (c) => c.want }
	];

	// ── History ──────────────────────────────────────────────────
	const MONTHS = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];
	/** "2026-09-04" → "4 September 2026", "2026-09" → "September 2026", "2026-Q4" → "Q4 2026". */
	function when(d: string): string {
		const [y, p, day] = d.split('-');
		if (!p) return y;
		if (!/^\d+$/.test(p)) return `${p} ${y}`;
		return `${day ? +day + ' ' : ''}${MONTHS[+p - 1]} ${y}`;
	}
	const history = $derived.by(() => {
		const out: { date: string; title: string; url?: string; future?: boolean }[] = [];
		if (meta.released) out.push({ date: meta.released, title: 'Released' });
		if (meta.expected && status === 'announced') out.push({ date: meta.expected, title: 'Expected release', future: true });
		for (const e of (meta.events ?? []) as { date: string; title: string; url?: string }[]) out.push(e);
		return out.sort((a, b) => b.date.localeCompare(a.date));
	});

	// ── Related ──────────────────────────────────────────────────
	const REL: Record<string, string> = {
		succeeds: 'Succeeds',
		'succeeded-by': 'Succeeded by',
		'based-on': 'Based on',
		'basis-for': 'Basis for',
		uses: 'Uses',
		'used-by': 'Used by',
		'alternative-to': 'Alternative to'
	};
	/** The best-rated other entries on its main benchmark. */
	const alternatives = $derived.by(() => {
		const code = familyCodes[0];
		if (!code) return [];
		const skip = new Set([m.id, ...data.siblings.map((e) => e.id), ...prof.relations.map((r) => r.id)]);
		return data.catalog
			.filter((e: CatalogEntry) => !skip.has(e.id) && e.ratings[code])
			.sort((a: CatalogEntry, b: CatalogEntry) => b.ratings[code].rating - a.ratings[code].rating)
			.slice(0, 4);
	});
	const altFamily = $derived(data.allFamilies.find((f) => f.code === familyCodes[0]));

	// ── Resources ────────────────────────────────────────────────
	const LINK_TYPE: Record<string, string> = {
		docs: 'Documentation',
		paper: 'Paper',
		repo: 'Code',
		weights: 'Weights',
		'model-card': 'Model card',
		demo: 'Demo',
		terms: 'Terms',
		pricing: 'Pricing',
		community: 'Community',
		other: 'Link'
	};
	// The website first, then the declared links, each address once: a declared
	// link that repeats the website keeps its own, more telling label.
	const links = $derived.by(() => {
		const declared = (meta.links ?? []) as { url: string; label?: string; type?: string }[];
		const all = [...(meta.url && !declared.some((l) => l.url === meta.url) ? [{ url: meta.url as string, label: 'Website', type: '' }] : []), ...declared];
		return all
			.filter((l, i) => all.findIndex((o) => o.url === l.url) === i)
			.map((l) => ({ ...l, host: (() => { try { return new URL(l.url).hostname.replace(/^www\./, ''); } catch { return l.url; } })() }));
	});

	// The section bar: every section this model has, numbered in order.
	// Where other people's benchmarks placed it: their numbers, never mixed with ours.
	const elsewhere = $derived(resultsFor(m.id));
	const sections = $derived(
		(
			[
				['benchmarks', 'Performance', true],
				['elsewhere', 'Elsewhere', elsewhere.length > 0],
				['capabilities', 'Capabilities', capGroups.length > 0],
				['services', 'Where to use it', data.services.length > 0],
				['specs', 'Specs', specRows.length > 0 || prof.observed.length > 0],
				['variants', many ? 'Variants' : 'How Music Intelligence runs it', m.variants.length > 0],
				['weights', 'Weights', (meta.downloads ?? []).length > 0],
				['training', 'Trained on', !!training],
				['licence', 'Licence', !!meta.terms],
				['papers', 'Papers', data.papers.length > 0],
				['around', 'Around it', true]
			] as [string, string, boolean][]
		).filter((s) => s[2])
	);
	const num = (id: string) => String(sections.findIndex(([s]) => s === id) + 1).padStart(2, '0');

	// ── The verdict: its best rating, where it stands ────────────
	const best = $derived([...data.families].filter((p) => p.row.rating != null).sort((a, b) => (b.row.rating ?? 0) - (a.row.rating ?? 0))[0] ?? null);
	const bestSt = $derived(best ? standingOf(best.code, best.row) : null);
	const h2hMax = $derived(Math.max(1, ...h2h.map((o) => Math.max(o.wins, o.losses))));

	// ── Datasheet ────────────────────────────────────────────────
	const RIGHTS_TEXT: Record<string, string> = { yes: 'Allowed', 'paid-plans': 'On paid plans', no: 'Not allowed', unknown: 'Unclear' };
	/** The variants whose takes went through the technical checks. */
	const checked = $derived(prof.observed.filter((o) => o.checked > 0));
	const keySpec = $derived(specRows.find((r) => r.id === 'max-duration') ?? null);

	// ── Related, as one list of tiles ────────────────────────────
	const related = $derived([
		...prof.relations.map((r) => ({ id: r.id, kind: REL[r.type] ?? r.type, name: r.name, logo: r.logo, maker: r.vendorName, sub: r.note ?? '' })),
		...data.siblings.map((e) => ({ id: e.id, kind: 'Same family', name: e.name, logo: e.logo, maker: e.vendorName, sub: `${STATUS_LABEL[e.status]}${e.meta.released ? ` · ${when(String(e.meta.released))}` : ''}` })),
		...alternatives.map((e) => ({
			id: e.id,
			kind: `Rated in ${altFamily?.title ?? familyCodes[0]}`,
			name: e.name,
			logo: e.logo,
			maker: e.vendorName,
			sub: `${Math.round(e.ratings[familyCodes[0]].rating)}${e.ratings[familyCodes[0]].rank ? ` · #${e.ratings[familyCodes[0]].rank}` : ''}`
		}))
	]);

	// ── At a glance ──────────────────────────────────────────────
	/** The few answers people come for: how good, may I use it, how to get it, one key spec. */
	const glance = $derived.by(() => {
		const out: { label: string; value: string; sub?: string; href: string; tone?: string }[] = [];
		const best = [...data.families].filter((p) => p.row.rating != null).sort((a, b) => (b.row.rating ?? 0) - (a.row.rating ?? 0))[0];
		if (best) out.push({ label: 'Best rating', value: String(rating(best.row.rating)), sub: `${best.row.rank ? `#${best.row.rank} in ` : ''}${best.title}`, href: '#benchmarks' });
		else out.push({ label: 'Rating', value: m.variants.length ? 'Not yet' : 'Not benchmarked', sub: m.variants.length ? 'After its first counted battles' : 'Ask Music Intelligence to run it', href: m.variants.length ? '#benchmarks' : '#community' });
		const terms = meta.terms as ModelTerms | undefined;
		const out_ = terms?.uses.find((u) => u.id === 'outputs-commercial');
		const RIGHTS: Record<string, TermAnswer> = { yes: 'yes', 'paid-plans': 'conditions', no: 'no', unknown: 'unclear' };
		const ans: TermAnswer | undefined = out_?.answer ?? (meta.rights?.commercial ? RIGHTS[meta.rights.commercial] : undefined);
		if (ans)
			out.push({
				label: 'Commercial use of outputs',
				value: meta.rights?.commercial === 'paid-plans' && !out_ ? 'On paid plans' : TERM_LABEL[ans].text,
				sub: terms ? `${LICENCE_KIND[terms.licence.kind]} licence`.replace('Maker’s own licence licence', 'Maker’s own licence') : 'Per its terms',
				href: terms ? '#licence' : '#facts',
				tone: ans === 'yes' || ans === 'conditions' ? 'good' : ans === 'no' || ans === 'ask' ? 'bad' : ''
			});
		if (access.length)
			out.push({
				label: 'Ways to use it',
				value: access.slice(0, 2).map((a) => ACCESS_LABEL[a] ?? a).join(' · '),
				sub: meta.downloads?.length ? `${meta.downloads.length} download${meta.downloads.length === 1 ? '' : 's'} listed` : meta.pricing ? (meta.pricing.summary ?? (meta.pricing.free ? 'Free' : 'Paid')) : access.length > 2 ? `+${access.length - 2} more` : undefined,
				href: meta.downloads?.length ? '#weights' : '#facts'
			});
		const key = specRows.find((r) => r.id === 'max-duration') ?? specRows.find((r) => !r.long);
		if (key) out.push({ label: key.label, value: key.text, href: '#specs' });
		else if (meta.released) out.push({ label: 'Released', value: when(meta.released), href: '#history' });
		return out.slice(0, 4);
	});

	const ld = $derived([
		{
			'@context': 'https://schema.org',
			'@type': 'SoftwareApplication',
			name: m.name,
			applicationCategory: 'MultimediaApplication',
			...(meta.description ? { description: meta.description } : {}),
			url: page.url.origin + page.url.pathname,
			...(meta.url ? { sameAs: meta.url } : {}),
			...(meta.released ? { datePublished: meta.released } : {}),
			...(meta.licence ? { license: meta.licence } : {}),
			...((meta.logo ?? data.vendor.meta.logo) ? { image: `${page.url.origin}/logos/${meta.logo ?? data.vendor.meta.logo}` } : {}),
			...(meta.updated ? { dateModified: String(meta.updated).slice(0, 10) } : {}),
			...(capGroups.length
				? { featureList: capGroups.flatMap((g) => g.rows.filter((r) => r.status === 'yes').map((r) => r.label)).join(', ') }
				: {}),
			author: { '@type': 'Organization', name: data.vendor.name, url: page.url.origin + `/vendors/${data.vendor.id}` }
		},
		{
			'@context': 'https://schema.org',
			'@type': 'BreadcrumbList',
			itemListElement: [
				{ '@type': 'ListItem', position: 1, name: 'Models', item: page.url.origin + '/models' },
				{ '@type': 'ListItem', position: 2, name: data.vendor.name, item: page.url.origin + `/vendors/${data.vendor.id}` },
				{ '@type': 'ListItem', position: 3, name: m.name, item: page.url.origin + page.url.pathname }
			]
		}
	]);
</script>

<Seo
	title="{m.name} by {data.vendor.name}"
	description={meta.description ??
		`${m.name}, a music AI ${(KIND[meta.kind ?? 'model'] ?? 'model').toLowerCase()} by ${data.vendor.name}: what it can do, its versions and its blind benchmark ratings.`}
	image="/og/models/{m.id}.png"
	imageAlt="{m.name} by {data.vendor.name} on Music Intelligence"
	jsonld={ld}
/>

<div class="wrap d-page">
	<!-- ── Identity, and the verdict beside it ── -->
	<header class="d-hero">
		<div class="who">
			<p class="d-kicker">
				<span>{KIND[meta.kind ?? 'model'] ?? 'Model'}</span><a href="/vendors/{data.vendor.id}">{data.vendor.name}</a>{#if meta.series}<a href={seriesHref(meta.series)}>{meta.series} family</a>{/if}
			</p>
			<div class="d-titled">
				<MakerLogo logo={meta.logo ?? data.vendor.meta.logo} name={data.vendor.name} size={64} />
				<h1>{m.name}</h1>
			</div>
			<div class="d-flags">
				<WeightsBadge weights={m.weights} full planned={status === 'announced'} />
				{#if status !== 'available'}<span class="d-flag" class:hi={status === 'preview' || status === 'announced'}>{STATUS_LABEL[status] ?? status}</span>{/if}
				{#if meta.released && status === 'available' && isNew(meta.released)}<Tip text={newTip(meta.released)}><span class="d-flag hi">New</span></Tip>{/if}
				{#if fixedLength}<Tip text={FIXED_LENGTH}><span class="d-flag">Fixed length</span></Tip>{/if}
			</div>
			{#if meta.description}<p class="d-desc">{meta.description}</p>{/if}
			<div class="d-actions">
				<ListenLink choices={listeningChoices(data.listening, [m])} label="Listen blind" />
				<a class="btn btn-primary" href="/compare?m={m.id}">Compare with others</a>
				<a class="d-link" href="#community">{comm.mine?.status ? 'Your status: ' + INTEREST.find((i) => i.id === comm.mine?.status)?.label : 'Used it? Say so →'}</a>
			</div>
		</div>

		<a class="d-verdict {best ? `tone-${areaOf(best.code)}` : 'quiet'}" href="#benchmarks">
			{#if best && bestSt}
				<span class="d-v-k mono">{best.code} · {best.title}</span>
				<span class="d-v-n">{rating(best.row.rating)}</span>
				<span class="d-v-place">{#if best.row.rank}<b>#{best.row.rank}</b> of {bestSt.count} rated models{:else}Not ranked yet{/if}</span>
				<span class="d-strip small" aria-hidden="true">
					{#each bestSt.field as v, k (k)}<i class="o" style:left="{bestSt.x(v)}%"></i>{/each}
					{#if best.row.ci_low != null && best.row.ci_high != null}<i class="ci" style:left="{bestSt.x(best.row.ci_low)}%" style:width="{bestSt.x(best.row.ci_high) - bestSt.x(best.row.ci_low)}%"></i>{/if}
					<i class="me" style:left="{bestSt.x(best.row.rating!)}%"></i>
				</span>
				<span class="d-v-sub">{best.row.battles} blind battles{best.row.ci_low != null ? ` · 95% interval ${rating(best.row.ci_low)}–${rating(best.row.ci_high)}` : ''}</span>
			{:else}
				<span class="d-v-k mono">{evaluation.text}</span>
				<span class="d-v-none">Not rated</span>
				<span class="d-v-sub">
					{m.variants.length ? 'In Music Intelligence’s experiments: its rating appears after its first counted battles.' : `Music Intelligence has not run it yet.${comm.requests ? ` ${comm.requests} asked for it.` : ''}`}
				</span>
			{/if}
		</a>
	</header>

	<!-- ── Datasheet: the facts as a hairline grid ── -->
	<dl class="d-sheet" id="facts">
		<div><dt>Maker</dt><dd><a href="/vendors/{data.vendor.id}">{data.vendor.name}</a></dd></div>
		{#if does.length}
			<div><dt>What it does</dt><dd class="does">{#each does as f (f!.code)}<FamilyChip family={f!} />{/each}</dd></div>
		{/if}
		<div>
			<dt>Status</dt>
			<dd>
				{STATUS_LABEL[status] ?? status}{#if meta.released && status !== 'announced'}<span class="sub">Released {when(meta.released)}</span>{/if}{#if meta.expected && status === 'announced'}<span class="sub">Expected {when(meta.expected)}</span>{/if}
			</dd>
		</div>
		{#if meta.rights}
			<div>
				<dt>Commercial use</dt>
				<dd class="rights r-{meta.rights.commercial}">
					{RIGHTS_TEXT[meta.rights.commercial] ?? '–'}{#if meta.rights.note}<Tip text={meta.rights.note}><span class="info" aria-label="Details">i</span></Tip>{/if}
					{#if meta.rights.source}<a class="sub" href={meta.rights.source} rel="external noopener">Source ↗</a>{/if}
				</dd>
			</div>
		{/if}
		{#if meta.terms || meta.licence}
			<div>
				<dt>Licence</dt>
				<dd>
					{#if meta.terms}<Tip text={meta.licence ?? ''}>{meta.terms.licence.name}</Tip><a class="sub" href="#licence">What it allows</a>{:else}{meta.licence}{/if}
				</dd>
			</div>
		{/if}
		{#if training}
			<div class:private={!DATASETS_PUBLIC}><dt>Training data</dt><dd>{DISCLOSURE[training.disclosure].label}<a class="sub" href="#training">What it was trained on</a></dd></div>
		{:else if datasetsListed(data.counts?.datasets) && (meta.kind ?? 'model') === 'model'}
			<div class:private={!DATASETS_PUBLIC}><dt>Training data</dt><dd>Not checked yet</dd></div>
		{/if}
		{#if meta.pricing}
			<div>
				<dt>Price</dt>
				<dd>
					{meta.pricing.summary ?? (meta.pricing.free ? 'Free' : 'Paid')}
					<span class="sub">As of {when(meta.pricing.as_of)}{#if meta.pricing.source}{' · '}<a href={meta.pricing.source} rel="external noopener">source ↗</a>{/if}</span>
				</dd>
			</div>
		{/if}
		{#if access.length}
			<div><dt>Ways to use it</dt><dd>{access.map((a) => ACCESS_LABEL[a] ?? a).join(', ')}</dd></div>
		{/if}
		{#if keySpec}
			<div><dt>{keySpec.label}</dt><dd>{keySpec.text}</dd></div>
		{/if}
		{#if meta.url}
			<div><dt>Website</dt><dd><a href={meta.url} rel="external noopener">{meta.url.replace(/^https?:\/\/(www\.)?/, '').replace(/\/$/, '')} ↗</a></dd></div>
		{/if}
	</dl>

	<SectionBar {sections} />

	<!-- ── Performance ── -->
	<section class="d-sec" id="benchmarks">
		<header class="d-head">
			<p class="n mono">{num('benchmarks')}</p>
			<h2>Performance</h2>
			<p class="aside">Blind listening battles, people’s votes only.</p>
		</header>
		{#if m.variants.length === 0}
			<p class="empty">
				Music Intelligence has not benchmarked {m.name} yet.{#if comm.requests}{' '}{comm.requests} judge{comm.requests === 1 ? ' has' : 's have'} asked for it.{/if}
				<a href="#community">Ask for it →</a>
			</p>
		{:else if data.families.length === 0 && data.placements.length === 0}
			<p class="empty">In Music Intelligence’s experiments, but no ratings yet: they appear after its first counted battles.</p>
		{:else}
			{#each data.families as p (p.code + p.system)}
				{@const sc = standingOf(p.code, p.row)}
				{@const r = p.row}
				{@const tasks = data.placements.filter((t) => t.familySlug === p.slug && t.system === p.system)}
				<div class="standing tone-{areaOf(p.code)}">
					<div class="sh">
						<a class="sname" href="/benchmarks/{p.slug}#ranking"><span class="code">{p.code}</span>{p.title}</a>
						{#if many}<a class="svar mono" href="#{variantAnchor(p.system)}">{label(byId[p.system])}</a>{/if}
						<span class="splace">{#if r.rank}<b>#{r.rank}</b> of {sc.count}{:else}not ranked yet{/if}</span>
						<span class="srating">{rating(r.rating)}</span>
					</div>
					{#if r.rating != null}
						<div class="d-strip" role="img" aria-label="Rating {rating(r.rating)}{r.ci_low != null ? `, 95% interval ${rating(r.ci_low)} to ${rating(r.ci_high)}` : ''}, among {sc.count} rated models">
							{#each sc.ticks as t (t)}<i class="tk" style:left="{sc.x(t)}%"></i>{/each}
							{#each sc.field as v, k (k)}<i class="o" style:left="{sc.x(v)}%"></i>{/each}
							{#if r.ci_low != null && r.ci_high != null}<i class="ci" style:left="{sc.x(r.ci_low)}%" style:width="{sc.x(r.ci_high) - sc.x(r.ci_low)}%"></i>{/if}
							<i class="me" style:left="{sc.x(r.rating)}%"></i>
						</div>
						<div class="d-scale" aria-hidden="true">
							{#each sc.ticks as t, k (t)}{#if k % 2 === 0 || sc.ticks.length < 7}<span style:left="{sc.x(t)}%">{t}</span>{/if}{/each}
						</div>
					{/if}
					<p class="smeta">
						{#if r.ci_low != null}95% interval <span class="mono">{rating(r.ci_low)}–{rating(r.ci_high)}</span>{' · '}{/if}<span class="mono">{r.battles}</span> battles{#if r.rank_low != null && r.rank_low !== r.rank_high}{' · could rank '}<span class="mono">{r.rank_low}–{r.rank_high}</span>{/if}{#if r.rating != null}. Grey dots: the other rated models.{/if}
					</p>
					{#if tasks.length}
						<ul class="tasks">
							{#each tasks as t (t.experiment)}
								<li>
									<a href="/benchmarks/{t.familySlug}#tasks">{t.task}</a>
									<span class="tbar" aria-hidden="true">
										{#if t.row.ci_low != null && t.row.ci_high != null}<i class="ci" style:left="{sc.x(t.row.ci_low)}%" style:width="{sc.x(t.row.ci_high) - sc.x(t.row.ci_low)}%"></i>{/if}
										{#if t.row.rating != null}<i class="me" style:left="{sc.x(t.row.rating)}%"></i>{/if}
									</span>
									<span class="mono muted">{t.row.rank ? `#${t.row.rank}` : '–'}</span>
									<span class="mono strong">{rating(t.row.rating)}</span>
									<span class="mono muted">{t.row.battles}</span>
								</li>
							{/each}
						</ul>
					{/if}
				</div>
			{/each}
			{#if looseTasks.length}
				<ul class="tasks loose">
					{#each looseTasks as t (t.experiment + t.system)}
						<li>
							<a href="/benchmarks/{t.familySlug}#tasks">{t.task}{#if many}<span class="muted"> · {label(byId[t.system])}</span>{/if}</a>
							<span class="tbar"></span>
							<span class="mono muted">{t.row.rank ? `#${t.row.rank}` : '–'}</span>
							<span class="mono strong">{rating(t.row.rating)}</span>
							<span class="mono muted">{t.row.battles}</span>
						</li>
					{/each}
				</ul>
			{/if}
		{/if}

		{#if h2h.length}
			<div class="h2h-head">
				<h3>Head to head</h3>
				<p class="record mono"><b class="w">{h2hTotal.w} won</b> · <b class="l">{h2hTotal.l} lost</b> · {h2hTotal.t} tied</p>
			</div>
			<p class="d-note">Its counted battles against each model, strongest rated first: losses to the left, wins to the right. Few battles say little; the rating weighs them all together.</p>
			<ul class="h2h">
				{#each h2h as o (o.id)}
					<li>
						<a class="opp" href={o.model ? `/models/${o.id}` : `/systems/${o.id}`}>
							<MakerLogo logo={o.logo} name={o.name} size={22} />
							<span>{o.name}</span>
							{#if o.rating != null}<b class="orat mono" title="Its rating">{Math.round(o.rating)}</b>{/if}
						</a>
						<span class="dv" role="img" aria-label="{o.wins} won, {o.ties} tied, {o.losses} lost">
							<span class="half left">{#if o.losses}<i class="l" style:width="{(100 * o.losses) / h2hMax}%"></i>{/if}</span>
							<span class="mid" class:tie={o.ties > 0} title={o.ties ? `${o.ties} tied` : undefined}></span>
							<span class="half right">{#if o.wins}<i class="w" style:width="{(100 * o.wins) / h2hMax}%"></i>{/if}</span>
						</span>
						<span class="wlt mono"><b class="w">{o.wins}</b>–<b class="l">{o.losses}</b>{#if o.ties}<span class="muted">–{o.ties}</span>{/if}</span>
						{#if o.model}<a class="vs" href="/compare?m={m.id},{o.id}" title="Compare {m.name} with {o.name}">Compare</a>{:else}<span></span>{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</section>

	<!-- ── Other people's benchmarks ── -->
	{#if elsewhere.length}
		<section class="d-sec" id="elsewhere">
			<header class="d-head">
				<p class="n mono">{num('elsewhere')}</p>
				<h2>Elsewhere</h2>
				<p class="aside">Other benchmarks’ published results, as they report them. <a href="/benchmarks/elsewhere">All of them →</a></p>
			</header>
			<ul class="else">
				{#each elsewhere as x (x.entry.id + x.board.label)}
					<li>
						<span class="eb">
							<a href="/benchmarks/elsewhere#{x.entry.id}">{x.entry.name}</a>
							<span class="el">{x.board.label}{x.row.name.toLowerCase() !== m.name.toLowerCase() ? ` · as “${x.row.name}”` : ''}</span>
						</span>
						<span class="ep" aria-label="Rank {x.rank} of {x.of}"><b>{x.rank}</b><span>of {x.of}</span></span>
						<span class="epos" aria-hidden="true">
							{#each Array(x.of) as _, k (k)}<i class:me={k + 1 === x.rank}></i>{/each}
						</span>
						<span class="es"><b class="mono">{x.row.score}</b> <span>{x.board.metric}{x.board.unit === 'score' ? '' : x.board.unit === '%' ? ', %' : `, ${x.board.unit}`}</span></span>
						<span class="ew mono">{x.entry.scoredBy.map((s) => SCORED_BY[s]).join(' + ')} · {fmtDate(x.board.date)}{#if x.row.own} · <span class="own">its makers’ own model</span>{/if}</span>
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	<!-- ── Capabilities ── -->
	{#if capGroups.length}
		<section class="d-sec" id="capabilities">
			<header class="d-head">
				<p class="n mono">{num('capabilities')}</p>
				<h2>Capabilities</h2>
				<p class="aside">
					<b>{capCounts.known}</b> of {capCounts.total} known{#if capCounts.mib}{' · '}<span class="mib-dot" aria-hidden="true"></span><b>{capCounts.mib}</b> verified by Music Intelligence{/if}
				</p>
			</header>
			<p class="d-note lead">Claims come from the maker unless marked. A question mark means unknown, not missing.</p>
			<div class="capgrid">
				{#each capGroups as g (g.id)}
					<div class="capgroup">
						<h3 class="mono d-grp">{g.label}</h3>
						<ul class="caps">
							{#each g.rows as r (r.id)}
								<li class="st-{r.status}">
									<span class="mark" aria-label={SUPPORT_LABEL[r.status]}></span>
									<span class="cl"><Tip text={r.tip}>{r.label}</Tip>{#if r.note}<span class="cnote">{r.note}</span>{/if}</span>
									{#if r.evidence === 'mib'}<span class="mib-dot" title="Verified by Music Intelligence"></span>{:else if r.evidence !== 'maker'}<span class="ev">{EVIDENCE[r.evidence] ?? r.evidence}</span>{/if}
								</li>
							{/each}
							{#each g.unknown as u (u.id)}
								<li class="unknown"><span class="mark" aria-label="Unknown"></span><span class="cl"><Tip text={u.definition}>{u.label}</Tip></span></li>
							{/each}
						</ul>
					</div>
				{/each}
			</div>
		</section>
	{/if}

	<!-- ── Where to use it ── -->
	{#if data.services.length}
		<section class="d-sec" id="services">
			<header class="d-head">
				<p class="n mono">{num('services')}</p>
				<h2>Where to use it</h2>
				<p class="aside"><a href="/services">All services</a> · <a href="/apps">All apps</a></p>
			</header>
			<p class="d-note lead">Where Music Intelligence has checked that {m.name} is offered, with the price as stated. Others may offer it too.</p>
			{#each [{ h: 'Online', list: data.services.filter(isOnlineService) }, { h: 'Apps you install', list: data.services.filter(isLocalService) }, { h: 'Hardware', list: data.services.filter(isDevice) }].filter((g) => g.list.length) as g (g.h)}
				<h3 class="mono d-grp">{g.h}</h3>
				<ul class="offers">
					{#each g.list as sv (sv.id)}
						{@const st = offerLevel(sv.offer, sv.testedBy)}
						<li class:gone={st === 'removed'}>
							<a class="svc" href={serviceHref(sv)}>
								<MakerLogo logo={sv.logo} name={sv.name} size={32} />
								<span class="svc-t"><span class="svc-n">{sv.name}</span><span class="svc-k">{sv.kinds.includes('official') ? 'Maker’s own' : sv.kinds.map((k) => SERVICE_KIND[k].label).join(', ')}</span></span>
							</a>
							<span class="svc-a mono">{(sv.offer.access ?? sv.access).map((a) => SERVICE_ACCESS[a]).join(' · ')}</span>
							<span class="svc-p">
								{#if sv.offer.price}{priceText(sv.offer.price)}{#if sv.offer.price.note}<span class="svc-pn">{sv.offer.price.note}</span>{/if}{:else if sv.free}Free{:else if !sv.kinds.includes('official')}<span class="muted">Price not recorded</span>{/if}
							</span>
							<Tip text={st === 'tested' ? `Music Intelligence generates it here: ${sv.testedBy.join(', ')}` : OFFER_LEVEL[st].tip}><span class="lvl {st}">{OFFER_LEVEL[st].label}</span></Tip>
							<a class="go" href={sv.offer.url ?? sv.offer.source} rel="external noopener" title={sv.offer.name ?? 'Open'} aria-label="Open {sv.name}">↗</a>
						</li>
					{/each}
				</ul>
			{/each}
		</section>
	{/if}

	<!-- ── Specifications ── -->
	{#if specRows.length || prof.observed.length}
		<section class="d-sec" id="specs">
			<header class="d-head">
				<p class="n mono">{num('specs')}</p>
				<h2>Specifications</h2>
			</header>
			<div class="spec-cols">
				{#if specRows.length}
					<div>
						<h3 class="mono d-grp">Stated by the maker</h3>
						<dl class="kv">
							{#each specRows as s (s.id)}
								<div>
									<dt><Tip text={s.definition}>{s.label}</Tip></dt>
									<dd class:long={s.long}>
										{s.text}{#if s.note}<span class="muted"> · {s.note}</span>{/if}
										{#if s.source}<a class="src" href={s.source} rel="external noopener">source ↗</a>{/if}
									</dd>
								</div>
							{/each}
						</dl>
					</div>
				{/if}
				{#each prof.observed as o (o.system)}
					<div>
						<h3 class="mono d-grp">Measured by Music Intelligence{#if many}{' · '}{byId[o.system] ? label(byId[o.system]) : o.system}{/if}</h3>
						<dl class="kv">
							<div><dt>Takes measured</dt><dd class="mono">{o.outputs}</dd></div>
							<div><dt>Format</dt><dd>{formatLine(o.outputs, o.lossless, o.lossy, `Lossless (${o.lossless})`)}</dd></div>
							<div><dt>Sample rate</dt><dd class="mono">{o.sampleRates.map(hz).join(', ')}</dd></div>
							<div><dt>Channels</dt><dd>{channels(o.channels)}</dd></div>
							<div>
								<dt>Length</dt>
								<dd><span class="mono">{durationText(o.minS)}–{durationText(o.maxS)}</span><span class="muted"> · median {durationText(o.medianS)}{o.requested ? ', requested' : ''}</span></dd>
							</div>
							<div><dt>Loudness</dt><dd class="mono">{o.lufs != null ? `${o.lufs.toFixed(1)} LUFS` : '–'}</dd></div>
						</dl>
					</div>
				{/each}
			</div>
			{#if checked.length}
				<div class="checks-head">
					<h3 id="technical-checks">Technical checks <span class="d-flag">Experimental</span></h3>
					<p class="d-note">
						Share of takes each check flagged, with a 95% interval. A flag means “listen to this”, not “wrong”, and never changes a rating.
						<a href="{PUBLIC_SPEC_URL}/music-generation#technical-checks">How the checks work</a>
					</p>
				</div>
				<ul class="checks">
					{#each CHECKS as c (c.id)}
						{@const flagged = checked.some((o) => (o.flags[c.id] ?? 0) > 0)}
						<li class:flagged>
							<span class="ck"><Tip text={c.what}>{c.label}</Tip></span>
							{#each checked as o (o.system)}
								<span class="mono cv" class:hit={(o.flags[c.id] ?? 0) > 0}>{#if many}<span class="muted">{byId[o.system] ? label(byId[o.system]) : o.system}: </span>{/if}{rateText(o.flags[c.id] ?? 0, o.checked)}</span>
							{/each}
						</li>
					{/each}
				</ul>
			{/if}
		</section>
	{/if}

	<!-- ── How Music Intelligence runs it ── -->
	{#if m.variants.length}
		<section class="d-sec" id="variants">
			<header class="d-head">
				<p class="n mono">{num('variants')}</p>
				<h2>{many ? `Variants` : 'How Music Intelligence runs it'}</h2>
				{#if many}<p class="aside">Each rated on its own: precision or setup can change the music.</p>{/if}
			</header>
			<div class="variants">
				{#each m.variants as s (s.id)}
					<section class="variant" id={variantAnchor(s.id)}>
						<div class="vhead">
							<h3>{many ? label(s) : m.name}</h3>
							{#if s.weights !== m.weights}<WeightsBadge weights={s.weights} />{/if}
							{#if sm(s).verified === false}<span class="d-flag">Not yet verified</span>{/if}
							{#if sm(s).duration === 'requested' && !fixedLength}<Tip text={FIXED_LENGTH}><span class="d-flag">Fixed length</span></Tip>{/if}
						</div>
						{#if sm(s).description}<p class="how">{sm(s).description}</p>{/if}
						<dl class="kv">
							{#if sm(s).access}<div><dt>Access</dt><dd>{sm(s).access}</dd></div>{/if}
							{#if sm(s).url && sm(s).url !== meta.url}<div><dt>Link</dt><dd><a href={sm(s).url} rel="external noopener">{sm(s).url}</a></dd></div>{/if}
							<div><dt>Song length</dt><dd>{sm(s).duration === 'requested' ? 'Told each task’s requested length and trimmed to it' : 'Chooses its own length and ending'}</dd></div>
							{#if sm(s).licence && sm(s).licence !== meta.licence}<div><dt>Licence</dt><dd>{sm(s).licence}</dd></div>{/if}
							<div><dt>Registry id</dt><dd class="mono">{s.id}</dd></div>
						</dl>
						<SourceLinks small source={{ json: `/systems/${s.id}`, file: `benchmark/systems/${s.id}.yaml` }} />
					</section>
				{/each}
			</div>
		</section>
	{/if}

	<!-- ── Weights ── -->
	{#if meta.downloads?.length}
		<section class="d-sec" id="weights">
			<header class="d-head">
				<p class="n mono">{num('weights')}</p>
				<h2>Weights</h2>
			</header>
			<ModelDownloads downloads={meta.downloads} more={meta.more_downloads ?? []} variants={m.variants} licence={meta.licence} />
		</section>
	{/if}

	<!-- ── Trained on ── -->
	{#if training}
		<section class="d-sec" class:admin-only={!DATASETS_PUBLIC} id="training">
			<header class="d-head">
				<p class="n mono">{num('training')}</p>
				<h2 class:private={!DATASETS_PUBLIC}>Trained on</h2>
				{#if !DATASETS_PUBLIC}<p class="aside"><span class="admin-tag">Admins only</span></p>{/if}
			</header>
			<TrainedOn {training} names={data.datasets ?? {}} />
		</section>
	{/if}

	<!-- ── Licence ── -->
	{#if meta.terms}
		<section class="d-sec" id="licence">
			<header class="d-head">
				<p class="n mono">{num('licence')}</p>
				<h2>Licence</h2>
			</header>
			<LicenceTerms terms={meta.terms} />
		</section>
	{/if}

	<!-- ── Papers about it ── -->
	{#if data.papers.length}
		<section class="d-sec" class:admin-only={!PAPERS_PUBLIC} id="papers">
			<header class="d-head">
				<p class="n mono">{num('papers')}</p>
				<h2>Papers</h2>
				{#if !PAPERS_PUBLIC}<p class="aside"><span class="admin-tag">Admins only</span></p>{/if}
			</header>
			<PaperRows papers={data.papers} />
		</section>
	{/if}

	<!-- ── Around it: community, history, links, related ── -->
	<section class="d-sec" id="around">
		<header class="d-head">
			<p class="n mono">{num('around')}</p>
			<h2>Around it</h2>
		</header>
		<div class="d-cols">
			<div class="col" id="community">
				<h3 class="mono d-grp">Judges</h3>
				<dl class="counts">
					{#each INTEREST as i (i.id)}
						<div><dd>{i.count(comm)}</dd><dt>{i.id === 'using' ? 'use it' : i.id === 'tried' ? 'tried it' : 'want to try it'}</dt></div>
					{/each}
					<div><dd>{comm.requests}</dd><dt>asked for {m.variants.length ? 'more benchmarks' : 'a benchmark'}</dt></div>
				</dl>
				{#if person}
					<div class="mine">
						<ToggleGroup.Root
							value={comm.mine?.status ? [comm.mine.status] : []}
							deselectable
							disabled={saving}
							aria-label="Your experience with {m.name}"
							onValueChange={(d) => setInterest({ status: (d.value[0] as InterestStatus | undefined) ?? null })}
						>
							{#each INTEREST as i (i.id)}<ToggleGroup.Item value={i.id}>{i.label}</ToggleGroup.Item>{/each}
						</ToggleGroup.Root>
						<Toggle.Root class="req" pressed={!!comm.mine?.request} disabled={saving} onPressedChange={(p) => setInterest({ request: p })}
							>{comm.mine?.request ? '✓ Benchmark requested' : m.variants.length ? 'Ask for more benchmarks' : 'Ask Music Intelligence to benchmark it'}</Toggle.Root
						>
					</div>
					{#if commError}<p class="error small">{commError}</p>{/if}
				{:else if page.data.me}
					<p class="d-note">Only registered judges can add to these counts.</p>
				{:else}
					<p class="d-note"><a href="/signin?next={encodeURIComponent(page.url.pathname)}">Sign in</a> to say you use it or to ask Music Intelligence to benchmark it.</p>
				{/if}
				<p class="d-note">Counts of judges, never part of a rating.</p>
			</div>

			{#if history.length}
				<div class="col" id="history">
					<h3 class="mono d-grp">History</h3>
					<ol class="d-timeline">
						{#each history as e (e.date + e.title)}
							<li class:future={e.future}>
								<span class="d-when">{when(e.date)}</span>
								<span>{#if e.url}<a href={e.url} rel="external noopener">{e.title}</a>{:else}{e.title}{/if}</span>
							</li>
						{/each}
					</ol>
				</div>
			{/if}

			{#if links.length}
				<div class="col" id="resources">
					<h3 class="mono d-grp">Links</h3>
					<ul class="d-links">
						{#each links as l (l.url)}
							<li>
								<a href={l.url} rel="external noopener">{l.label ?? LINK_TYPE[l.type ?? 'other']} <span aria-hidden="true">↗</span></a>
								<span class="muted">{l.type && l.label ? `${LINK_TYPE[l.type] ?? l.type} · ` : ''}{l.host}</span>
							</li>
						{/each}
					</ul>
				</div>
			{/if}
		</div>

		{#if related.length}
			<h3 class="mono d-grp rel-h" id="related">Related models</h3>
			<ul class="d-tiles">
				{#each related as r (r.kind + r.id)}
					<li>
						<a href="/models/{r.id}">
							<span class="rk mono">{r.kind}</span>
							<span class="rn"><MakerLogo logo={r.logo} name={r.maker} size={28} /><span>{r.name}</span></span>
							{#if r.sub}<span class="rs">{r.sub}</span>{/if}
						</a>
					</li>
				{/each}
			</ul>
		{/if}

		<CatalogCorrect kind="model" id={m.id} name={m.name} />
	</section>
</div>

<style>
	/* Only admins see it for now. */
	h2.private,
	.private dt,
	.private dd {
		color: var(--admin);
	}
	.muted {
		color: var(--muted);
	}
	.strong {
		font-weight: 600;
	}
	.small {
		font-size: 0.88rem;
	}
	.info {
		display: inline-grid;
		place-items: center;
		width: 15px;
		height: 15px;
		margin-left: 6px;
		border-radius: 999px;
		border: 1px solid var(--line-strong);
		color: var(--muted);
		font: italic 600 0.62rem/1 var(--font-sans);
		vertical-align: 1px;
	}

	/* Datasheet values with their own colour or layout. */
	.does {
		display: flex;
		flex-wrap: wrap;
		gap: 2px 14px;
	}
	.rights.r-yes,
	.rights.r-paid-plans {
		color: var(--ok);
	}
	.rights.r-no {
		color: var(--bad);
	}
	.empty {
		color: var(--ink-2);
	}

	/* ── Performance: standings ── */
	.standing {
		padding: 4px 0 26px;
	}
	.standing + .standing {
		padding-top: 26px;
		border-top: 1px solid var(--line);
	}
	.sh {
		display: flex;
		align-items: baseline;
		gap: 6px 14px;
		flex-wrap: wrap;
	}
	.sname {
		display: inline-flex;
		align-items: baseline;
		gap: 8px;
		font-size: 1.15rem;
		font-weight: 650;
		color: var(--ink);
		text-decoration: none;
	}
	.sname:hover {
		color: var(--c);
	}
	.svar {
		font-size: 0.74rem;
		color: var(--muted);
	}
	.splace {
		margin-left: auto;
		font-size: 0.9rem;
		color: var(--muted);
	}
	.splace b {
		color: var(--ink);
	}
	.srating {
		font-size: 1.6rem;
		font-weight: 700;
		letter-spacing: -0.02em;
		font-variant-numeric: tabular-nums;
		color: var(--c);
	}
	.standing .d-strip {
		margin-top: 10px;
	}
	/* A task's rating on its benchmark's scale: a thin interval and a small dot. */
	.tbar {
		position: relative;
	}
	.tbar i {
		position: absolute;
		top: 50%;
	}
	.tbar .ci {
		height: 2px;
		margin-top: -1px;
		background: var(--c);
	}
	.tbar .me {
		width: 9px;
		height: 9px;
		margin: -4.5px 0 0 -4.5px;
		border-radius: 50%;
		background: var(--c);
	}
	.smeta {
		margin: 8px 0 0;
		font-size: 0.82rem;
		color: var(--muted);
	}
	.tasks {
		list-style: none;
		margin: 14px 0 0;
		padding: 0;
	}
	.tasks li {
		display: grid;
		grid-template-columns: minmax(130px, 200px) minmax(0, 1fr) 40px 52px 36px;
		align-items: center;
		gap: 14px;
		min-height: 36px;
		border-top: 1px solid var(--line);
		font-size: 0.9rem;
	}
	.tasks li > span:not(.tbar) {
		text-align: right;
	}
	.tasks a {
		color: var(--ink-2);
		text-decoration: none;
	}
	.tasks a:hover {
		color: var(--ink);
	}
	.tbar {
		align-self: stretch;
	}
	.tasks.loose {
		margin-top: 0;
	}

	/* ── Head to head: losses left of the line, wins right ── */
	.h2h-head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 12px;
		flex-wrap: wrap;
		margin-top: 44px;
	}
	.h2h-head h3 {
		margin: 0;
		font-size: 1.15rem;
	}
	.record {
		margin: 0;
		font-size: 0.8rem;
		color: var(--muted);
	}
	b.w {
		color: var(--ok);
		font-weight: 600;
	}
	b.l {
		color: var(--bad);
		font-weight: 600;
	}
	.h2h {
		list-style: none;
		margin: 16px 0 0;
		padding: 0;
	}
	.h2h li {
		display: grid;
		grid-template-columns: minmax(150px, 240px) minmax(0, 1fr) 64px 64px;
		align-items: center;
		gap: 16px;
		min-height: 38px;
		border-top: 1px solid var(--line);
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
	.orat {
		flex: none;
		margin-left: auto;
		font-size: 0.74rem;
		font-weight: 500;
		color: var(--muted);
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
		font-size: 0.86rem;
	}
	.vs {
		justify-self: end;
		font-size: 0.8rem;
		color: var(--muted);
	}

	/* ── Capabilities: a grid of groups, a mark per line ── */
	.capgrid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 300px), 1fr));
		gap: 32px 40px;
	}
	.caps {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.caps li {
		display: flex;
		align-items: baseline;
		gap: 10px;
		padding: 7px 0;
		border-top: 1px solid var(--line);
		font-size: 0.92rem;
	}
	.mark {
		flex: none;
		width: 14px;
		font-weight: 700;
		text-align: center;
	}
	.st-yes .mark::before {
		content: '✓';
		color: var(--ok);
	}
	.st-partial .mark::before {
		content: '◐';
		color: var(--ok);
	}
	.st-no .mark::before {
		content: '✕';
		color: var(--muted);
		font-weight: 400;
	}
	.st-planned .mark::before {
		content: '○';
		color: var(--signal);
	}
	.st-no .cl {
		color: var(--muted);
		text-decoration: line-through;
		text-decoration-color: var(--line-strong);
	}
	li.unknown {
		color: var(--muted);
	}
	li.unknown .mark::before {
		content: '?';
		font-weight: 400;
		color: var(--line-strong);
	}
	.cl {
		flex: 1;
		min-width: 0;
	}
	.cnote {
		display: block;
		font-size: 0.8rem;
		color: var(--muted);
	}
	.ev {
		flex: none;
		font-size: 0.74rem;
		color: var(--muted);
	}
	.mib-dot {
		display: inline-block;
		flex: none;
		width: 7px;
		height: 7px;
		margin-right: 4px;
		border-radius: 50%;
		background: var(--signal);
		vertical-align: 1px;
	}

	/* ── Where to use it: one row per offer, the price to the fore ── */
	.offers {
		list-style: none;
		margin: 0 0 28px;
		padding: 0;
	}
	.offers li {
		position: relative;
		display: grid;
		grid-template-columns: minmax(200px, 1.3fr) minmax(90px, 0.7fr) minmax(160px, 1.2fr) 100px 24px;
		align-items: center;
		gap: 18px;
		padding: 12px 0;
		border-top: 1px solid var(--line);
		transition: background 0.12s;
	}
	.offers li:hover {
		background: linear-gradient(to right, transparent, var(--chrome) 6%, var(--chrome) 94%, transparent);
	}
	.offers li.gone {
		opacity: 0.55;
	}
	.svc {
		display: inline-flex;
		align-items: center;
		gap: 12px;
		min-width: 0;
		color: var(--ink);
		text-decoration: none;
	}
	.svc-t {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.svc-n {
		font-weight: 600;
	}
	.svc:hover .svc-n {
		color: var(--signal-ink);
	}
	.svc-k {
		font-size: 0.78rem;
		color: var(--muted);
	}
	.svc-a {
		font-size: 0.74rem;
		color: var(--ink-2);
	}
	.svc-p {
		font-weight: 600;
	}
	.svc-pn {
		display: block;
		font-size: 0.76rem;
		font-weight: 400;
		color: var(--muted);
	}
	.lvl {
		font-family: var(--font-mono);
		font-size: 0.66rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		white-space: nowrap;
		color: var(--muted);
	}
	.lvl.tested {
		color: var(--signal-ink);
		font-weight: 600;
	}
	.lvl.tested::before {
		content: '✓ ';
	}
	.go {
		justify-self: end;
		color: var(--muted);
		text-decoration: none;
	}
	.go:hover {
		color: var(--signal-ink);
	}

	/* ── Specs: stated beside measured ── */
	.spec-cols {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 320px), 1fr));
		gap: 28px 48px;
	}
	.kv {
		margin: 0;
	}
	.kv > div {
		display: grid;
		grid-template-columns: 140px minmax(0, 1fr);
		gap: 14px;
		padding: 8px 0;
		border-top: 1px solid var(--line);
		font-size: 0.92rem;
	}
	.kv dt {
		color: var(--muted);
	}
	.kv dd {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.kv dd.long {
		color: var(--ink-2);
	}
	.src {
		margin-left: 6px;
		font-size: 0.78rem;
		color: var(--muted);
	}
	.checks-head {
		margin-top: 40px;
	}
	.checks-head h3 {
		margin: 0;
		font-size: 1.05rem;
	}
	.checks-head .d-flag {
		margin-left: 8px;
	}
	.checks {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 240px), 1fr));
		gap: 0 40px;
		list-style: none;
		margin: 16px 0 0;
		padding: 0;
	}
	.checks li {
		display: flex;
		justify-content: space-between;
		gap: 12px;
		padding: 8px 0;
		border-top: 1px solid var(--line);
		font-size: 0.9rem;
	}
	.cv {
		font-size: 0.8rem;
		color: var(--muted);
	}
	.cv.hit {
		color: var(--ink);
		font-weight: 600;
	}

	/* ── Variants ── */
	.variants {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 380px), 1fr));
		gap: 32px 48px;
	}
	.variant:target .vhead h3 {
		color: var(--signal-ink);
	}
	.vhead {
		display: flex;
		align-items: baseline;
		gap: 8px 14px;
		flex-wrap: wrap;
		margin-bottom: 8px;
	}
	.vhead h3 {
		margin: 0;
		font-size: 1.05rem;
	}
	.how {
		margin: 0 0 12px;
		color: var(--ink-2);
	}
	.variant :global(.source-links) {
		margin-top: 12px;
	}
	.counts {
		display: grid;
		grid-template-columns: repeat(2, 1fr);
		gap: 14px;
		margin: 0 0 16px;
	}
	.counts div {
		display: grid;
	}
	.counts dd {
		margin: 0;
		font-size: 1.6rem;
		font-weight: 650;
		font-variant-numeric: tabular-nums;
	}
	.counts dt {
		font-size: 0.8rem;
		color: var(--muted);
	}
	.mine {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	.mine :global(.req) {
		width: 100%;
	}
	.rel-h {
		margin-top: 48px;
	}

	@media (max-width: 960px) {
		.offers li {
			grid-template-columns: minmax(0, 1fr) auto 24px;
			gap: 6px 14px;
		}
		.offers li > * {
			grid-row: 1;
		}
		.offers li > :nth-child(4) {
			grid-column: 2;
		}
		.offers .go {
			grid-column: 3;
		}
		.svc-p {
			grid-column: 1 / -1;
			grid-row: 2 !important;
		}
		.svc-a {
			grid-column: 1 / -1;
			grid-row: 3 !important;
		}
		.svc-p:empty {
			display: none;
		}
	}
	@media (max-width: 640px) {
		.tasks li {
			grid-template-columns: minmax(0, 1fr) 40px 52px;
		}
		.tasks .tbar,
		.tasks li > span:last-child {
			display: none;
		}
		.h2h li {
			grid-template-columns: minmax(0, 1fr) minmax(90px, 1fr) 52px;
			gap: 10px;
		}
		.vs {
			display: none;
		}
		.kv > div {
			grid-template-columns: 110px minmax(0, 1fr);
		}
	}
	/* Elsewhere: one line per outside ranking, its place shown as a row of dots. */
	.else {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.else li {
		display: grid;
		grid-template-columns: minmax(0, 1.3fr) 4.5rem minmax(0, 1fr) minmax(0, 1.2fr);
		align-items: center;
		gap: 4px 20px;
		padding: 14px 0;
		border-top: 1px solid var(--line);
	}
	.else li:first-child {
		border-top: 0;
	}
	.eb {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.eb a {
		font-weight: 650;
		color: var(--ink);
		text-decoration: none;
	}
	.eb a:hover {
		color: var(--signal-ink);
	}
	.el {
		font-size: 0.8rem;
		color: var(--muted);
	}
	.ep {
		display: flex;
		align-items: baseline;
		gap: 5px;
	}
	.ep b {
		font-size: 1.5rem;
		letter-spacing: -0.03em;
	}
	.ep span {
		font-size: 0.78rem;
		color: var(--muted);
	}
	.epos {
		display: flex;
		flex-wrap: wrap;
		gap: 3px;
	}
	.epos i {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--line-strong);
	}
	.epos i.me {
		background: var(--signal);
		box-shadow: 0 0 0 2px var(--signal-soft);
	}
	.es {
		font-size: 0.82rem;
		color: var(--muted);
	}
	.es b {
		font-size: 0.95rem;
		color: var(--ink);
	}
	.ew {
		grid-column: 1 / -1;
		font-size: 0.68rem;
		color: var(--muted);
	}
	.ew .own {
		color: var(--create);
	}
	@media (max-width: 760px) {
		.else li {
			grid-template-columns: minmax(0, 1fr) auto;
		}
		.epos,
		.es {
			grid-column: 1 / -1;
		}
	}
</style>
