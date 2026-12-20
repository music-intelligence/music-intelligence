// A dataset's link preview image (its page's og:image).
import { error } from '@sveltejs/kit';
import { DATASETS_PUBLIC } from '#lib/datasets.ts';
import { pngResponse, render } from '#lib/server/og.ts';
import { datasetCard } from '#lib/server/ogCards.ts';

export async function GET({ fetch, params, url }) {
	// Link previews are cached for everyone.
	if (!DATASETS_PUBLIC) error(404, 'No such dataset');
	const card = await datasetCard(fetch, params.id, url.host);
	if (!card) error(404, 'No such dataset');
	return pngResponse(await render(card));
}
