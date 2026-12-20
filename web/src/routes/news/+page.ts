import { error } from '@sveltejs/kit';
import { api, NEWS_SECTIONS, type NewsItem, type NewsLink, type NewsSection } from '#lib/api.ts';
import { newsPics } from '#lib/news.ts';

export async function load({ fetch, url }) {
	const s = url.searchParams.get('section');
	if (s && !(s in NEWS_SECTIONS)) error(404, 'No such section');
	const section = (s as NewsSection | null) ?? null;
	const q = section ? `&section=${section}` : '';
	const brief = api<{ items: NewsItem[] }>(`/news?kind=brief&limit=30${q}`, {}, fetch);
	const [articles, briefs, links, pics] = await Promise.all([
		api<{ items: NewsItem[] }>(`/news?kind=article&limit=6${q}`, {}, fetch),
		brief,
		api<{ items: NewsLink[] }>(`/links?limit=8`, {}, fetch).catch(() => ({ items: [] as NewsLink[] })),
		// As soon as the stories are in, not after the links too.
		brief.then((b) => newsPics(b.items, fetch))
	]);
	return { section, articles: articles.items, briefs: briefs.items, links: links.items, pics, source: { json: `/news?kind=brief${q}` } };
}
