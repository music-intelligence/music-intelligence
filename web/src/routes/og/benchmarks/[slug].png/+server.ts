// A benchmark's link preview image (its page's og:image): the current top of its leaderboard.
import { error } from '@sveltejs/kit';
import { pngResponse, render, renderBoard } from '#lib/server/og.ts';
import { benchmarkCard } from '#lib/server/ogCards.ts';

export async function GET({ fetch, params, url }) {
	const c = await benchmarkCard(fetch, params.slug, url.host);
	if (!c) error(404, 'No such benchmark');
	return pngResponse('board' in c ? await renderBoard(c.board) : await render(c.card));
}
