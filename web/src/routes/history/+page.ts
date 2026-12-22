import { api, type CatalogChanges } from '#lib/api.ts';

/** Latest directory changes: every edit to makers, models, services and apps, newest first. */
export async function load({ fetch, url }) {
	const kind = ['vendor', 'model', 'service', 'dataset', 'paper'].includes(url.searchParams.get('kind') ?? '') ? (url.searchParams.get('kind') as 'vendor' | 'model' | 'service' | 'dataset' | 'paper') : null;
	// `changes`, not `counts`: the layout's counts (how many each directory lists) keep their name.
	const { counts: changes, ...data } = await api<CatalogChanges>(`/catalog/history${kind ? `?kind=${kind}` : ''}`, {}, fetch);
	return { kind, changes, ...data };
}
