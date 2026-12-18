// Link preview images (Open Graph, 1200 × 630) for model, maker and judge pages, in the
// style of the site's own og.png: drawn with satori (layout to SVG) and resvg
// (SVG to PNG) on the server, from the same catalog data the pages show.
// Node's type definitions aren't installed (as in vite.config.ts); this file runs in Node.
// @ts-expect-error -- see above
import { readFileSync, existsSync } from 'node:fs';
// @ts-expect-error -- see above
import { createRequire } from 'node:module';
// @ts-expect-error -- see above
import { join } from 'node:path';
import satori from 'satori';
import { initWasm, Resvg } from '@resvg/resvg-wasm';

declare const process: { cwd(): string; env: Record<string, string | undefined> };

const require = createRequire(import.meta.url);
const font = (pkg: string, file: string) => readFileSync(require.resolve(`${pkg}/files/${file}`));

let ready: Promise<void> | null = null;
let fonts: { name: string; data: Uint8Array; weight: 400 | 600; style: 'normal' | 'italic' }[] = [];
function setup() {
	ready ??= (async () => {
		// Once per process: a module reloaded in development finds it already started.
		await initWasm(readFileSync(require.resolve('@resvg/resvg-wasm/index_bg.wasm'))).catch((e: Error) => {
			if (!/already initialized/i.test(e.message)) throw e;
		});
		// Satori reads TTF, OTF and WOFF, not WOFF2: the static (non-variable) font packages have WOFF.
		fonts = [
			{ name: 'Inter Tight', data: font('@fontsource/inter-tight', 'inter-tight-latin-400-normal.woff'), weight: 400, style: 'normal' },
			{ name: 'Inter Tight', data: font('@fontsource/inter-tight', 'inter-tight-latin-600-normal.woff'), weight: 600, style: 'normal' },
			{ name: 'JetBrains Mono', data: font('@fontsource/jetbrains-mono', 'jetbrains-mono-latin-400-normal.woff'), weight: 400, style: 'normal' }
		];
	})().catch((e) => {
		ready = null;
		throw e;
	});
	return ready;
}

// The site's dark palette (app.css).
const C = { bg: '#0c0d10', ink: '#eef0f3', ink2: '#c4c9d2', muted: '#8a919e', line: '#23262e', signal: '#4d8bff' };

/** A logo file from /logos as a data URL: from static/ in development, the built client in production, or media. */
function logoData(file?: string | null): string | null {
	if (!file || !/^[\w.-]+\.(png|svg|webp|jpe?g)$/.test(file)) return null;
	// static/ while logos are still in git; the API's media folder for uploaded ones (v0.154).
	const media = join(process.env.MEDIA_DIR || join(process.cwd(), '..', '.data', 'media'), 'catalog', 'logos');
	for (const dir of [join(process.cwd(), 'static/logos'), join(process.cwd(), 'build/client/logos'), media]) {
		const p = join(dir, file);
		if (!existsSync(p)) continue;
		const type = file.endsWith('.svg') ? 'image/svg+xml' : file.endsWith('.webp') ? 'image/webp' : file.endsWith('.png') ? 'image/png' : 'image/jpeg';
		return `data:${type};base64,${base64(readFileSync(p))}`;
	}
	return null;
}

export function base64(b: Uint8Array) {
	let s = '';
	for (let i = 0; i < b.length; i += 0x8000) s += String.fromCharCode(...b.subarray(i, i + 0x8000));
	return btoa(s);
}

type Node = { type: string; props: Record<string, unknown> };
const h = (type: string, style: Record<string, unknown>, ...children: unknown[]): Node => ({
	type,
	props: { style: { display: 'flex', ...style }, children: children.length === 1 ? children[0] : children.filter((c) => c != null && c !== false) }
});

