import { picturePreview } from '#lib/server/preview.ts';

export const GET = ({ fetch, params, url }) => picturePreview(fetch, params.service, params.file, url.searchParams.get('w'));
