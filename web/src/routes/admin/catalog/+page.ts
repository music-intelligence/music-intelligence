import { api, type CatalogItem, type CatalogRevision } from '#lib/api.ts';

export async function load({ fetch }) {
	return api<{ items: CatalogItem[]; recent: CatalogRevision[] }>('/admin/catalog', {}, fetch);
}