/** The Legato mark (Logo.svelte): one slurred phrase ending on a note in the signal colour. */
const mark = (): Node => ({
	type: 'svg',
	props: {
		width: 40,
		height: 40,
		viewBox: '0 0 100 100',
		children: [
			{
				type: 'path',
				props: {
					d: 'M7 65 C14 65 17 24 27 24 S31 76 42 76 S50 24 61 24 S64 76 75 76 Q81 76 84 53',
					fill: 'none',
					stroke: C.ink,
					strokeWidth: 12.6,
					strokeLinecap: 'round',
					strokeLinejoin: 'round'
				}
			},
			{ type: 'circle', props: { cx: 89, cy: 29, r: 7.5, fill: C.signal } }
		]
	}
});

export interface Card {
	/** Small capitals above the name: "Model · Suno", "Maker". */
	eyebrow: string;
	name: string;
	logo?: string | null;
	/** A judge's round picture instead of a logo: their image as a data URL, or their initial on their colour. */
	avatar?: { url: string | null; data: string | null; initial: string; hue: number };
	/** One line under the name: what it is. */
	facts: string[];
	/** The headline result, in the signal colour; or a muted note when there is none. */
	highlight?: string;
	note?: string;
	/** The site's domain, bottom right (platforms show the full link themselves). */
	address: string;
}

function avatarNode(a: NonNullable<Card['avatar']>): Node {
	const round = { width: 148, height: 148, flexShrink: 0, borderRadius: 74, overflow: 'hidden' };
	if (a.data) return h('div', round, { type: 'img', props: { src: a.data, width: 148, height: 148, style: { objectFit: 'cover' } } });
	return h(
		'div',
		{ ...round, alignItems: 'center', justifyContent: 'center', backgroundColor: `hsl(${a.hue}, 55%, 45%)`, color: '#ffffff', fontSize: 70, fontWeight: 600, lineHeight: 1 },
		a.initial
	);
}

function layout(c: Card): Node {
	const logo = logoData(c.logo);
	const vector = c.logo?.endsWith('.svg');
	const size = c.name.length <= 14 ? 112 : c.name.length <= 22 ? 92 : c.name.length <= 32 ? 74 : 60;
	return h(
		'div',
		{
			width: 1200,
			height: 630,
			boxSizing: 'border-box', // the padding is inside the 630 px, not added to it
			flexDirection: 'column',
			justifyContent: 'space-between',
			padding: '72px 80px 64px',
			backgroundColor: C.bg,
			backgroundImage: 'radial-gradient(circle at 100% 0%, rgba(77,139,255,0.2), rgba(12,13,16,0) 55%)',
			color: C.ink,
			fontFamily: 'Inter Tight'
		},
		h(
			'div',
			{ alignItems: 'center', gap: 16, fontSize: 32, fontWeight: 600 },
			mark(),
			h('div', { letterSpacing: -0.6 }, 'Music Intelligence')
		),
		h(
			'div',
			{ flexDirection: 'column', gap: 22 },
			h('div', { fontFamily: 'JetBrains Mono', fontSize: 24, letterSpacing: 4, color: C.muted, textTransform: 'uppercase' }, c.eyebrow),
			h(
				'div',
				{ alignItems: 'center', gap: 36 },
				c.avatar ? avatarNode(c.avatar) : logo
					? h(
							'div',
							{
								width: 132,
								height: 132,
								flexShrink: 0,
								borderRadius: 30,
								overflow: 'hidden',
								alignItems: 'center',
								justifyContent: 'center',
								backgroundColor: vector ? '#ffffff' : 'transparent'
							},
							{ type: 'img', props: { src: logo, width: vector ? 100 : 132, height: vector ? 100 : 132, style: { objectFit: 'contain' } } }
						)
					: null,
				h('div', { fontSize: Math.round(size * 0.88), fontWeight: 600, letterSpacing: -size * 0.04, lineHeight: 1.02, maxWidth: logo || c.avatar ? 850 : 1040 }, c.name)
			),
			c.facts.length ? h('div', { fontSize: 30, color: C.ink2 }, c.facts.join('  ·  ')) : null
		),
		h(
			'div',
			{ justifyContent: 'space-between', alignItems: 'flex-end', gap: 40 },
			c.highlight
				? h('div', { fontSize: 34, fontWeight: 600, color: C.signal, maxWidth: 760 }, c.highlight)
				: h('div', { fontSize: 30, color: C.muted, maxWidth: 760 }, c.note ?? ''),
			h('div', { fontFamily: 'JetBrains Mono', fontSize: 26, color: C.ink2 }, c.address)
		)
	);
}

