// Once the first page is up and the browser is idle, load what the next pages need: the code of the
// main ones and the lists most pages are built from. Far from the server, this is what makes the
// first click as quick as later ones. Not for visitors who save data or are on a very slow line.
import { preloadCode } from '$app/navigation';
import { api, searchIndex } from '#lib/api.ts';

/** The catalogue is behind Models, Makers, Services, Apps and every model's page. */
const LISTS = ['/catalog', '/services', '/vendors', '/leaderboards', '/capabilities', '/news?kind=article&limit=6', '/news?kind=brief&limit=30', '/links?limit=8'];
type Route = Parameters<typeof preloadCode>[0];
/** The pages those lists lead to. */
const INSIDE: Route[] = [
	'/models/[vendor]/[name]',
	'/model-families/[slug]',
	'/vendors/[id]',
	'/services/[id]',
	'/apps/[id]',
	'/hardware/[id]',
	'/datasets/[id]',
	'/papers/[id]',
	'/benchmarks/[slug]',
	'/news/[slug]'
];

/** `pages`: the sidebar's links, which are route ids as they stand (no parameters in them). */
export function warmUp(pages: string[]): () => void {
	const line = (navigator as Navigator & { connection?: { saveData?: boolean; effectiveType?: string } }).connection;
	if (line?.saveData || line?.effectiveType?.endsWith('2g')) return () => {};
	let stopped = false;
	const run = () => {
		if (stopped) return;
		// All at once: on a distant line, one after the other would cost a round trip each.
		// Lists already here are not asked for again.
		for (const r of [...(pages as Route[]), ...INSIDE]) preloadCode(r).catch(() => {});
		for (const path of LISTS) api(path, {}, fetch).catch(() => {});
		void searchIndex(fetch); // names and logos beside news stories
	};
	// After the page's own pictures, and (Safari has no requestIdleCallback) a moment after that.
	const idle = () => void ('requestIdleCallback' in window ? requestIdleCallback(run, { timeout: 3000 }) : setTimeout(run, 500));
	if (document.readyState === 'complete') idle();
	else window.addEventListener('load', idle, { once: true });
	return () => {
		stopped = true;
		window.removeEventListener('load', idle);
	};
}
