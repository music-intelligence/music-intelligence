// The site's changelog (web/CHANGELOG.md), parsed for /changelog. The file is
// ours and fixed at build time, so it is turned into HTML here: escaped text
// with the few marks the changelog uses (links, **bold**, *italic*, `code`),
// bulleted lists (nested by indent), group titles and paragraphs.
//
// Each version is also reduced to a consistent summary — one headline, a set
// of normalised group labels and a change count, plus a short preview and the
// rest split off — so the page can show every version as one compact row and
// expand it on request, however the entry was written.
import source from '../../../CHANGELOG.md?raw';

export type ChangeVersion = {
	version: string;
	date: string;
	/** Full entry as HTML. Kept for any other consumer. */
	html: string;
	/** First group title, or the first change shortened to a headline. */
	title: string;
	/** Normalised group labels, in the order they appear, without repeats. */
	groups: string[];
	/** Number of top-level changes in the entry. */
	count: number;
	/** The first few changes as HTML, always shown when a version is open. */
	previewHtml: string;
	/** The remaining changes as HTML, or '' when the preview is the whole entry. */
	restHtml: string;
	/** Number of top-level changes in `restHtml`. */
	restCount: number;
};

/** How many changes stay visible before the rest fold under "View more". */
const PREVIEW_CHANGES = 5;

const esc = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

