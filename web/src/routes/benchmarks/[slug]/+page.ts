import { error } from '@sveltejs/kit';
import { api, ApiError, type Experiment, type Family, type FamilyLeaderboard } from '#lib/api.ts';

export async function load({ fetch, params }) {
	try {
		const [detail, lb] = await Promise.all([
			api<{ family: Family; experiments: Experiment[] }>(`/families/${params.slug}`, {}, fetch),
			api<FamilyLeaderboard>(`/families/${params.slug}/leaderboard`, {}, fetch)
		]);
		const source = { json: `/families/${params.slug}/leaderboard`, file: `benchmark/families/${detail.family.code.toLowerCase()}-${detail.family.slug}.yaml` };
		return { ...detail, lb, source };
	} catch (e) {
		if (e instanceof ApiError && e.status === 404) error(404, 'No such benchmark');
		throw e;
	}
}
