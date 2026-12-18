// The catalog's logos and screenshots live in the API's media folder since v0.154
// (uploaded in Admin › Catalog). /logos/<file> and /screenshots/<service>/<file> keep
// working: files still in static/ are served from there first, the rest come from here.
import { error } from '@sveltejs/kit';
import { API_URL } from '$app/env/private';
import { apiFetch } from '#lib/server/apiFetch.ts';

const NAME = /^[a-z0-9._-]+\.(svg|png|webp|jpe?g)$/i;

export async function catalogMedia(fetch: typeof globalThis.fetch, path: string[]): Promise<Response> {
	if (!path.every((p) => NAME.test(p) || /^[a-z0-9-]+$/.test(p))) error(404, 'Not found');
	const res = await apiFetch(new URL('/api/media/catalog/' + path.join('/'), API_URL));
	if (!res.ok) error(404, 'Not found');
	const headers = new Headers();
	for (const h of ['content-type', 'content-length', 'cache-control', 'last-modified', 'content-security-policy', 'x-content-type-options'])
		if (res.headers.get(h)) headers.set(h, res.headers.get(h)!);
	return new Response(res.body, { headers });
}
