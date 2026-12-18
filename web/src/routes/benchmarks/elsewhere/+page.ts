import { api, type CatalogEntry } from '#lib/api.ts';

/** Logos for result rows that are catalogue models. */
export async function load({ fetch }) {
	const { entries } = await api<{ entries: CatalogEntry[] }>('/catalog', {}, fetch).catch(() => ({ entries: [] as CatalogEntry[] }));
	return { logos: Object.fromEntries(entries.map((e) => [e.id, e.logo ?? null])) as Record<string, string | null> };
}
