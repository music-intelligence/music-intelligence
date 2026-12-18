import { error } from '@sveltejs/kit';
import { api, ApiError, CATALOG_KINDS, type CatalogEntryKind, type CatalogRevision } from '#lib/api.ts';

/** One catalog entry to edit, with its history; no id is a new one. */
export async function load({ fetch, params }) {
	const kind = params.kind as CatalogEntryKind;
	if (!(kind in CATALOG_KINDS)) error(404, 'No such kind of catalog entry.');
	const id = params.id;
	if (!id) return { kind, id: '', doc: null, updatedAt: null, history: [] as CatalogRevision[] };
	try {
		const [entry, { items }] = await Promise.all([
			api<{ doc: Record<string, unknown>; updatedAt: string }>(`/admin/catalog/${kind}/${id}`, {}, fetch),
			api<{ items: CatalogRevision[] }>(`/catalog/history?kind=${kind}&id=${encodeURIComponent(id)}`, {}, fetch)
		]);
		return { kind, id, doc: entry.doc, updatedAt: entry.updatedAt, history: items };
	} catch (e) {
		if (e instanceof ApiError && e.status === 404) error(404, `No ${kind} ${id} in the catalog.`);
		throw e;
	}
}
