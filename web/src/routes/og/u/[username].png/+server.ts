// A judge's link preview image (their profile's og:image).
import { error } from '@sveltejs/kit';
import { pngResponse, render } from '#lib/server/og.ts';
import { judgeCard } from '#lib/server/ogCards.ts';

export async function GET({ fetch, params, url }) {
	const card = await judgeCard(fetch, params.username, url.host);
	if (!card) error(404, 'No such judge');
	return pngResponse(await render(card));
}
