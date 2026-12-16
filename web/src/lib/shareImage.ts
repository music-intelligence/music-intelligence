/**
 * A benchmark's leaderboard drawn as an image to share on social networks, made
 * in the browser on a canvas (nothing is uploaded), in the site's design: the
 * Legato mark, one sans, mono labels, hairlines, signal blue. Each rated system
 * is one compact row: rank, maker logo, name, open weights as a word, and its
 * rating as a ring on its 95% interval (the leader's filled), as on the page.
 * Ratings have no true zero, so they are drawn as positions, never as bars.
 */
import { systemLabel, type LeaderboardRow, type System } from '#lib/api.ts';

export type ShareFormat = 'wide' | 'square';
export type ShareTheme = 'dark' | 'light';

/** Wide suits X, LinkedIn, Bluesky and link previews; square suits Instagram and Threads. */
export const FORMATS: Record<ShareFormat, { w: number; h: number; rows: number }> = {
	wide: { w: 1200, h: 675, rows: 10 },
	square: { w: 1080, h: 1080, rows: 16 }
};

// The site's own tokens (app.css), so the image looks like the page it came from.
const THEMES = {
	dark: { bg: '#0c0d10', ink: '#eef0f3', ink2: '#c4c9d2', muted: '#8a919e', line: '#23262e', strong: '#353943', signal: '#4d8bff', soft: '#15203a', ok: '#3ccf9f', tile: '#1c1f25' },
	light: { bg: '#ffffff', ink: '#0f1729', ink2: '#364152', muted: '#697586', line: '#e7e9ee', strong: '#d0d5dd', signal: '#2563eb', soft: '#ecf2ff', ok: '#0e9f6e', tile: '#f2f4f7' }
};
const AREA_COLOR = {
	dark: { create: '#ff7148', manipulate: '#6f93ff', understand: '#3ccf9f', interact: '#b98af0' },
	light: { create: '#e2461e', manipulate: '#2f5bd3', understand: '#13876a', interact: '#8a45d1' }
};
const AREA_NAME = { create: 'Create', manipulate: 'Manipulate', understand: 'Understand', interact: 'Interact' };
export type ShareArea = keyof typeof AREA_NAME;

const SANS = '"Inter Tight Variable", ui-sans-serif, system-ui, sans-serif';
const MONO = '"JetBrains Mono Variable", ui-monospace, Menlo, monospace';
// The Legato mark (Logo.svelte), on its 100 × 100 grid.
const MARK = 'M7 65 C14 65 17 24 27 24 S31 76 42 76 S50 24 61 24 S64 76 75 76 Q81 76 84 53';

export interface ShareInput {
	code: string;
	title: string;
	/** The family's area, for the code's colour. */
	area?: ShareArea;
	url: string;
	votesRated: number;
	computedAt: string;
	rows: LeaderboardRow[];
	systems: Record<string, System>;
}

const logoCache = new Map<string, Promise<HTMLImageElement | null>>();
function loadLogo(file: string): Promise<HTMLImageElement | null> {
	if (!logoCache.has(file))
		logoCache.set(
			file,
			new Promise((resolve) => {
				const img = new Image();
				img.onload = () => resolve(img);
				img.onerror = () => resolve(null);
				img.src = `/logos/${file}`;
			})
		);
	return logoCache.get(file)!;
}

/** The text cut to fit maxWidth, with an ellipsis. */
function fit(ctx: CanvasRenderingContext2D, text: string, maxWidth: number) {
	if (ctx.measureText(text).width <= maxWidth) return text;
	let t = text;
	while (t.length > 1 && ctx.measureText(t + '…').width > maxWidth) t = t.slice(0, -1);
	return t.trimEnd() + '…';
}

/** Mono capitals with tracking, as the site's labels; returns the width drawn. */
function label(ctx: CanvasRenderingContext2D, text: string, x: number, y: number, size: number, color: string, align: 'left' | 'right' = 'left') {
	ctx.font = `500 ${size}px ${MONO}`;
	ctx.fillStyle = color;
	(ctx as CanvasRenderingContext2D & { letterSpacing: string }).letterSpacing = `${(size * 0.1).toFixed(1)}px`;
	const t = text.toUpperCase();
	const wd = ctx.measureText(t).width;
	ctx.fillText(t, align === 'right' ? x - wd : x, y);
	(ctx as CanvasRenderingContext2D & { letterSpacing: string }).letterSpacing = '0px';
	return wd;
}

function line(ctx: CanvasRenderingContext2D, x1: number, y1: number, x2: number, y2: number, color: string, width = 1) {
	ctx.strokeStyle = color;
	ctx.lineWidth = width;
	ctx.beginPath();
	ctx.moveTo(x1, y1);
	ctx.lineTo(x2, y2);
	ctx.stroke();
}

