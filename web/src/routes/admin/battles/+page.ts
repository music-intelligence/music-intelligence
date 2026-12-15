import { api, type AdminBattleLog } from '#lib/api.ts';

/** The battle log; every filter and the page live in the URL. */
export async function load({ fetch, url, parent }) {
	await parent();
	const q = new URLSearchParams();
	for (const k of ['experiment', 'state', 'kind', 'q', 'system', 'comment', 'deal', 'page', 'per']) {
		const v = url.searchParams.get(k);
		if (v) q.set(k, v);
	}
	return { log: await api<AdminBattleLog>(`/admin/battles?${q}`, {}, fetch) };
}
