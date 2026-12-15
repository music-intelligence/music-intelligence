import { api, type CatalogEntry, type Service } from '#lib/api.ts';

export async function load({ fetch }) {
	const [services, { entries }] = await Promise.all([api<Service[]>('/services', {}, fetch), api<{ entries: CatalogEntry[] }>('/catalog', {}, fetch)]);
	// Each model's best rating across benchmarks, as on Models: orders the makers' logos.
	const best: Record<string, number> = {};
	for (const e of entries) {
		const top = Math.max(...Object.values(e.ratings ?? {}).map((r) => r.rating));
		if (Number.isFinite(top)) best[e.id] = top;
	}
	return { services, best, source: { json: '/services', folder: 'benchmark/services' } };
}
