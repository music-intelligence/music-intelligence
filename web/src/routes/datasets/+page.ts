import { error } from '@sveltejs/kit';
import { api, ApiError } from '#lib/api.ts';
import type { Dataset } from '#lib/datasets.ts';

export async function load({ fetch }) {
	try {
		return { datasets: await api<Dataset[]>('/datasets', {}, fetch), source: { json: '/datasets' } };
	} catch (e) {
		// Not public yet, and not for this visitor (datasets.ts).
		if (e instanceof ApiError && e.status === 404) error(404, 'Page not found');
		throw e;
	}
}
