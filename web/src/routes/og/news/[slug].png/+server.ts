// A News story's link preview image.
import { error } from '@sveltejs/kit';
import { api, ApiError, NEWS_SECTIONS, readingMinutes, type NewsItem, type NewsSection } from '#lib/api.ts';
import { pngResponse, renderNews } from '#lib/server/og.ts';

// The sections' colours in the dark theme (app.css), which the images use.
const TONE: Record<NewsSection, string> = {
	models: '#ff7148',
	research: '#3ccf9f',
	apps: '#4d8bff',
	industry: '#6f93ff',
	rights: '#b98af0',
	culture: '#c4c9d2'
};

export async function GET({ fetch, params, url }) {
	const n = await api<NewsItem>(`/news/${encodeURIComponent(params.slug)}`, {}, fetch).catch((e) => {
		if (e instanceof ApiError && e.status === 404) return null;
		throw e;
	});
	if (!n) error(404, 'No such story');
	const date = n.publishedAt ? new Date(n.publishedAt).toLocaleDateString('en-GB', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' }) : '';
	return pngResponse(
		await renderNews({
			section: NEWS_SECTIONS[n.section],
			tone: TONE[n.section],
			title: n.title,
			kind: n.kind,
			meta: n.kind === 'article' ? `${date}  ·  ${readingMinutes(n.words)} min read` : date,
			seed: n.slug,
			address: url.host
		})
	);
}
