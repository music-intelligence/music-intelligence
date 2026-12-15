import { error } from '@sveltejs/kit';
import { api, ApiError, type Service } from '#lib/api.ts';

export async function load({ fetch, params }) {
	try {
		return { service: await api<Service>(`/services/${params.id}`, {}, fetch) };
	} catch (e) {
		if (e instanceof ApiError && e.status === 404) error(404, 'No such service');
		throw e;
	}
}
