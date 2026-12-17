// What a story covers in the catalogue, as the feed draws it: name and logo for each
// related page, looked up in the site's search index (/search.json).
import type { NewsItem } from '#lib/api.ts';
import type { SearchItem } from '#lib/search.ts';

export type NewsPic = { href: string; title: string; logo: string };
export type NewsPics = Record<string, NewsPic>;

/** The logos of what these stories are about (their catalogue items, never pages their
 *  text only mentions, so a story about Migu never shows a rival's logo), by address. */
export async function newsPics(items: NewsItem[], fetch: typeof globalThis.fetch): Promise<NewsPics> {
	const want = new Set(items.flatMap((n) => n.related ?? []));
	if (!want.size) return {};
	const index: SearchItem[] = await fetch('/search.json')
		.then((r) => (r.ok ? r.json() : []))
		.catch(() => []);
	const out: NewsPics = {};
	for (const i of index) if (want.has(i.href) && i.logo && !i.external) out[i.href] = { href: i.href, title: i.title, logo: i.logo };
	return out;
}
