import { error } from '@sveltejs/kit';
import { api, ApiError } from '#lib/api.ts';
import type { Paper } from '#lib/papers.ts';

export async function load({ fetch }) {
	try {
		return { papers: await api<Paper[]>('/papers', {}, fetch), source: { json: '/papers' } };
	} catch (e) {
		// Not public yet, and not for this visitor (papers.ts).
		if (e instanceof ApiError && e.status === 404) error(404, 'Page not found');
		throw e;
	}
}
