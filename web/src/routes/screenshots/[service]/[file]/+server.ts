import { catalogMedia } from '#lib/server/media.ts';

export const GET = ({ fetch, params }) => catalogMedia(fetch, ['screenshots', params.service, params.file]);
