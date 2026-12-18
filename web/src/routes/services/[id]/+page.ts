import { error, redirect } from '@sveltejs/kit';
import { api, ApiError, serviceHref, type Service } from '#lib/api.ts';

/** One service, for /services/<id>, /apps/<id> and /hardware/<id>; the wrong one sends on to the right one. */
export async function load({ fetch, params, url }) {
	let service: Service;
	try {
		service = await api<Service>(`/services/${params.id}`, {}, fetch);
	} catch (e) {
		if (e instanceof ApiError && e.status === 404) error(404, 'No such service');
		throw e;
	}
	if (url.pathname !== serviceHref(service)) redirect(308, serviceHref(service));
	return { service, source: { json: `/services/${service.id}`, entry: { kind: 'service' as const, id: service.id } } };
}
