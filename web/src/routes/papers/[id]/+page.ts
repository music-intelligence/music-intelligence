import { error } from '@sveltejs/kit';
import { api, ApiError } from '#lib/api.ts';
import type { Paper, PaperSubject } from '#lib/papers.ts';

export async function load({ fetch, params }) {
	try {
		const res = await api<{ paper: Paper; about: PaperSubject[]; news: { slug: string; title: string }[] }>(`/papers/${params.id}`, {}, fetch);
		return { ...res, source: { json: `/papers/${params.id}`, entry: { kind: 'paper' as const, id: params.id } } };
	} catch (e) {
		if (e instanceof ApiError && e.status === 404) error(404, 'No such paper');
		throw e;
	}
}
