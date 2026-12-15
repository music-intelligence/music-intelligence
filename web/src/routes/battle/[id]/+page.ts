import { error } from '@sveltejs/kit';
import { api, ApiError, type PublicBattle } from '#lib/api.ts';

export async function load({ fetch, params, depends }) {
	depends('app:battle');
	try {
		return { pb: await api<PublicBattle>(`/battles/${params.id}`, {}, fetch), source: { json: `/battles/${params.id}` } };
	} catch (e) {
		if (e instanceof ApiError && e.status === 404) error(404, 'No such battle');
		throw e;
	}
}
