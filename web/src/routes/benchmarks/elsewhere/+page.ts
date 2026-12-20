import { api, type CatalogEntry } from '#lib/api.ts';
import { datasetsListed, type Dataset } from '#lib/datasets.ts';

/** Logos for result rows that are catalogue models, and which benchmarks have a dataset page (same id). */
export async function load({ fetch, parent }) {
	const { counts } = await parent();
	const [{ entries }, datasets] = await Promise.all([
		api<{ entries: CatalogEntry[] }>('/catalog', {}, fetch).catch(() => ({ entries: [] as CatalogEntry[] })),
		datasetsListed(counts?.datasets) ? api<Dataset[]>('/datasets', {}, fetch).catch(() => [] as Dataset[]) : []
	]);
	return { logos: Object.fromEntries(entries.map((e) => [e.id, e.logo ?? null])) as Record<string, string | null>, datasets: datasets.map((d) => d.id) };
}
