import { api, type CatalogEntry, type Experiment, type FamilyLeaderboard } from '#lib/api.ts';

/** The benchmarks whose rankings the overview shows, flagship first. */
const BOARDS = ['music-generation', 'sound', 'separation'];

export async function load({ fetch }) {
	const [experiments, catalog, board] = await Promise.all([
		api<{ experiment: Experiment; family?: { code: string; slug: string; title: string } }[]>('/experiments', {}, fetch),
		// For the numbers; the page works without them.
		api<{ entries: CatalogEntry[] }>('/catalog', {}, fetch).then((c) => c.entries).catch(() => [] as CatalogEntry[]),
		// The rankings shown on the overview (C1, C4, M1); the page works without any of them.
		Promise.all(BOARDS.map((slug) => api<FamilyLeaderboard>(`/families/${slug}/leaderboard`, {}, fetch).catch(() => null)))
	]);
	return { experiments, catalog, board: board[0], boards: board.filter((b): b is FamilyLeaderboard => !!b) };
}
