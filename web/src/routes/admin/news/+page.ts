import { api, type NewsItem, type NewsLink } from '#lib/api.ts';

export async function load({ fetch, depends }) {
	depends('app:admin-links');
	const [{ items }, links] = await Promise.all([
		api<{ items: NewsItem[] }>('/admin/news', {}, fetch),
		api<{ queue: NewsLink[]; done: NewsLink[]; drafting: boolean }>('/admin/news/links', {}, fetch)
	]);
	return { items, links };
}
