import { api, type DataExports, type DataReport } from '#lib/api.ts';

export async function load({ fetch }) {
	const [report, files] = await Promise.all([
		api<DataReport>('/data', {}, fetch),
		// The page is whole without them.
		api<DataExports>('/data/exports', {}, fetch).catch((): DataExports => ({ dump: null, torrent: null }))
	]);
	return { report, files, source: { json: '/data', folder: 'benchmark/systems' } };
}