// ── A benchmark's leaderboard, as the share image draws it (shareImage.ts), sized for link previews ──

const AREA_COLOR: Record<string, string> = { create: '#ff7148', manipulate: '#6f93ff', understand: '#3ccf9f', interact: '#b98af0' };

export interface BoardCard {
	code: string;
	title: string;
	area: string;
	areaLabel: string;
	/** "105 blind votes · 11 systems rated · 16 Dec 2026" */
	meta: string;
	rows: { rank: number | null; name: string; logo?: string | null; open: boolean; rating: number; lo?: number; hi?: number }[];
	/** Rated systems beyond those shown. */
	more: number;
	address: string;
}

const label = (text: string, color: string, size = 20) =>
	h('div', { fontFamily: 'JetBrains Mono', fontSize: size, letterSpacing: size * 0.12, textTransform: 'uppercase', color }, text);

function boardLayout(b: BoardCard): Node {
	const tone = AREA_COLOR[b.area] ?? C.signal;
	const pad = 64;
	const plotW = 380;
	const rowH = b.rows.length > 5 ? 52 : 60;
	const vals = b.rows.flatMap((r) => [r.lo ?? r.rating, r.hi ?? r.rating]);
	const lo = Math.min(...vals) - 10;
	const hi = Math.max(...vals) + 10;
	const x = (v: number) => ((v - lo) / (hi - lo || 1)) * plotW;
	const rows = b.rows.map((r, i) => {
		const logo = logoData(r.logo);
		const vector = r.logo?.endsWith('.svg');
		const first = r.rank === 1;
		const dot = 16;
		return h(
			'div',
			{ alignItems: 'center', height: rowH, borderTop: i ? `1px solid ${C.line}` : 'none' },
			h('div', { width: 46, fontFamily: 'JetBrains Mono', fontSize: 22, color: first ? C.signal : C.muted }, String(r.rank ?? '–')),
			h(
				'div',
				{ width: 32, height: 32, flexShrink: 0, borderRadius: 8, overflow: 'hidden', alignItems: 'center', justifyContent: 'center', backgroundColor: logo && vector ? '#f4f5f7' : '#1c1f25', marginRight: 16 },
				logo
					? { type: 'img', props: { src: logo, width: vector ? 24 : 32, height: vector ? 24 : 32, style: { objectFit: 'contain' } } }
					: h('div', { fontSize: 17, fontWeight: 600, color: C.ink2 }, (r.name.match(/[A-Za-z0-9]/)?.[0] ?? '?').toUpperCase())
			),
			h(
				'div',
				{ flexGrow: 1, alignItems: 'center', gap: 12, overflow: 'hidden' },
				h('div', { fontSize: 27, fontWeight: 600, color: C.ink, whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis', maxWidth: 520 }, r.name),
				r.open ? label('Open', '#3ccf9f', 15) : null
			),
			// The 95% interval, a line with end ticks, and the rating as a ring (the leader's filled).
			h(
				'div',
				{ position: 'relative', width: plotW, height: rowH, flexShrink: 0, marginLeft: 24 },
				r.lo != null && r.hi != null
					? h('div', { position: 'absolute', left: x(r.lo), top: rowH / 2 - 6, width: Math.max(2, x(r.hi) - x(r.lo)), height: 12, borderLeft: '2px solid rgba(238,240,243,0.32)', borderRight: '2px solid rgba(238,240,243,0.32)' },
							h('div', { position: 'absolute', left: 0, right: 0, top: 5, height: 2, backgroundColor: 'rgba(238,240,243,0.32)' }))
					: null,
				h('div', { position: 'absolute', left: x(r.rating) - dot / 2, top: rowH / 2 - dot / 2, width: dot, height: dot, borderRadius: dot, border: `3px solid ${first ? C.signal : C.ink}`, backgroundColor: first ? C.signal : C.bg })
			),
			h('div', { width: 96, justifyContent: 'flex-end', fontFamily: 'JetBrains Mono', fontSize: 24, color: first ? C.ink : C.ink2 }, String(Math.round(r.rating)))
		);
	});
	return h(
		'div',
		{
			width: 1200,
			height: 630,
			boxSizing: 'border-box',
			flexDirection: 'column',
			padding: `${pad - 8}px ${pad}px ${pad - 16}px`,
			backgroundColor: C.bg,
			backgroundImage: `radial-gradient(circle at 100% 0%, ${tone}30, rgba(12,13,16,0) 55%)`,
			color: C.ink,
			fontFamily: 'Inter Tight'
		},
		h(
			'div',
			{ justifyContent: 'space-between', alignItems: 'center' },
			h('div', { alignItems: 'center', gap: 14, fontSize: 28, fontWeight: 600 }, mark(), h('div', { letterSpacing: -0.5 }, 'Music Intelligence')),
			h('div', { gap: 14 }, label(b.code, tone), label(`· ${b.areaLabel} · Leaderboard`, C.muted))
		),
		h('div', { marginTop: 26, fontSize: 66, fontWeight: 600, letterSpacing: -2.4, lineHeight: 1 }, b.title),
		h('div', { marginTop: 14 }, label(b.meta, C.muted, 18)),
		h('div', { marginTop: 22, flexDirection: 'column', flexGrow: 1, borderTop: `1px solid #353943` }, ...rows),
		h(
			'div',
			{ justifyContent: 'space-between', alignItems: 'center', paddingTop: 16, borderTop: `1px solid #353943` },
			h('div', { gap: 12, fontSize: 24 }, h('div', { fontWeight: 600 }, b.address), h('div', { color: C.muted }, '·  listen blind and vote')),
			b.more > 0 ? label(`+ ${b.more} more rated`, C.muted, 17) : h('div', {}, '')
		)
	);
}

export async function renderBoard(card: BoardCard): Promise<Uint8Array> {
	const key = JSON.stringify(card);
	const hit = cache.get(key);
	if (hit) return hit;
	await setup();
	const svg = await satori(boardLayout(card) as never, { width: 1200, height: 630, fonts });
	const png = new Resvg(svg, { fitTo: { mode: 'width', value: 1200 } }).render().asPng();
	if (cache.size > 400) cache.delete(cache.keys().next().value!);
	cache.set(key, png);
	return png;
}

/** Rendered images, by their content: a page's image is only drawn again when what it shows changes. */
const cache = new Map<string, Uint8Array>();

export async function render(card: Card): Promise<Uint8Array> {
	// An avatar's address names its content, so the picture itself stays out of the key.
	const key = JSON.stringify({ ...card, avatar: card.avatar && { ...card.avatar, data: !!card.avatar.data } });
	const hit = cache.get(key);
	if (hit) return hit;
	await setup();
	const svg = await satori(layout(card) as never, { width: 1200, height: 630, fonts });
	const png = new Resvg(svg, { fitTo: { mode: 'width', value: 1200 } }).render().asPng();
	if (cache.size > 400) cache.delete(cache.keys().next().value!);
	cache.set(key, png);
	return png;
}

export const pngResponse = (png: Uint8Array) =>
	new Response(png as BodyInit, { headers: { 'Content-Type': 'image/png', 'Cache-Control': 'public, max-age=3600, stale-while-revalidate=86400' } });

// ── A News story: its section in its colour, the headline, the date; waveforms drawn from its address ──

export interface NewsCard {
	section: string;
	/** A hex colour for the section (the CSS tokens' dark values). */
	tone: string;
	title: string;
	kind: 'article' | 'brief';
	/** "17 December 2026 · 6 min read". */
	meta: string;
	seed: string;
	address: string;
}

function waves(seed: string, tone: string): Node {
	let s = 2166136261;
	for (let i = 0; i < seed.length; i++) s = Math.imul(s ^ seed.charCodeAt(i), 16777619);
	const r = () => {
		s += 0x6d2b79f5;
		let t = s;
		t = Math.imul(t ^ (t >>> 15), t | 1);
		t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
		return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
	};
	const W = 1200;
	const H = 630;
	const paths = Array.from({ length: 6 }, (_, k) => {
		const y0 = H * (0.55 + (0.4 * k) / 6);
		const parts = Array.from({ length: 3 }, () => ({ f: 0.6 + r() * 4, a: 8 + r() * 40, p: r() * Math.PI * 2 }));
		let d = '';
		for (let x = 0; x <= W; x += 10) {
			const t = x / W;
			const y = y0 + Math.sin(Math.PI * t) ** 1.5 * parts.reduce((acc, q) => acc + q.a * Math.sin(q.f * Math.PI * 2 * t + q.p), 0);
			d += `${x === 0 ? 'M' : 'L'}${x},${y.toFixed(1)}`;
		}
		return { type: 'path', props: { d, fill: 'none', stroke: tone, strokeWidth: 2.5, strokeOpacity: 0.12 + r() * 0.3 } };
	});
	return { type: 'svg', props: { width: W, height: H, viewBox: `0 0 ${W} ${H}`, style: { position: 'absolute', left: 0, top: 0 }, children: paths } };
}

function newsLayout(n: NewsCard): Node {
	const len = n.title.length;
	const size = len <= 40 ? 80 : len <= 70 ? 66 : len <= 100 ? 56 : 46;
	return h(
		'div',
		{
			position: 'relative',
			width: 1200,
			height: 630,
			boxSizing: 'border-box',
			flexDirection: 'column',
			justifyContent: 'space-between',
			padding: '64px 80px 60px',
			backgroundColor: C.bg,
			color: C.ink,
			fontFamily: 'Inter Tight'
		},
		waves(n.seed, n.tone),
		h(
			'div',
			{ alignItems: 'center', justifyContent: 'space-between', paddingBottom: 22, borderBottom: `2px solid ${C.ink}` },
			h('div', { alignItems: 'center', gap: 14, fontSize: 28, fontWeight: 600 }, mark(), h('div', { letterSpacing: -0.6 }, 'Music Intelligence')),
			h('div', { fontSize: 40, fontWeight: 760, letterSpacing: -1.6 }, 'News')
		),
		h(
			'div',
			{ flexDirection: 'column', gap: 22 },
			label(n.kind === 'brief' ? `${n.section} · Short news` : n.section, n.tone, 22),
			h('div', { fontSize: size, fontWeight: 700, letterSpacing: -size * 0.035, lineHeight: 1.05, maxWidth: 1040 }, n.title)
		),
		h(
			'div',
			{ justifyContent: 'space-between', alignItems: 'flex-end', gap: 40 },
			h('div', { fontSize: 28, color: C.ink2 }, n.meta),
			h('div', { fontFamily: 'JetBrains Mono', fontSize: 24, color: C.muted }, n.address)
		)
	);
}

export async function renderNews(card: NewsCard): Promise<Uint8Array> {
	const key = JSON.stringify(card);
	const hit = cache.get(key);
	if (hit) return hit;
	await setup();
	const svg = await satori(newsLayout(card) as never, { width: 1200, height: 630, fonts });
	const png = new Resvg(svg, { fitTo: { mode: 'width', value: 1200 } }).render().asPng();
	if (cache.size > 400) cache.delete(cache.keys().next().value!);
	cache.set(key, png);
	return png;
}