/** Draws the image on the canvas (sized for the format, at 2× for sharp text). */
export async function drawShareImage(canvas: HTMLCanvasElement, input: ShareInput, format: ShareFormat, theme: ShareTheme) {
	const { w, h, rows: maxRows } = FORMATS[format];
	const c = THEMES[theme];
	const wide = format === 'wide';
	const scale = 2;
	canvas.width = w * scale;
	canvas.height = h * scale;
	const ctx = canvas.getContext('2d')!;
	ctx.setTransform(scale, 0, 0, scale, 0, 0);
	ctx.textBaseline = 'alphabetic';

	await Promise.all([document.fonts.load(`700 40px ${SANS}`), document.fonts.load(`600 20px ${SANS}`), document.fonts.load(`500 16px ${MONO}`)]).catch(() => {});
	const allRated = input.rows.filter((r) => r.rating != null);
	const rated = allRated.slice(0, maxRows);
	const more = allRated.length - rated.length;
	const logos = await Promise.all(rated.map((r) => (input.systems[r.system]?.logo ? loadLogo(input.systems[r.system]!.logo!) : Promise.resolve(null))));
	const areaColor = input.area ? AREA_COLOR[theme][input.area] : c.signal;

	const pad = wide ? 56 : 64;
	ctx.fillStyle = c.bg;
	ctx.fillRect(0, 0, w, h);
	// A soft wash of the area's colour in the top corner, as the page's hero.
	const glow = ctx.createRadialGradient(w, 0, 0, w, 0, w * 0.7);
	glow.addColorStop(0, areaColor + (theme === 'dark' ? '26' : '1a'));
	glow.addColorStop(1, areaColor + '00');
	ctx.fillStyle = glow;
	ctx.fillRect(0, 0, w, h);

	// ── Masthead: the mark and name; the benchmark's code, area and kind on the right ──
	let y = pad;
	const ms = 30;
	ctx.save();
	ctx.translate(pad, y - 4);
	ctx.scale(ms / 100, ms / 100);
	ctx.strokeStyle = c.ink;
	ctx.lineWidth = 12.6;
	ctx.lineCap = 'round';
	ctx.lineJoin = 'round';
	ctx.stroke(new Path2D(MARK));
	ctx.fillStyle = c.signal;
	ctx.beginPath();
	ctx.arc(89, 29, 7.5, 0, Math.PI * 2);
	ctx.fill();
	ctx.restore();
	ctx.fillStyle = c.ink;
	ctx.font = `700 21px ${SANS}`;
	(ctx as CanvasRenderingContext2D & { letterSpacing: string }).letterSpacing = '-0.4px';
	ctx.fillText('Music Intelligence', pad + ms + 12, y + 17);
	(ctx as CanvasRenderingContext2D & { letterSpacing: string }).letterSpacing = '0px';
	const kind = `${input.area ? AREA_NAME[input.area] + ' · ' : ''}Leaderboard`;
	const kw = label(ctx, kind, w - pad, y + 16, 13, c.muted, 'right');
	label(ctx, `${input.code} · `, w - pad - kw, y + 16, 13, areaColor, 'right');

	// ── Title and what the ranking stands on ──
	y += wide ? 82 : 104;
	ctx.fillStyle = c.ink;
	ctx.font = `700 ${wide ? 50 : 62}px ${SANS}`;
	(ctx as CanvasRenderingContext2D & { letterSpacing: string }).letterSpacing = `${wide ? -1.6 : -2}px`;
	ctx.fillText(fit(ctx, input.title, w - pad * 2), pad - 2, y);
	(ctx as CanvasRenderingContext2D & { letterSpacing: string }).letterSpacing = '0px';
	y += wide ? 32 : 40;
	const date = new Date(input.computedAt).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' });
	label(ctx, `${input.votesRated.toLocaleString('en')} blind votes · ${allRated.length} systems rated · ${date}`, pad, y, 13, c.muted);

	// ── Column heads, then the rows on hairlines ──
	const footerH = wide ? 50 : 60;
	y += wide ? 30 : 40;
	const rankW = wide ? 34 : 38;
	const ratingW = wide ? 54 : 58;
	const plotR = w - pad - ratingW - 18;
	const plotW = wide ? 460 : 400;
	const plotL = plotR - plotW;
	label(ctx, '#', pad, y, 11, c.muted);
	label(ctx, 'System', pad + rankW, y, 11, c.muted);
	label(ctx, '95% interval', plotL, y, 11, c.muted);
	label(ctx, 'Rating', w - pad, y, 11, c.muted, 'right');
	y += 10;
	line(ctx, pad, y, w - pad, y, c.strong);

	const top = y;
	const avail = h - pad - footerH - top;
	// Rows share the room; with few systems they grow, up to a limit, rather than leave a gap.
	const rowH = Math.min(wide ? 44 : 58, avail / Math.max(rated.length, wide ? 8 : 11));
	const logoS = Math.round(rowH * 0.56);
	const nameX = pad + rankW + logoS + 12;
	const lo = Math.min(...rated.map((r) => r.ci_low ?? r.rating!)) - 10;
	const hi = Math.max(...rated.map((r) => r.ci_high ?? r.rating!)) + 10;
	const px = (v: number) => plotL + ((v - lo) / (hi - lo || 1)) * plotW;
	const fs = Math.round(rowH * (wide ? 0.42 : 0.4));

	rated.forEach((r, i) => {
		const s = input.systems[r.system];
		const rowTop = top + i * rowH;
		const mid = rowTop + rowH / 2;
		if (i > 0) line(ctx, pad, rowTop, w - pad, rowTop, c.line);
		const first = r.rank === 1;
		// Rank
		ctx.fillStyle = first ? c.signal : c.muted;
		ctx.font = `${first ? 700 : 500} ${Math.round(fs * 0.86)}px ${MONO}`;
		ctx.fillText(String(r.rank ?? '–'), pad, mid + fs * 0.34);
		// Logo: an app icon fills its tile, a vector mark sits on a light tile, else the initial.
		const lx = pad + rankW;
		const ly = mid - logoS / 2;
		const img = logos[i];
		const svg = s?.logo?.endsWith('.svg');
		ctx.save();
		ctx.beginPath();
		ctx.roundRect(lx, ly, logoS, logoS, logoS * 0.24);
		ctx.fillStyle = img && svg ? '#f4f5f7' : c.tile;
		ctx.fill();
		ctx.clip();
		if (img) {
			const m = svg ? logoS * 0.16 : 0;
			ctx.drawImage(img, lx + m, ly + m, logoS - m * 2, logoS - m * 2);
		} else {
			ctx.fillStyle = c.ink2;
			ctx.font = `600 ${Math.round(logoS * 0.5)}px ${SANS}`;
			const ch = ((s?.name ?? r.system).match(/[A-Za-z0-9]/)?.[0] ?? '?').toUpperCase();
			ctx.fillText(ch, lx + (logoS - ctx.measureText(ch).width) / 2, mid + logoS * 0.18);
		}
		ctx.restore();
		// Name, then open weights as a plain word
		const open = s?.weights === 'open';
		ctx.font = `${first ? 650 : 550} ${fs}px ${SANS}`;
		const tagW = open ? (wide ? 62 : 66) : 0;
		const name = fit(ctx, systemLabel(s, r.system), plotL - nameX - 28 - tagW);
		ctx.fillStyle = c.ink;
		ctx.fillText(name, nameX, mid + fs * 0.35);
		if (open) {
			const nx = nameX + ctx.measureText(name).width + 10;
			label(ctx, 'Open', nx, mid + fs * 0.3, Math.round(fs * 0.62), c.ok);
		}
		// 95% interval (a thin line with end ticks) and the rating (a ring; the leader's filled)
		if (r.ci_low != null && r.ci_high != null) {
			const a = px(r.ci_low);
			const b = px(r.ci_high);
			const ink = theme === 'dark' ? 'rgba(238,240,243,0.32)' : 'rgba(15,23,41,0.3)';
			line(ctx, a, mid, b, mid, ink, 2);
			line(ctx, a, mid - 4, a, mid + 4, ink, 1);
			line(ctx, b, mid - 4, b, mid + 4, ink, 1);
		}
		const rr = Math.max(4.5, rowH * 0.12);
		ctx.beginPath();
		ctx.arc(px(r.rating!), mid, rr, 0, Math.PI * 2);
		ctx.fillStyle = first ? c.signal : c.bg;
		ctx.fill();
		ctx.lineWidth = 2;
		ctx.strokeStyle = first ? c.signal : c.ink;
		ctx.stroke();
		// Rating
		ctx.fillStyle = first ? c.ink : c.ink2;
		ctx.font = `${first ? 700 : 500} ${Math.round(fs * 0.9)}px ${MONO}`;
		const val = String(Math.round(r.rating!));
		ctx.fillText(val, w - pad - ctx.measureText(val).width, mid + fs * 0.34);
	});

	// ── Footer: how many more, and where to see it all and vote ──
	const fy = h - pad + 4;
	line(ctx, pad, fy - 28, w - pad, fy - 28, c.strong);
	ctx.font = `600 ${wide ? 16 : 18}px ${SANS}`;
	ctx.fillStyle = c.ink;
	const site = input.url.replace(/^https?:\/\//, '');
	ctx.fillText(site, pad, fy);
	const sw = ctx.measureText(site).width;
	ctx.font = `400 ${wide ? 16 : 18}px ${SANS}`;
	ctx.fillStyle = c.muted;
	ctx.fillText('  ·  listen blind and vote', pad + sw, fy);
	if (more > 0) label(ctx, `+ ${more} more rated`, w - pad, fy - 1, 12, c.muted, 'right');
}

/** The canvas as a PNG file. */
export function canvasFile(canvas: HTMLCanvasElement, name: string): Promise<File> {
	return new Promise((resolve, reject) =>
		canvas.toBlob((b) => (b ? resolve(new File([b], name, { type: 'image/png' })) : reject(new Error('Could not make the image'))), 'image/png')
	);
}
