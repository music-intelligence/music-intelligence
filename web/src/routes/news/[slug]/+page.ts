import { error } from '@sveltejs/kit';
import { api, ApiError, type NewsItem } from '#lib/api.ts';
import type { SearchItem } from '#lib/search.ts';

export async function load({ fetch, params }) {
	const item = await api<NewsItem>(`/news/${encodeURIComponent(params.slug)}`, {}, fetch).catch((e) => {
		if (e instanceof ApiError && e.status === 404) error(404, 'No such story');
		throw e;
	});
	const [wire, more, index] = await Promise.all([
		api<{ items: NewsItem[] }>(`/news?kind=brief&limit=8`, {}, fetch).catch(() => ({ items: [] })),
		api<{ items: NewsItem[] }>(`/news?kind=article&limit=5`, {}, fetch).catch(() => ({ items: [] })),
		// The catalogue items it covers, as the site's search knows them (name, logo, a line about each).
		item.related?.length
			? fetch('/search.json')
					.then((r) => (r.ok ? (r.json() as Promise<SearchItem[]>) : []))
					.catch(() => [] as SearchItem[])
			: Promise.resolve([] as SearchItem[])
	]);
	const byHref = new Map(index.filter((i) => !i.external).map((i) => [i.href, i]));
	const related = (item.related ?? []).map((h) => byHref.get(h)).filter((i): i is SearchItem => !!i);
	return {
		item,
		related,
		wire: wire.items.filter((n) => n.id !== item.id).slice(0, 7),
		more: more.items.filter((n) => n.id !== item.id).slice(0, 3),
		source: { json: `/news/${item.slug}` }
	};
}
