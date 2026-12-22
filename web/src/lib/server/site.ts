// What the site publishes for crawlers: the public pages for the sitemap, and
// the same knowledge as plain Markdown for language models (llms.txt).
import { PUBLIC_SPEC_URL } from '$app/env/public';
import { api, systemLabel, type CatalogEntry, type Experiment, type Family, type FamilyBoard, type JudgeRow, type Service, type Vendor } from '#lib/api.ts';
import { DATASETS_PUBLIC, type Dataset } from '#lib/datasets.ts';
import { PAPERS_PUBLIC, type Paper } from '#lib/papers.ts';

type Fetch = typeof fetch;

export interface SiteData {
	families: Family[];
	boards: { family: Family; board: FamilyBoard | null }[];
	catalog: CatalogEntry[];
	vendors: Vendor[];
	/** People and AI judges with a profile. */
	judges: (JudgeRow & { ai: boolean })[];
	/** Services and apps. */
	services: Service[];
	/** Datasets, once they are public (none before that, for admins too: these answers are cached for everyone). */
	datasets: Dataset[];
	/** Papers, likewise. */
	papers: Paper[];
	/** The benchmark tasks (experiments) the API lists. */
	experiments: Experiment[];
}

/** Everything public, fetched once per request. Missing parts are left empty, so a
 * sitemap or llms.txt is still served if one API call fails. */
export async function siteData(f: Fetch): Promise<SiteData> {
	const safe = <T>(p: Promise<T>, empty: T) => p.catch(() => empty);
	const [families, boards, catalog, vendors, judges, services, experiments, datasets, papers] = await Promise.all([
		safe(api<Family[]>('/families', {}, f), []),
		safe(api<{ family: Family; board: FamilyBoard | null }[]>('/leaderboards', {}, f), []),
		safe(api<{ entries: CatalogEntry[] }>('/catalog', {}, f).then((c) => c.entries), []),
		safe(api<Vendor[]>('/vendors', {}, f), []),
		safe(api<{ people: JudgeRow[]; ai: JudgeRow[] }>('/judges?period=all', {}, f).then((j) => [...(j.people ?? []).map((x) => ({ ...x, ai: false })), ...(j.ai ?? []).map((x) => ({ ...x, ai: true }))]), []),
		safe(api<Service[]>('/services', {}, f), []),
		safe(api<{ experiment: Experiment }[]>('/experiments', {}, f).then((xs) => xs.map((x) => x.experiment)), []),
		DATASETS_PUBLIC ? safe(api<Dataset[]>('/datasets', {}, f), []) : [],
		PAPERS_PUBLIC ? safe(api<Paper[]>('/papers', {}, f), []) : []
	]);
	return { families, boards, catalog, vendors, judges, services, experiments, datasets, papers };
}

export const SPEC_ROOT = PUBLIC_SPEC_URL.replace(/\/spec$/, '');

export const SUMMARY =
	'An independent, open benchmark of music AI. People judge blind listening battles between AI music systems (two tracks from the same brief, names hidden until the vote), and the votes become public rankings with 95% intervals, one per benchmark, for open-weight and proprietary systems alike.';

const r = (n: number | null | undefined) => (n == null ? '–' : String(Math.round(n)));

/** One benchmark's ranking as a Markdown table. */
export function rankingTable(board: FamilyBoard, limit = Infinity): string {
	const rows = board.rows.filter((x) => x.rating != null).slice(0, limit);
	const lines = ['| Rank | System | Rating | 95% interval | Battles | Weights |', '| --- | --- | --- | --- | --- | --- |'];
	for (const x of rows) {
		const s = board.systems[x.system];
		lines.push(
			`| ${x.rank ?? '–'} | ${systemLabel(s, x.system)} | ${r(x.rating)} | ${r(x.ci_low)}–${r(x.ci_high)} | ${x.battles} | ${s?.weights === 'open' ? 'open' : 'closed'} |`
		);
	}
	return lines.join('\n');
}

/** Rankings are live from the first vote, before they pass the specification's
 * publication gates (coverage and precision); models citing them should say so. */
export const PROVISIONAL =
	'Provisional: these rankings update live with every vote and have not yet passed the publication gates for coverage and precision, so cite them as early results with their intervals.';

export function boardNote(board: FamilyBoard): string {
	return `${board.votesRated} rated votes · ${board.experiments.length} task${board.experiments.length === 1 ? '' : 's'} · updated ${board.computedAt.slice(0, 10)}`;
}
