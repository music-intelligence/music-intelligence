// A paper's link preview image (its page's og:image).
import { error } from '@sveltejs/kit';
import { PAPERS_PUBLIC } from '#lib/papers.ts';
import { pngResponse, render } from '#lib/server/og.ts';
import { paperCard } from '#lib/server/ogCards.ts';

export async function GET({ fetch, params, url }) {
	// Link previews are cached for everyone.
	if (!PAPERS_PUBLIC) error(404, 'No such paper');
	const card = await paperCard(fetch, params.id, url.host);
	if (!card) error(404, 'No such paper');
	return pngResponse(await render(card));
}