function inline(s: string, specUrl: string): string {
	const codes: string[] = [];
	let t = esc(s).replace(/`([^`]+)`/g, (_, c) => `\u0000${codes.push(`<code>${c}</code>`) - 1}\u0000`);
	t = t.replace(/\[([^\]]+)\]\(([^)\s]+)\)/g, (_, label, href: string) => {
		const ext = /^https?:/.test(href);
		const to = href.startsWith('/spec/') ? specUrl + href.slice(5) : href.replace(/^https:\/\/musicintelligence\.xyz(?=\/)/, '');
		const away = ext && !to.startsWith('/');
		return `<a href="${to}"${away || href.startsWith('/spec/') ? ' rel="external"' : ''}>${label}</a>`;
	});
	t = t.replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>').replace(/(^|[^*\w])\*(?!\s)(.+?)\*(?!\w)/g, '$1<em>$2</em>');
	return t.replace(/\u0000(\d+)\u0000/g, (_, i) => codes[+i]);
}

type Item =
	| { kind: 'group'; text: string }
	| { kind: 'bullet'; indent: number; text: string }
	| { kind: 'para'; text: string };

function items(text: string): Item[] {
	const out: Item[] = [];
	for (const raw of text.split('\n')) {
		if (!raw.trim()) continue;
		const bullet = raw.match(/^(\s*)- (.*)$/);
		const title = raw.match(/^\*\*(.+?)\*\*\s*$/);
		if (bullet) {
			out.push({ kind: 'bullet', indent: bullet[1].length, text: bullet[2] });
		} else if (title) {
			out.push({ kind: 'group', text: title[1] });
		} else if (out.length && out[out.length - 1].kind === 'bullet' && /^\s+/.test(raw)) {
			(out[out.length - 1] as { text: string }).text += ' ' + raw.trim(); // a bullet's continued line
		} else {
			out.push({ kind: 'para', text: raw.trim() });
		}
	}
	return out;
}

function render(list: Item[], specUrl: string): string {
	let out = '';
	const depth: number[] = []; // indents of open lists
	const closeTo = (n: number) => {
		while (depth.length > n) {
			out += '</li></ul>';
			depth.pop();
		}
	};
	for (const item of list) {
		if (item.kind === 'bullet') {
			if (!depth.length || item.indent > depth[depth.length - 1]) {
				out += '<ul>';
				depth.push(item.indent);
			} else {
				while (depth.length && item.indent < depth[depth.length - 1]) {
					out += '</li></ul>';
					depth.pop();
				}
				out += '</li>';
			}
			out += '<li>' + inline(item.text, specUrl);
		} else if (item.kind === 'group') {
			closeTo(0);
			out += `<h3>${inline(item.text, specUrl)}</h3>`;
		} else {
			closeTo(0);
			out += `<p>${inline(item.text, specUrl)}</p>`;
		}
	}
	closeTo(0);
	return out;
}

// Group titles were written freely over time ("Website", "Site" and
// "Platform" for the same thing, "Services" before it split in two), so the
// page labels them with one name each. The wording inside an entry is kept.
const GROUP_ALIASES: Record<string, string> = {
	website: 'Site',
	platform: 'Site',
	repository: 'Site',
	services: 'Providers & Apps',
	'sound generation battles': 'Sound generation',
	'vocal separation': 'Separation',
	'vocal separation (f5)': 'Separation',
	'score-to-music': 'Benchmarks',
	'music understanding': 'Benchmarks',
	briefs: 'Benchmarks',
	models: 'Catalog'
};

const groupLabel = (raw: string) => GROUP_ALIASES[raw.trim().toLowerCase()] ?? raw.trim();

const plain = (s: string) =>
	s
		.replace(/\[([^\]]+)\]\([^)]+\)/g, '$1')
		.replace(/\*\*(.+?)\*\*/g, '$1')
		.replace(/\*(.+?)\*/g, '$1')
		.replace(/`([^`]+)`/g, '$1')
		.replace(/\s+/g, ' ')
		.trim();

function headline(list: Item[], groups: string[]): string {
	if (groups.length) return plain(groups[0]);
	const first = list.find((i) => i.kind === 'bullet');
	if (!first) return 'Changes';
	const text = plain(first.text);
	const sentence = text.match(/^[^.]{10,90}\./)?.[0] ?? text;
	return sentence.length > 92 ? sentence.slice(0, 92).trimEnd() + '…' : sentence;
}

function summarise(version: string, date: string, text: string, specUrl: string): ChangeVersion {
	const list = items(text);
	const rawGroups = list.filter((i) => i.kind === 'group').map((i) => (i as { text: string }).text);
	const groups = [...new Set(rawGroups.map(groupLabel))];
	const top = list
		.map((item, index) => ({ item, index }))
		.filter(({ item }) => item.kind === 'bullet' && item.indent === 0);
	const count = top.length;

	// The preview ends after the PREVIEW_CHANGESth top-level change, taking
	// any nested changes with it, and runs to the end of that change's group
	// so a group is never split across the fold.
	let cut = list.length;
	let restCount = 0;
	if (count > PREVIEW_CHANGES) {
		cut = top[PREVIEW_CHANGES].index;
		const splitGroup = list.slice(top[PREVIEW_CHANGES - 1].index, cut).some((item) => item.kind === 'group');
		const nextGroup = list.findIndex((item, i) => i >= cut && item.kind === 'group');
		if (!splitGroup && nextGroup > cut) cut = nextGroup;
		restCount = top.filter(({ index }) => index >= cut).length;
		if (!restCount) {
			cut = top[PREVIEW_CHANGES].index;
			restCount = count - PREVIEW_CHANGES;
		}
	}

	return {
		version,
		date,
		html: render(list, specUrl),
		title: headline(list, rawGroups.map((g) => g.trim())),
		groups,
		count,
		previewHtml: render(list.slice(0, cut), specUrl),
		restHtml: restCount ? render(list.slice(cut), specUrl) : '',
		restCount
	};
}

let cache: { key: string; list: ChangeVersion[] } | null = null;

/** Every version with a change to the site, newest first. */
export function changelog(specUrl: string): ChangeVersion[] {
	if (cache?.key === specUrl) return cache.list;
	const body = source.replace(/<!--[\s\S]*?-->/g, '');
	const list = body
		.split(/\n(?=## v)/)
		.map((part) => part.match(/^## (v[\d.]+)\s*·\s*(.+)\n([\s\S]*)$/))
		.filter((m): m is RegExpMatchArray => !!m)
		.map(([, version, date, text]) => summarise(version, date.trim(), text, specUrl));
	cache = { key: specUrl, list };
	return list;
}

/** The same versions grouped by their release day, newest day first. */
export function changelogByDay(specUrl: string): { date: string; versions: ChangeVersion[] }[] {
	const days: { date: string; versions: ChangeVersion[] }[] = [];
	for (const v of changelog(specUrl)) {
		const day = days[days.length - 1];
		if (day && day.date === v.date) day.versions.push(v);
		else days.push({ date: v.date, versions: [v] });
	}
	return days;
}
