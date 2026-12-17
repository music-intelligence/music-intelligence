import { api, type NewsLink } from '#lib/api.ts';

export async function load({ fetch, url, depends }) {
	depends('app:links');
	const sort = url.searchParams.get('sort') === 'new' ? 'new' : 'top';
	const { items, more } = await api<{ items: NewsLink[]; more: boolean }>(`/links?sort=${sort}&limit=30`, {}, fetch);
	return { sort, items, more, source: { json: `/links?sort=${sort}` } };
}
