import { api, type AdminSetupChecks } from '#lib/api.ts';

export async function load({ fetch, url, parent }) {
	await parent();
	const q = new URLSearchParams();
	for (const k of ['device', 'page', 'per']) {
		const v = url.searchParams.get(k);
		if (v) q.set(k, v);
	}
	return { checks: await api<AdminSetupChecks>(`/admin/setup-checks?${q}`, {}, fetch) };
}
