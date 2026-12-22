// Mentions of the site in the chat: "$" suggests models, services, apps,
// benchmarks and more (the search index, /search.json), and a link to one of
// those pages shows as a chip with its logo and name instead of a bare URL.
// The message keeps the plain link, so it reads the same on Discord.
import { search, type SearchItem, type SearchKind } from '#lib/search.ts';

/** What can be mentioned: things with a page of their own, not site sections or other sites. */
export const MENTION_KINDS: SearchKind[] = ['model', 'family', 'service', 'app', 'hardware', 'dataset', 'paper', 'maker', 'benchmark', 'task', 'judge'];
export const MENTION_LABEL: Partial<Record<SearchKind, string>> = {
	model: 'Model',
	family: 'Family',
	service: 'Service',
	app: 'App',
	hardware: 'Hardware',
	dataset: 'Dataset',
	paper: 'Paper',
	maker: 'Maker',
	benchmark: 'Benchmark',
	task: 'Task',
	judge: 'Judge'
};

/** The site's own addresses: this one, and the public one (links from Discord use it). */
const SITE_HOSTS = ['musicintelligence.xyz', 'www.musicintelligence.xyz'];

class SiteIndex {
	items = $state<SearchItem[] | null>(null);
	#byPath = $derived(new Map((this.items ?? []).filter((i) => !i.external).map((i) => [i.href, i])));
	#loading: Promise<void> | null = null;

	load() {
		this.#loading ??= fetch('/search.json')
			.then((r) => (r.ok ? r.json() : []))
			.then((items: SearchItem[]) => {
				this.items = items;
			})
			.catch(() => {
				this.#loading = null;
			});
		return this.#loading;
	}

	/** Up to eight things to mention for what was typed after "$". */
	find(query: string): SearchItem[] {
		if (!this.items || !query.trim()) return [];
		return search(this.items, query, 8)
			.filter((g) => MENTION_KINDS.includes(g.kind))
			.flatMap((g) => g.items)
			.slice(0, 8);
	}

	/** A link to one of the site's pages: the item it names (or null for any other link). */
	resolve(href: string): { item: SearchItem | null; path: string } | null {
		let u: URL;
		try {
			u = new URL(href);
		} catch {
			return null;
		}
		const here = typeof location !== 'undefined' ? location.host : '';
		if (u.host !== here && !SITE_HOSTS.includes(u.host)) return null;
		const path = u.pathname.replace(/\/$/, '').replace(/^\/providers(?=\/|$)/, '/services') + u.hash;
		const item = this.#byPath.get(path) ?? this.#byPath.get(u.pathname.replace(/\/$/, '')) ?? null;
		if (!item && !/^\/(models|services|apps|hardware|datasets|papers|vendors|benchmarks|model-families|u)\//.test(u.pathname)) return null;
		return { item, path };
	}
}

export const site = new SiteIndex();

/** The address a mention inserts: the page on the site the message is written on. */
export const mentionURL = (item: SearchItem) => (typeof location !== 'undefined' ? location.origin : 'https://musicintelligence.xyz') + item.href;
