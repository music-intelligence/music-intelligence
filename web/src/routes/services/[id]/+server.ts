import { error, redirect } from '@sveltejs/kit';
import { api, ApiError, serviceHref, type Service } from '#lib/api.ts';

// Services became /providers/<id> and /apps/<id> in v0.130.
export async function GET({ fetch, params }) {
	try {
		redirect(308, serviceHref(await api<Service>(`/services/${params.id}`, {}, fetch)));
	} catch (e) {
		if (e instanceof ApiError && e.status === 404) error(404, 'No such service');
		throw e;
	}
}
