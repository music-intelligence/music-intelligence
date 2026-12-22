import { error, redirect } from '@sveltejs/kit';
import {
	api,
	ApiError,
	type CapabilityRegistry,
	type CatalogEntry,
	type FamilyPlacement,
	type ModelService,
	type Model,
	type ModelProfile,
	type Placement,
	type System,
	type Vendor
} from '#lib/api.ts';
import type { Paper } from '#lib/papers.ts';
import moved from '#lib/config/moved.json';

const NO_REGISTRY: CapabilityRegistry = { groups: [], features: [], specs: [] };

export async function load({ fetch, params, parent }) {
	// The layout's families list, under its own name: this page's `families` are placements.
	const { families: allFamilies } = await parent();
	try {
		const [res, registry, catalog] = await Promise.all([
			api<{ model: Model; vendor: Vendor; placements: Placement[]; families: FamilyPlacement[]; profile: ModelProfile; services: ModelService[]; datasets?: Record<string, string>; papers: Paper[] }>(
				`/models/${params.vendor}/${params.name}`,
				{},
				fetch
			),
			api<CapabilityRegistry>('/capabilities', {}, fetch).catch(() => NO_REGISTRY),
			api<{ entries: CatalogEntry[] }>('/catalog', {}, fetch)
				.then((c) => c.entries)
				.catch(() => [] as CatalogEntry[])
		]);
		// The other members of its model family, if it has one.
		const series = (res.model.meta as { series?: string }).series;
		const siblings = series ? catalog.filter((e) => e.meta.series === series && e.id !== res.model.id) : [];
		const source = { json: `/models/${params.vendor}/${params.name}`, entry: { kind: 'model' as const, id: `${params.vendor}/${params.name}` } };
		return { ...res, allFamilies, siblings, registry, catalog, source };
	} catch (e) {
		if (!(e instanceof ApiError && e.status === 404)) throw e;
		// An app or service that used to be a catalog entry: on to its page under Services or Apps.
		const to = (moved.models as Record<string, string>)[`${params.vendor}/${params.name}`];
		if (to) redirect(308, to);
		// A model folded into another (a hosted API merged into its model's entry)
		// keeps its id as a system: send its old address on to the model it is now part of.
		const sys = await api<{ system: System }>(`/systems/${params.vendor}/${params.name}`, {}, fetch).catch(() => null);
		if (sys?.system.model) redirect(308, `/models/${sys.system.model}`);
		error(404, 'No such model');
	}
}
