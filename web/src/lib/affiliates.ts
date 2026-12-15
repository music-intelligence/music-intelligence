// Affiliate links: pages link to a service's real address, and when someone
// opens one of those links, the click is sent through the affiliate version
// from config/affiliates.json instead. Hovering or copying a link shows the
// plain URL.
import config from './config/affiliates.json';

interface Rule {
	host: string;
	params?: Record<string, string>;
	url?: string;
	/** Only links under these paths ("/" is the home page alone). */
	paths?: string[];
}
const pathMatches = (path: string, paths?: string[]) =>
	!paths || paths.some((p) => (p === '/' ? path === '/' || path === '' : path === p || path.startsWith(p + '/')));
const rules = (config.links as Rule[]).filter((r) => r.host && (r.url || r.params));

/** Whether any affiliate links are configured (the footer then discloses them). */
export const hasAffiliates = rules.length > 0;

/** The affiliate version of an address, or null when none applies. */
export function affiliateUrl(href: string): string | null {
	let u: URL;
	try {
		u = new URL(href);
	} catch {
		return null;
	}
	if (u.protocol !== 'https:' && u.protocol !== 'http:') return null;
	const host = u.hostname.replace(/^www\./, '');
	const rule = rules.find((r) => (host === r.host || host.endsWith('.' + r.host)) && pathMatches(u.pathname.replace(/\/$/, '') || '/', r.paths));
	if (!rule) return null;
	if (rule.url) return rule.url;
	for (const [k, v] of Object.entries(rule.params ?? {})) u.searchParams.set(k, v);
	return u.toString();
}

/**
 * Swaps affiliate links in as they are opened: a click, a ctrl/cmd-click or a
 * middle click (auxclick), in the capture phase, before the browser follows the
 * link. The real address goes back right after, so the page keeps showing it.
 * Returns a function that removes the listeners.
 */
export function installAffiliateLinks(root: Document = document): () => void {
	if (!hasAffiliates) return () => {};
	const swap = (e: MouseEvent) => {
		if (e.type === 'auxclick' && e.button !== 1) return;
		const a = (e.target as Element | null)?.closest?.('a[href]') as HTMLAnchorElement | null;
		if (!a) return;
		const real = a.href;
		const aff = affiliateUrl(real);
		if (!aff || aff === real) return;
		const rel = a.getAttribute('rel');
		a.href = aff;
		a.rel = [...new Set([...(rel ?? '').split(/\s+/).filter(Boolean), 'sponsored', 'noopener'])].join(' ');
		setTimeout(() => {
			a.href = real;
			if (rel === null) a.removeAttribute('rel');
			else a.setAttribute('rel', rel);
		}, 0);
	};
	root.addEventListener('click', swap, true);
	root.addEventListener('auxclick', swap, true);
	return () => {
		root.removeEventListener('click', swap, true);
		root.removeEventListener('auxclick', swap, true);
	};
}
