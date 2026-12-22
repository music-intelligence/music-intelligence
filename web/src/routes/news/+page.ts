import { error } from '@sveltejs/kit';
import { api, changeKind, NEWS_SECTIONS, type CatalogChange, type CatalogChanges, type NewsItem, type NewsLink, type NewsSection } from '#lib/api.ts';
import { DATASETS_PUBLIC } from '#lib/datasets.ts';
import { newsPics } from '#lib/news.ts';

/** The newest entries of the directory, at most two of a kind, so that a batch of papers does not
 *  fill the list. Makers are left out (they come with what they make), datasets until they are public.
 *  Asked for by kind, so one busy kind cannot push the others off the first page. */
async function newest(fetch: typeof globalThis.fetch) {
	const kinds = ['model', 'service', 'paper', ...(DATASETS_PUBLIC ? ['dataset'] : [])];
	const lists = await Promise.all(kinds.map((k) => api<CatalogChanges>(`/catalog/history?added&kind=${k}`, {}, fetch).then((c) => c.items, () => [] as CatalogChange[])));
	const n = new Map<string, number>();
	return lists
		.flat()
		.sort((a, b) => b.id - a.id)
		.filter((c) => {
			const kind = changeKind(c);
			n.set(kind, (n.get(kind) ?? 0) + 1);
			return n.get(kind)! <= 2;
		})
		.slice(0, 7);
}

export async function load({ fetch, url }) {
	const s = url.searchParams.get('section');
	if (s && !(s in NEWS_SECTIONS)) error(404, 'No such section');
	const section = (s as NewsSection | null) ?? null;
	const q = section ? `&section=${section}` : '';
	const brief = api<{ items: NewsItem[] }>(`/news?kind=brief&limit=30${q}`, {}, fetch);
	const [articles, briefs, links, added, pics] = await Promise.all([
		api<{ items: NewsItem[] }>(`/news?kind=article&limit=6${q}`, {}, fetch),
		brief,
		api<{ items: NewsLink[] }>(`/links?limit=8`, {}, fetch).catch(() => ({ items: [] as NewsLink[] })),
		newest(fetch),
		// As soon as the stories are in, not after the links too.
		brief.then((b) => newsPics(b.items, fetch))
	]);
	return { section, articles: articles.items, briefs: briefs.items, links: links.items, added, pics, source: { json: `/news?kind=brief${q}` } };
}
