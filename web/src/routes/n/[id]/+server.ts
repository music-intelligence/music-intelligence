// A story's short address, for social posts: /n/33 leads to its page.
import { error, redirect } from '@sveltejs/kit';
import { api, ApiError, type NewsItem } from '#lib/api.ts';

export async function GET({ fetch, params }) {
	if (!/^\d{1,12}$/.test(params.id)) error(404, 'No such story');
	const story = await api<NewsItem>(`/news/${params.id}`, {}, fetch).catch((e) => {
		if (e instanceof ApiError && e.status === 404) error(404, 'No such story');
		throw e;
	});
	// Not a permanent one: an editor may still change the story's address.
	redirect(302, `/news/${story.slug}`);
}
