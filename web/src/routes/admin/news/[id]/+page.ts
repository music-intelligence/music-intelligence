import { error } from '@sveltejs/kit';
import { api, ApiError, type NewsItem, type NewsKind, type NewsLink } from '#lib/api.ts';

export async function load({ fetch, params, url }) {
	if (params.id === 'new') {
		const kind: NewsKind = url.searchParams.get('kind') === 'article' ? 'article' : 'brief';
		// Written from a posted link: its address is the source, and its poster is credited.
		const id = url.searchParams.get('lead');
		const lead = id ? await api<NewsLink>(`/links/${encodeURIComponent(id)}`, {}, fetch).catch(() => null) : null;
		return { item: null as NewsItem | null, kind, lead };
	}
	const item = await api<NewsItem>(`/admin/news/${encodeURIComponent(params.id)}`, {}, fetch).catch((e) => {
		if (e instanceof ApiError && e.status === 404) error(404, 'No such story');
		throw e;
	});
	return { item: item as NewsItem | null, kind: item.kind, lead: null as NewsLink | null };
}
