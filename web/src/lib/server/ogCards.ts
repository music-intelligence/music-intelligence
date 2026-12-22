// What a model's, maker's or judge's preview image says, from the catalog: the same facts
// its page leads with (what it is, open or closed, its best blind-battle result).
import { api, ApiError, AREA_LABEL, systemLabel, type CatalogEntry, type Family, type FamilyLeaderboard, type Me, type Vendor } from '#lib/api.ts';
import { ACCESS, CONTENT, MUSIC_SOURCE, datasetSize, type Dataset } from '#lib/datasets.ts';
import { TOPIC, type Paper } from '#lib/papers.ts';
import { avatarHue, battlesJudged, judgeKind, listened } from '#lib/judge.ts';
import { base64, type BoardCard, type Card } from './og.ts';

type Fetch = typeof fetch;
const KIND: Record<string, string> = { model: 'Model', app: 'App', plugin: 'Plugin', library: 'Library' };

async function load(f: Fetch) {
	const [catalog, families] = await Promise.all([
		api<{ entries: CatalogEntry[] }>('/catalog', {}, f).then((c) => c.entries),
		api<Family[]>('/families', {}, f)
	]);
	return { catalog, title: new Map(families.map((x) => [x.code, x.title])) };
}

const best = (e: CatalogEntry) => Object.entries(e.ratings).sort((a, b) => (a[1].rank ?? 99) - (b[1].rank ?? 99) || b[1].rating - a[1].rating)[0];

function weightsText(e: CatalogEntry) {
	if (e.weights === 'open') return e.status === 'announced' ? 'Open weights planned' : 'Open weights';
	if (e.weights === 'closed') return 'Closed';
	return 'Not out yet';
}

export async function modelCard(f: Fetch, id: string, host: string): Promise<Card | null> {
	const { catalog, title } = await load(f);
	const e = catalog.find((x) => x.id === id);
	if (!e) return null;
	const does = e.capabilities.map((c) => title.get(c)).filter(Boolean) as string[];
	const b = best(e);
	return {
		eyebrow: `${KIND[e.kind] ?? e.kind} · ${e.vendorName}`,
		name: e.name,
		logo: e.logo,
		facts: [weightsText(e), ...does.slice(0, 2), ...(does.length > 2 ? [`+${does.length - 2} more`] : [])],
		highlight: b ? (b[1].rank ? `#${b[1].rank} in ${title.get(b[0]) ?? b[0]} · rating ${Math.round(b[1].rating)}` : `Rated in ${title.get(b[0]) ?? b[0]}`) : undefined,
		note: e.benchmarked.length ? 'Being benchmarked in blind listening battles' : e.status === 'announced' ? 'Announced, not out yet' : 'Not benchmarked yet',
		address: host
	};
}

export async function vendorCard(f: Fetch, id: string, host: string): Promise<Card | null> {
	const [{ catalog, title }, vendors] = await Promise.all([load(f), api<Vendor[]>('/vendors', {}, f)]);
	const v = vendors.find((x) => x.id === id);
	if (!v) return null;
	const mine = catalog.filter((e) => e.vendor === id);
	const open = mine.filter((e) => e.weights === 'open').length;
	const top = mine
		.map((e) => [e, best(e)] as const)
		.filter(([, b]) => b?.[1].rank)
		.sort((a, b) => a[1]![1].rank! - b[1]![1].rank!)[0];
	return {
		eyebrow: 'Maker',
		name: v.name,
		logo: v.meta?.logo ?? null,
		facts: [`${mine.length} ${mine.length === 1 ? 'entry' : 'entries'} in the catalog`, ...(open ? [`${open} open weights`] : [])],
		highlight: top ? `${top[0].name}: #${top[1]![1].rank} in ${title.get(top[1]![0]) ?? top[1]![0]}` : undefined,
		note: mine.some((e) => e.benchmarked.length) ? 'Being benchmarked in blind listening battles' : 'Not benchmarked yet',
		address: host
	};
}

export async function datasetCard(f: Fetch, id: string, host: string): Promise<Card | null> {
	const res = await api<{ dataset: Dataset }>(`/datasets/${encodeURIComponent(id)}`, {}, f).catch((e) => {
		if (e instanceof ApiError && e.status === 404) return null;
		throw e;
	});
	if (!res) return null;
	const { dataset: d } = res;
	const size = datasetSize(d);
	return {
		eyebrow: `Dataset · ${d.meta.publisher}`,
		name: d.name,
		logo: d.logo,
		facts: [...(size ? [size] : []), ...d.meta.contents.slice(0, 2).map((c) => CONTENT[c].label), ...(d.meta.access ? [ACCESS[d.meta.access].label] : [])],
		note: d.meta.music_source ? `Source of the music: ${MUSIC_SOURCE[d.meta.music_source.value].label.toLowerCase()}` : undefined,
		address: host
	};
}

