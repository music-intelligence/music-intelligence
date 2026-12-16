import { error } from '@sveltejs/kit';
import type { History } from '#lib/components/RatingHistory.svelte';
import { api, ApiError, type Experiment, type Family, type FamilyLeaderboard } from '#lib/api.ts';

export async function load({ fetch, params }) {
	try {
		const [detail, lb, history] = await Promise.all([
			api<{ family: Family; experiments: Experiment[] }>(`/families/${params.slug}`, {}, fetch),
			api<FamilyLeaderboard>(`/families/${params.slug}/leaderboard`, {}, fetch),
			// The rating history is extra: the page stands without it.
			api<History>(`/families/${params.slug}/history`, {}, fetch).catch(() => null)
		]);
		const source = { json: `/families/${params.slug}/leaderboard`, file: `benchmark/families/${detail.family.code.toLowerCase()}-${detail.family.slug}.yaml` };
		return { ...detail, lb, history, source };
	} catch (e) {
		if (e instanceof ApiError && e.status === 404) error(404, 'No such benchmark');
		throw e;
	}
}
