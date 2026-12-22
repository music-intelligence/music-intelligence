import { error } from '@sveltejs/kit';
import { api, ApiError, type CatalogEntry, type FamilyLeaderboard, type FamilyPlacement, type Model, type Vendor } from '#lib/api.ts';
import type { Paper } from '#lib/papers.ts';

// A maker's profile: its models (with their catalog facts), and the full
// leaderboard of every benchmark it is rated on, so its models can be shown
// against everyone else's.
export async function load({ fetch, params, parent }) {
	const { families: allFamilies } = await parent();
	try {
		const [res, catalog] = await Promise.all([
			api<{ vendor: Vendor; models: Model[]; families: FamilyPlacement[]; papers: Paper[] }>(`/vendors/${params.id}`, {}, fetch),
			api<{ entries: CatalogEntry[] }>('/catalog', {}, fetch)
				.then((c) => c.entries)
				.catch(() => [] as CatalogEntry[])
		]);
		const slugs = [...new Set(res.families.filter((p) => p.row.rating != null).map((p) => p.slug))];
		const boards = (
			await Promise.all(slugs.map((slug) => api<FamilyLeaderboard>(`/families/${slug}/leaderboard`, {}, fetch).catch(() => null)))
		).filter((b): b is FamilyLeaderboard => !!b?.board);
		return { ...res, entries: catalog.filter((e) => e.vendor === params.id), catalog, boards, allFamilies, source: { json: `/vendors/${params.id}`, entry: { kind: 'vendor' as const, id: params.id } } };
	} catch (e) {
		if (e instanceof ApiError && e.status === 404) error(404, 'No such vendor');
		throw e;
	}
}
