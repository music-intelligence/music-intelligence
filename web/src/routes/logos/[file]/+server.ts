import { catalogMedia } from '#lib/server/media.ts';

export const GET = ({ fetch, params }) => catalogMedia(fetch, ['logos', params.file]);
