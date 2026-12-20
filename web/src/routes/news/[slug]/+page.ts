import { error } from '@sveltejs/kit';
import { browser } from '$app/env';
import { api, ApiError, searchIndex, type NewsItem } from '#lib/api.ts';
import type { SearchItem } from '#lib/search.ts';

export async function load({ fetch, params }) {
	// All at once: one after the other would cost a round trip each. The catalogue items a story covers, as
	// the site's search knows them (name, logo, a line about each), are only waited for when it covers some;
	// on the server they are not asked for before that, since the whole index is sent along with the page.
	const early = browser ? searchIndex(fetch) : null;
	const [item, wire, more] = await Promise.all([
		api<NewsItem>(`/news/${encodeURIComponent(params.slug)}`, {}, fetch).catch((e) => {
			if (e instanceof ApiError && e.status === 404) error(404, 'No such story');
			throw e;
		}),
		api<{ items: NewsItem[] }>(`/news?kind=brief&limit=8`, {}, fetch).catch(() => ({ items: [] })),
		api<{ items: NewsItem[] }>(`/news?kind=article&limit=5`, {}, fetch).catch(() => ({ items: [] }))
	]);
	const index = item.related?.length ? await (early ?? searchIndex(fetch)) : [];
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
