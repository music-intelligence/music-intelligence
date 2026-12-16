// Chat markdown, the way people write it in chat apps: **bold**, *italic*,
// __underline__, ~~strike~~, `code`, ```code blocks```, > quotes, ||spoilers||,
// # headings, -# small text, lists, [links](https://…), bare links, @mentions
// and :emoji: shortcodes.
//
// Safe by construction: this parses a message into a tree of plain values,
// and Chat's Markdown component draws that tree as text nodes and a few fixed
// elements. Nothing is ever handed to the browser as HTML, so no input can
// become markup or script. Links keep only http(s) addresses, checked with
// the URL parser, and nesting is capped so no message can make deep trees.

export type Inline =
	| { t: 'text'; v: string }
	| { t: 'br' }
	| { t: 'b' | 'i' | 'u' | 's' | 'spoiler'; c: Inline[] }
	| { t: 'code'; v: string }
	| { t: 'link'; href: string; c: Inline[]; bare: boolean }
	| { t: 'mention'; name: string }
	| { t: 'emoji'; v: string; name: string };

export type Block =
	| { t: 'p'; c: Inline[] }
	| { t: 'h'; level: 1 | 2 | 3; c: Inline[] }
	| { t: 'sub'; c: Inline[] }
	| { t: 'quote'; c: Block[] }
	| { t: 'list'; ordered: boolean; start: number; items: { level: number; c: Inline[] }[] }
	| { t: 'pre'; lang: string; v: string };

const MAX_DEPTH = 6;

/** Shortcodes for the emoji people reach for most; anything else is typed as itself. */
export const EMOJI: Record<string, string> = {
	smile: '😄', grin: '😁', joy: '😂', rofl: '🤣', wink: '😉', blush: '😊', heart_eyes: '😍', thinking: '🤔',
	sweat_smile: '😅', sob: '😭', cry: '😢', angry: '😠', rage: '😡', scream: '😱', sunglasses: '😎', upside_down: '🙃',
	eyes: '👀', skull: '💀', clown: '🤡', nerd: '🤓', shrug: '🤷', facepalm: '🤦', pray: '🙏', clap: '👏',
	wave: '👋', ok_hand: '👌', thumbsup: '👍', '+1': '👍', thumbsdown: '👎', '-1': '👎', muscle: '💪', raised_hands: '🙌',
	point_up: '☝️', fire: '🔥', sparkles: '✨', star: '⭐', boom: '💥', '100': '💯', tada: '🎉', rocket: '🚀',
	heart: '❤️', broken_heart: '💔', check: '✅', x: '❌', warning: '⚠️', question: '❓', zap: '⚡', bulb: '💡',
	musical_note: '🎵', notes: '🎶', headphones: '🎧', microphone: '🎤', guitar: '🎸', piano: '🎹', drum: '🥁',
	trumpet: '🎺', saxophone: '🎷', violin: '🎻', speaker: '🔊', mute: '🔇', radio: '📻', cd: '💿', robot: '🤖',
	trophy: '🏆', medal: '🏅', crown: '👑', coffee: '☕', beer: '🍺', pizza: '🍕', popcorn: '🍿', party: '🥳',
	sleeping: '😴', mind_blown: '🤯', melting: '🫠', salute: '🫡', handshake: '🤝', brain: '🧠', ear: '👂', chart: '📈'
};

/** A link target, or null: only http and https, with no user name or password in it. */
export function safeHref(raw: string): string | null {
	if (raw.length > 2048) return null;
	try {
		const u = new URL(raw);
		if (u.protocol !== 'http:' && u.protocol !== 'https:') return null;
		if (u.username || u.password) return null;
		return u.href;
	} catch {
		return null;
	}
}

