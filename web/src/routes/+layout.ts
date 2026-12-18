import { api, ApiError, type Experiment, type DirCounts, type Family, type Me } from '#lib/api.ts';

export async function load({ fetch, depends }) {
	depends('app:me');
	const [families, experiments, counts, me] = await Promise.all([
		api<Family[]>('/families', {}, fetch),
		// Which benchmarks run a pilot, for the sidebar; it works without them.
		api<{ experiment: Experiment }[]>('/experiments', {}, fetch).catch(() => [] as { experiment: Experiment }[]),
		// How many each directory lists, for the sidebar; it works without them.
		api<DirCounts>('/counts', {}, fetch).catch(() => null),
		api<Me>('/me', {}, fetch).catch((e) => {
			if (e instanceof ApiError && e.status === 401) return null;
			throw e;
		})
	]);
	const piloting = new Set(experiments.filter((x) => x.experiment.status === 'active').map((x) => x.experiment.familySlug));
	const listening = experiments.map(({ experiment }) => experiment).filter((e) => e.status === 'active' && e.kind === 'pairwise');
	return { families, me, counts, listening, piloting: [...piloting] };
}
