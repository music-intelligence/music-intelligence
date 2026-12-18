import { api, type CatalogChanges } from '#lib/api.ts';

/** Latest directory changes: every edit to makers, models, providers and apps, newest first. */
export async function load({ fetch, url }) {
	const kind = ['vendor', 'model', 'service'].includes(url.searchParams.get('kind') ?? '') ? (url.searchParams.get('kind') as 'vendor' | 'model' | 'service') : null;
	const data = await api<CatalogChanges>(`/catalog/history${kind ? `?kind=${kind}` : ''}`, {}, fetch);
	return { kind, ...data };
}