const PUNCT = /[\\`*_~|[\]()#>:@-]/;
const WORD = /[\p{L}\p{N}]/u;
const MENTION = /^@([a-z0-9][a-z0-9_-]{1,22}[a-z0-9])/i;
const BARE = /^https?:\/\/[^\s<>"]+/i;

function push(out: Inline[], v: string) {
	const last = out[out.length - 1];
	if (last?.t === 'text') last.v += v;
	else out.push({ t: 'text', v });
}

/** A bare link without the punctuation that usually ends a sentence after it. */
function trimBare(url: string): string {
	let u = url;
	for (;;) {
		const last = u[u.length - 1];
		if (/[.,;:!?'"*_~]/.test(last)) u = u.slice(0, -1);
		else if (last === ')' && (u.match(/\(/g)?.length ?? 0) < (u.match(/\)/g)?.length ?? 0)) u = u.slice(0, -1);
		else return u;
	}
}

export function parseInline(s: string, depth = 0, inLink = false): Inline[] {
	const out: Inline[] = [];
	if (depth > MAX_DEPTH) {
		push(out, s);
		return out;
	}
	const wrap = (t: 'b' | 'i' | 'u' | 's' | 'spoiler', inner: string): Inline => ({ t, c: parseInline(inner, depth + 1, inLink) });
	let i = 0;
	while (i < s.length) {
		const ch = s[i];
		const rest = s.slice(i);
		const prev = i > 0 ? s[i - 1] : '';

		if (ch === '\\' && i + 1 < s.length && PUNCT.test(s[i + 1])) {
			push(out, s[i + 1]);
			i += 2;
			continue;
		}
		if (ch === '\n') {
			out.push({ t: 'br' });
			i++;
			continue;
		}
		if (ch === '`') {
			const run = rest.match(/^`+/)![0];
			const end = s.indexOf(run, i + run.length);
			if (end > i + run.length - 1 && end !== i + run.length) {
				let v = s.slice(i + run.length, end);
				if (v.length > 2 && v.startsWith(' ') && v.endsWith(' ')) v = v.slice(1, -1);
				out.push({ t: 'code', v });
				i = end + run.length;
				continue;
			}
			push(out, run);
			i += run.length;
			continue;
		}
		// Paired delimiters, longest first.
		let matched = false;
		for (const [d, t] of [
			['||', 'spoiler'],
			['**', 'b'],
			['__', 'u'],
			['~~', 's']
		] as const) {
			if (rest.startsWith(d)) {
				const end = s.indexOf(d, i + d.length);
				if (end > i + d.length) {
					out.push(wrap(t, s.slice(i + d.length, end)));
					i = end + d.length;
					matched = true;
				}
				break;
			}
		}
		if (matched) continue;
		if ((ch === '*' || ch === '_') && s[i + 1] !== ch && s[i + 1] && !/\s/.test(s[i + 1]) && !(ch === '_' && WORD.test(prev))) {
			let end = i + 1;
			for (;;) {
				end = s.indexOf(ch, end);
				if (end < 0) break;
				const ok = !/\s/.test(s[end - 1]) && s[end + 1] !== ch && !(ch === '_' && WORD.test(s[end + 1] ?? ''));
				if (ok) break;
				end += s[end + 1] === ch ? 2 : 1;
			}
			if (end > i + 1) {
				out.push(wrap('i', s.slice(i + 1, end)));
				i = end + 1;
				continue;
			}
		}
		if (ch === '[' && !inLink) {
			const m = rest.match(/^\[([^\]\n]{1,300})\]\(\s*<?(https?:\/\/[^\s<>()]+(?:\([^\s<>()]*\)[^\s<>()]*)*)>?\s*\)/i);
			const href = m && safeHref(m[2]);
			if (m && href) {
				out.push({ t: 'link', href, c: parseInline(m[1], depth + 1, true), bare: false });
				i += m[0].length;
				continue;
			}
		}
		if ((ch === 'h' || ch === 'H') && !inLink && !WORD.test(prev)) {
			const m = rest.match(BARE);
			if (m) {
				const raw = trimBare(m[0]);
				const href = safeHref(raw);
				if (href) {
					out.push({ t: 'link', href, c: [{ t: 'text', v: raw }], bare: true });
					i += raw.length;
					continue;
				}
			}
		}
		if (ch === '<' && !inLink) {
			// <https://…>: a link written so chat apps don't preview it.
			const m = rest.match(/^<(https?:\/\/[^\s<>]+)>/i);
			const href = m && safeHref(m[1]);
			if (m && href) {
				out.push({ t: 'link', href, c: [{ t: 'text', v: m[1] }], bare: true });
				i += m[0].length;
				continue;
			}
		}
		if (ch === '@' && !WORD.test(prev)) {
			const m = rest.match(MENTION);
			if (m) {
				out.push({ t: 'mention', name: m[1].toLowerCase() });
				i += m[0].length;
				continue;
			}
		}
		if (ch === ':') {
			const m = rest.match(/^:([a-z0-9_+-]{1,20}):/);
			if (m && EMOJI[m[1]]) {
				out.push({ t: 'emoji', v: EMOJI[m[1]], name: m[1] });
				i += m[0].length;
				continue;
			}
		}
		push(out, ch);
		i++;
	}
	return out;
}

const LIST = /^(\s*)([-*•]|\d{1,3}[.)])\s+(.*)$/;

export function parseBlocks(src: string, depth = 0): Block[] {
	const lines = src.split('\n');
	const out: Block[] = [];
	let para: string[] = [];
	const flush = () => {
		if (para.length) out.push({ t: 'p', c: parseInline(para.join('\n'), depth) });
		para = [];
	};
	for (let i = 0; i < lines.length; i++) {
		const line = lines[i];
		const fence = line.match(/^\s*```([\w+#.-]{0,20})\s*$/);
		if (fence) {
			flush();
			const body: string[] = [];
			let j = i + 1;
			while (j < lines.length && !/^\s*```\s*$/.test(lines[j])) body.push(lines[j++]);
			out.push({ t: 'pre', lang: fence[1].toLowerCase(), v: body.join('\n') });
			i = j;
			continue;
		}
		if (depth === 0 && /^>>> ?/.test(line)) {
			flush();
			out.push({ t: 'quote', c: parseBlocks([line.replace(/^>>> ?/, ''), ...lines.slice(i + 1)].join('\n'), depth + 1) });
			break;
		}
		if (depth === 0 && /^> ?/.test(line) && line !== '>' + '>') {
			flush();
			const q: string[] = [];
			while (i < lines.length && /^> ?/.test(lines[i]) && !/^>>> /.test(lines[i])) q.push(lines[i++].replace(/^> ?/, ''));
			i--;
			out.push({ t: 'quote', c: parseBlocks(q.join('\n'), depth + 1) });
			continue;
		}
		const h = line.match(/^(#{1,3}) (.+)$/);
		if (h) {
			flush();
			out.push({ t: 'h', level: h[1].length as 1 | 2 | 3, c: parseInline(h[2], depth) });
			continue;
		}
		const sub = line.match(/^-# (.+)$/);
		if (sub) {
			flush();
			out.push({ t: 'sub', c: parseInline(sub[1], depth) });
			continue;
		}
		const li = line.match(LIST);
		if (li) {
			flush();
			const ordered = /\d/.test(li[2]);
			const items: { level: number; c: Inline[] }[] = [];
			const start = ordered ? Math.min(parseInt(li[2], 10), 999) : 1;
			while (i < lines.length) {
				const m = lines[i].match(LIST);
				if (!m || /\d/.test(m[2]) !== ordered) break;
				items.push({ level: m[1].length >= 2 ? 1 : 0, c: parseInline(m[3], depth) });
				i++;
			}
			i--;
			out.push({ t: 'list', ordered, start, items });
			continue;
		}
		para.push(line);
	}
	flush();
	return out;
}

/** A message of only a few emoji is shown large, as chat apps do. */
export function onlyEmoji(src: string): boolean {
	const s = src.replace(/:([a-z0-9_+-]{1,20}):/g, (m, n) => (EMOJI[n] ? EMOJI[n] : m)).replace(/\s+/g, '');
	if (!s || [...s].length > 27) return false;
	return /^(?:\p{Extended_Pictographic}|\p{Emoji_Modifier}|\p{Regional_Indicator}|‍|️|⃣)+$/u.test(s);
}

/** Plain text of a message, for a reply's one-line preview. */
export function plain(src: string): string {
	const walk = (c: Inline[]): string =>
		c
			.map((n) =>
				n.t === 'text' ? n.v : n.t === 'br' ? ' ' : n.t === 'code' ? n.v : n.t === 'mention' ? '@' + n.name : n.t === 'emoji' ? n.v : n.t === 'spoiler' ? '▒▒▒' : walk(n.c)
			)
			.join('');
	return parseBlocks(src)
		.map((b) => (b.t === 'pre' ? b.v : b.t === 'quote' ? '' : b.t === 'list' ? b.items.map((it) => walk(it.c)).join(' ') : walk(b.c)))
		.join(' ')
		.replace(/\s+/g, ' ')
		.trim();
}
