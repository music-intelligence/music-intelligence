import { redirect } from '@sveltejs/kit';
import { api, type AdminOverview } from '#lib/api.ts';

export async function load({ fetch, url, parent }) {
	await parent();
	// The battle log lived here until v0.125: keep its old filtered links working.
	if (['experiment', 'state', 'before'].some((k) => url.searchParams.has(k))) {
		const q = new URLSearchParams(url.search);
		q.delete('before');
		redirect(308, `/admin/battles${q.size ? `?${q}` : ''}`);
	}
	return { overview: await api<AdminOverview>('/admin/overview', {}, fetch) };
}
