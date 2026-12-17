import { error } from '@sveltejs/kit';
import { api, ApiError, type NewsLink } from '#lib/api.ts';

export async function load({ fetch, params }) {
	try {
		const link = await api<NewsLink>(`/links/${encodeURIComponent(params.id)}`, {}, fetch);
		return { link, source: { json: `/links/${link.id}` } };
	} catch (e) {
		if (e instanceof ApiError && e.status === 404) error(404, 'No such link');
		throw e;
	}
}