export async function paperCard(f: Fetch, id: string, host: string): Promise<Card | null> {
	const res = await api<{ paper: Paper }>(`/papers/${encodeURIComponent(id)}`, {}, f).catch((e) => {
		if (e instanceof ApiError && e.status === 404) return null;
		throw e;
	});
	if (!res) return null;
	const { paper: p } = res;
	return {
		eyebrow: `Paper · ${p.meta.short}`,
		name: p.meta.headline,
		logo: p.logo,
		facts: [p.meta.published.slice(0, 4), ...p.meta.topics.slice(0, 2).map((t) => TOPIC[t].label)],
		note: p.meta.labs?.slice(0, 3).join(', '),
		address: host
	};
}

/** An uploaded avatar as a data URL; null (the initial is drawn instead) when there is none or it can't be
 * converted. Asked for as PNG: avatars are mostly WebP, which resvg leaves blank. */
async function avatarData(f: Fetch, url: string | null): Promise<string | null> {
	if (!url) return null;
	const res = await f(`${url}?as=png`).catch(() => null);
	if (!res?.ok || res.headers.get('content-type') !== 'image/png') return null;
	return `data:image/png;base64,${base64(new Uint8Array(await res.arrayBuffer()))}`;
}

/** Only what everyone sees on the profile: never their favourite models, which a judge can hide. */
export async function judgeCard(f: Fetch, username: string, host: string): Promise<Card | null> {
	const u = await api<Me>(`/users/${encodeURIComponent(username)}`, {}, f).catch((e) => {
		if (e instanceof ApiError && e.status === 404) return null;
		throw e;
	});
	if (!u) return null;
	const joined = new Date(u.createdAt).toLocaleDateString('en-GB', { month: 'long', year: 'numeric', timeZone: 'UTC' });
	return {
		eyebrow: u.kind === 'service' && u.note ? `AI judge · ${u.note.length > 36 ? `${u.note.slice(0, 35)}…` : u.note}` : judgeKind(u),
		name: `@${u.username}`,
		avatar: { url: u.avatarUrl, data: await avatarData(f, u.avatarUrl), initial: u.username.slice(0, 1).toUpperCase(), hue: avatarHue(u.username) },
		facts: [`Level ${u.xp.level}: ${u.xp.title}`, `Joined ${joined}`],
		// Short enough for one line beside the address; without listening time there is room for "judged".
		highlight: !u.votes ? undefined : u.listenedS >= 60 ? `${battlesJudged(u).replace(/ judged$/, '')} · ${listened(u.listenedS)} listening` : battlesJudged(u),
		note: 'Judges music AI in blind listening battles',
		address: host
	};
}

/** A benchmark's preview: its top systems with their intervals, as the share image draws them; a plain
 * card while it has no ranking yet (in preparation, or too few votes). */
export async function benchmarkCard(f: Fetch, slug: string, host: string): Promise<{ board: BoardCard } | { card: Card } | null> {
	const lb = await api<FamilyLeaderboard>(`/families/${encodeURIComponent(slug)}/leaderboard`, {}, f).catch((e) => {
		if (e instanceof ApiError && e.status === 404) return null;
		throw e;
	});
	if (!lb) return null;
	const fam = lb.family;
	const area = AREA_LABEL[fam.area];
	const rated = (lb.board?.rows ?? []).filter((r) => r.rating != null);
	if (fam.status !== 'active' || rated.length < 2) {
		return {
			card: {
				eyebrow: `Benchmark · ${fam.code} · ${area}`,
				name: fam.title,
				facts: [fam.status === 'active' ? 'Live' : 'In preparation', fam.phase].filter(Boolean),
				note: fam.status === 'active' ? 'Open for blind voting: ranking soon' : 'Planned benchmark of the open specification',
				address: host
			}
		};
	}
	const b = lb.board!;
	const shown = rated.slice(0, 6);
	const date = new Date(b.computedAt).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' });
	return {
		board: {
			code: fam.code,
			title: fam.title,
			area: fam.area,
			areaLabel: area,
			meta: `${b.votesRated.toLocaleString('en')} blind votes · ${rated.length} systems rated · ${date}`,
			rows: shown.map((r) => {
				const s = b.systems[r.system];
				return { rank: r.rank, name: systemLabel(s, r.system), logo: s?.logo ?? null, open: s?.weights === 'open', rating: r.rating!, lo: r.ci_low, hi: r.ci_high };
			}),
			more: rated.length - shown.length,
			address: host
		}
	};
}
