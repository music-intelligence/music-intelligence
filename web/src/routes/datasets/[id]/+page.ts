import { error } from '@sveltejs/kit';
import { api, ApiError } from '#lib/api.ts';
import type { Paper } from '#lib/papers.ts';
import type { Dataset, TrainedModel } from '#lib/datasets.ts';

export async function load({ fetch, params }) {
	try {
		const res = await api<{ dataset: Dataset; models: TrainedModel[]; papers: Paper[] }>(`/datasets/${params.id}`, {}, fetch);
		return { ...res, source: { json: `/datasets/${params.id}`, entry: { kind: 'dataset' as const, id: params.id } } };
	} catch (e) {
		if (e instanceof ApiError && e.status === 404) error(404, 'No such dataset');
		throw e;
	}
}
