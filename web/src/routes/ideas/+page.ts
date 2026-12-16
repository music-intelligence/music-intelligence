import { api, type Idea } from '#lib/api.ts';

export async function load({ fetch }) {
	const json = '/ideas';
	const { ideas } = await api<{ ideas: Idea[] }>(json, {}, fetch);
	return { ideas, source: { json } };
}
