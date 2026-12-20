// Small WebP copies of the catalog's pictures for galleries and lists; the originals, some of
// them over 2 MB, load only when opened. Made on the first request and kept in memory (a few
// megabytes for the whole catalog), so every picture has one, uploaded through any route.
import { redirect } from '@sveltejs/kit';
import { catalogMedia } from '#lib/server/media.ts';
import { PREVIEW_WIDTHS, screenshotSrc } from '#lib/api.ts';

const KEEP = 600;
const made = new Map<string, Promise<Uint8Array<ArrayBuffer>>>();
// One after another: a first visit to a list asks for dozens at once.
let queue: Promise<unknown> = Promise.resolve();

async function make(original: ArrayBuffer, width: number) {
	const { default: sharp } = await import('sharp');
	return new Uint8Array(
		await sharp(original, { limitInputPixels: 50_000_000 }).rotate().resize({ width, withoutEnlargement: true }).webp({ quality: 80 }).toBuffer()
	);
}

export async function picturePreview(fetch: typeof globalThis.fetch, service: string, file: string, w: string | null): Promise<Response> {
	const width = PREVIEW_WIDTHS.find((x) => String(x) === w) ?? 800;
	const key = `${service}/${file}@${width}`;
	let preview = made.get(key);
	if (!preview) {
		// Answers 404 itself when there is no such picture.
		const original = await (await catalogMedia(fetch, ['screenshots', service, file])).arrayBuffer();
		preview = made.get(key);
		if (!preview) {
			preview = queue.then(() => make(original, width));
			queue = preview.catch(() => {});
			made.set(key, preview);
			preview.catch(() => made.delete(key));
			if (made.size > KEEP) made.delete(made.keys().next().value!);
		}
	}
	let body: Uint8Array<ArrayBuffer>;
	try {
		body = await preview;
	} catch (e) {
		// The original still shows, only slower.
		console.error(`preview ${key}: ${e instanceof Error ? e.message : e}`);
		redirect(302, screenshotSrc(service, file));
	}
	return new Response(body, {
		// File names carry a content hash, so a preview never changes.
		headers: { 'content-type': 'image/webp', 'content-length': String(body.length), 'cache-control': 'public, max-age=31536000, immutable', 'x-content-type-options': 'nosniff' }
	});
}
