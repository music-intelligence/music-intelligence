import { api, type JudgesBoard } from '#lib/api.ts';

export async function load({ fetch, url }) {
	const period = url.searchParams.get('period') ?? 'week';
	const json = `/judges?period=${encodeURIComponent(period)}`;
	return { board: await api<JudgesBoard>(json, {}, fetch), source: { json } };
}
