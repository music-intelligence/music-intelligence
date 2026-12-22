import { error } from '@sveltejs/kit';
import { api, type CatalogRevision } from '#lib/api.ts';

/** A catalog entry's public history: every change, who made it, when, and from which source. */
export async function load({ fetch, params }) {
	if (!['vendor', 'model', 'service', 'dataset', 'paper'].includes(params.kind)) error(404, 'No such kind of catalog entry.');
	const { items } = await api<{ items: CatalogRevision[] }>(`/catalog/history?kind=${params.kind}&id=${encodeURIComponent(params.id)}`, {}, fetch);
	if (!items.length) error(404, `No history for ${params.kind} ${params.id}.`);
	return { kind: params.kind as 'vendor' | 'model' | 'service' | 'dataset' | 'paper', id: params.id, items, name: items[0].name };
}
