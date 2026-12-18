<script lang="ts" module>
	export interface HistoryRow {
		system: string;
		rating: number;
		ci_low?: number;
		ci_high?: number;
		rank: number | null;
	}
	export interface History {
		points: { at: string; votes: number; rows: HistoryRow[] }[];
		systems: Record<string, import('#lib/api.ts').System>;
	}
</script>

<script lang="ts">
	// How a benchmark's ranking moved as votes came in: the board as it was computed
	// at each moment (GET /families/{slug}/history). Every system is a quiet line;
	// one, the leader unless you pick another, is drawn in the accent with its 95%
	// band. Rating or rank on the vertical axis; a crosshair reads every system at
	// one moment.
	import { SegmentGroup } from '@ark-ui/svelte/segment-group';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import { systemLabel } from '#lib/api.ts';

	let { history }: { history: History } = $props();
	const uid = Math.random().toString(36).slice(2, 8);

	/** Ratings from a handful of votes swing wildly: start where the board rests on this many. */
	const MIN_VOTES = 20;
	const pts = $derived.by(() => {
		const all = history.points.map((p) => ({ ...p, t: Date.parse(p.at) }));
		const i = all.findIndex((p) => p.votes >= MIN_VOTES);
		return i > 0 && all.length - i >= 2 ? all.slice(i) : all;
	});
	const trimmed = $derived(pts.length < history.points.length);
	const last = $derived(pts[pts.length - 1]);
	const label = (id: string) => systemLabel(history.systems[id], id);

	/** Systems in today's order, then any that dropped off the board. */
	const order = $derived.by(() => {
		const now = [...(last?.rows ?? [])].sort((a, b) => (a.rank ?? 999) - (b.rank ?? 999) || b.rating - a.rating).map((r) => r.system);
		const rest = [...new Set(pts.flatMap((p) => p.rows.map((r) => r.system)))].filter((id) => !now.includes(id));
		return [...now, ...rest];
	});
	const lastRow = (id: string) => last?.rows.find((r) => r.system === id);

	let mode = $state<'rating' | 'rank'>('rating');
	let picked = $state<string | null>(null);
	/** Hovering a name in the list previews it; hovering a line only thickens it, so the chart never moves under the pointer. */
	let peek = $state<string | null>(null);
	let near = $state<string | null>(null);
	const focus = $derived(peek ?? picked ?? order[0]);
	/** A system's brand colour (its model's, else its maker's); grey without one. */
	const color = (id: string) => history.systems[id]?.color ?? '#8a919e';

	let width = $state(720);
	const height = 320;
	const m = { top: 12, right: 16, bottom: 28, left: 48 };
	const iw = $derived(Math.max(200, width - m.left - m.right));
	const ih = height - m.top - m.bottom;

	const t0 = $derived(pts[0]?.t ?? 0);
	const t1 = $derived(Math.max(last?.t ?? 1, t0 + 1));
	const x = (t: number) => m.left + ((t - t0) / (t1 - t0)) * iw;

	const maxRank = $derived(Math.max(2, ...pts.flatMap((p) => p.rows.map((r) => r.rank ?? 0))));
	const yDomain = $derived.by((): [number, number] => {
		if (mode === 'rank') return [maxRank + 0.5, 0.5];
		// From the ratings alone, never the highlighted system's interval: picking another must not rescale the chart.
		const vals = pts.flatMap((p) => p.rows.map((r) => r.rating));
		const step = 50;
		return [Math.floor(Math.min(...vals) / step) * step, Math.ceil(Math.max(...vals) / step) * step];
	});
	const y = (v: number) => m.top + ih - ((v - yDomain[0]) / (yDomain[1] - yDomain[0] || 1)) * ih;
	const val = (r: HistoryRow) => (mode === 'rank' ? (r.rank ?? maxRank) : r.rating);

	const yTicks = $derived.by(() => {
		if (mode === 'rank') {
			const every = maxRank > 12 ? 2 : 1;
			return Array.from({ length: maxRank }, (_, i) => i + 1).filter((r) => r === 1 || r % every === 0);
		}
		const span = yDomain[1] - yDomain[0];
		const step = [50, 100, 200, 250, 500, 1000].find((s) => span / s <= 6) ?? 1000;
		const out: number[] = [];
		for (let v = Math.ceil(yDomain[0] / step) * step; v <= yDomain[1]; v += step) out.push(v);
		return out;
	});
	const DAY = 86_400_000;
	const xFmt = $derived(
		new Intl.DateTimeFormat('en-GB', t1 - t0 < 2 * DAY ? { hour: '2-digit', minute: '2-digit' } : t1 - t0 < 120 * DAY ? { day: 'numeric', month: 'short' } : { month: 'short', year: '2-digit' })
	);
	const xTicks = $derived.by(() => {
		const n = Math.max(2, Math.min(7, Math.floor(iw / 110)));
		return Array.from({ length: n }, (_, i) => t0 + ((t1 - t0) * i) / (n - 1));
	});
	const whenFmt = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' });

	/** A system's line, broken where it was not on the board. */
	const line = (id: string) => {
		let d = '';
		let open = false;
		for (const p of pts) {
			const r = p.rows.find((r) => r.system === id);
			if (!r) {
				open = false;
				continue;
			}
			// A rating holds until the next recompute: steps, not slopes.
			d += open ? `H${x(p.t).toFixed(1)}V${y(val(r)).toFixed(1)}` : `M${x(p.t).toFixed(1)},${y(val(r)).toFixed(1)}`;
			open = true;
		}
		return d;
	};
	/** The focused system's 95% band, as one area per unbroken stretch. */
	const band = $derived.by(() => {
		if (mode === 'rank') return '';
		const runs: { t: number; lo: number; hi: number }[][] = [[]];
		for (const p of pts) {
			const r = p.rows.find((r) => r.system === focus);
			if (r?.ci_low != null && r.ci_high != null) runs[runs.length - 1].push({ t: p.t, lo: r.ci_low, hi: r.ci_high });
			else if (runs[runs.length - 1].length) runs.push([]);
		}
		return runs
			.filter((r) => r.length > 1)
			.map((r) => {
				// Stepped like the line: each interval holds until the next board.
				const up = r.flatMap((q, i) => (i ? [[x(q.t), y(r[i - 1].hi)], [x(q.t), y(q.hi)]] : [[x(q.t), y(q.hi)]]));
				const down = [...r].reverse().flatMap((q, i, rev) => (i ? [[x(rev[i - 1].t), y(q.lo)], [x(q.t), y(q.lo)]] : [[x(q.t), y(q.lo)]]));
				return `M${[...up, ...down].map(([a, b]) => `${a.toFixed(1)},${b.toFixed(1)}`).join('L')}Z`;
			})
			.join('');
	});
	const focusEnd = $derived.by(() => {
		for (let i = pts.length - 1; i >= 0; i--) {
			const r = pts[i].rows.find((r) => r.system === focus);
			if (r) return { x: x(pts[i].t), y: y(val(r)) };
		}
		return null;
	});

	// The crosshair: the board nearest the pointer.
	let at = $state<number | null>(null);
	function move(e: PointerEvent) {
		const box = (e.currentTarget as SVGElement).getBoundingClientRect();
		const px = e.clientX - box.left;
		let best = 0;
		for (let i = 1; i < pts.length; i++) if (Math.abs(x(pts[i].t) - px) < Math.abs(x(pts[best].t) - px)) best = i;
		at = best;
	}
	const atPoint = $derived(at == null ? null : pts[at]);
	const atRows = $derived(atPoint ? [...atPoint.rows].sort((a, b) => (a.rank ?? 999) - (b.rank ?? 999) || b.rating - a.rating) : []);
	const fmt = (v: number) => Math.round(v).toString();
</script>

{#if pts.length >= 2}
	<div class="hist">
		<div class="bar">
			<SegmentGroup.Root class="seg" orientation="horizontal" value={mode} aria-label="Vertical axis" onValueChange={(d) => d.value && (mode = d.value as 'rating' | 'rank')}>
				<SegmentGroup.Indicator />
				<SegmentGroup.Item value="rating"><SegmentGroup.ItemText>Rating</SegmentGroup.ItemText><SegmentGroup.ItemHiddenInput /></SegmentGroup.Item>
				<SegmentGroup.Item value="rank"><SegmentGroup.ItemText>Rank</SegmentGroup.ItemText><SegmentGroup.ItemHiddenInput /></SegmentGroup.Item>
			</SegmentGroup.Root>
			<span class="key mono" aria-hidden="true">
				<svg width="22" height="10"><line x1="1" y1="5" x2="21" y2="5" class="k-focus" style:--c={color(focus)} /></svg><span class="kname">{label(focus)}</span>
				{#if mode === 'rating'}<svg width="16" height="10"><rect x="1" y="1" width="14" height="8" class="k-band" style:--c={color(focus)} /></svg>95% interval{/if}
				<span class="kmuted">Lines in each model's colour</span>
			</span>
		</div>

		<div class="body">
			<div class="plot" bind:clientWidth={width}>
				<svg
					{width}
					{height}
					role="img"
					aria-label="{mode === 'rank' ? 'Rank' : 'Rating'} of each system from {whenFmt.format(t0)} to {whenFmt.format(t1)}; {label(focus)} highlighted."
					onpointermove={move}
					onpointerleave={() => (at = null)}
				>
					{#each yTicks as v (v)}
						<line class="grid" x1={m.left} x2={m.left + iw} y1={y(v)} y2={y(v)} />
						<text class="tick" x={m.left - 8} y={y(v)} dy="0.32em" text-anchor="end">{mode === 'rank' ? `#${v}` : v}</text>
					{/each}
					{#each xTicks as t, i (i)}
						<text class="tick" x={x(t)} y={m.top + ih + 18} text-anchor={i === 0 ? 'start' : i === xTicks.length - 1 ? 'end' : 'middle'}>{xFmt.format(t)}</text>
					{/each}
					<line class="axis" x1={m.left} x2={m.left + iw} y1={m.top + ih} y2={m.top + ih} />

					<defs><clipPath id="hist-clip-{uid}"><rect x={m.left} y={m.top} width={iw} height={ih} /></clipPath></defs>
					{#if band}<path class="band" d={band} clip-path="url(#hist-clip-{uid})" style:--c={color(focus)} />{/if}
					{#each order as id (id)}
						{#if id !== focus}
							<path class="rest" class:near={near === id} d={line(id)} style:--c={color(id)} />
						{/if}
					{/each}
					<path class="focus" d={line(focus)} style:--c={color(focus)} />
					{#if focusEnd}<circle class="end" cx={focusEnd.x} cy={focusEnd.y} r="5" style:--c={color(focus)} />{/if}
					{#each order as id (id)}
						{#if id !== focus}
							<path class="hit" d={line(id)} role="presentation" onpointerenter={() => (near = id)} onpointerleave={() => (near = null)} onclick={() => (picked = id)} />
						{/if}
					{/each}

					{#if atPoint}
						<line class="cross" x1={x(atPoint.t)} x2={x(atPoint.t)} y1={m.top} y2={m.top + ih} />
						{#each atPoint.rows as r (r.system)}
							<circle class="pt" class:on={r.system === focus} cx={x(atPoint.t)} cy={y(val(r))} r={r.system === focus ? 5 : 3} style:--c={color(r.system)} />
						{/each}
					{/if}
				</svg>
				{#if atPoint}
					<div class="tip" style:left="{x(atPoint.t)}px" class:flip={x(atPoint.t) > width - 250}>
						<p class="when mono">{whenFmt.format(atPoint.t)} · {atPoint.votes.toLocaleString('en')} votes</p>
						<ol>
							{#each atRows.slice(0, 12) as r (r.system)}
								<li class:on={r.system === focus}>
									<span class="rk mono">{r.rank ?? '–'}</span><span class="nm"><i class="sw" style:--c={color(r.system)}></i>{label(r.system)}</span><span class="rt mono">{fmt(r.rating)}</span>
								</li>
							{/each}
						</ol>
						{#if atRows.length > 12}<p class="more mono">+ {atRows.length - 12} more</p>{/if}
					</div>
				{/if}
			</div>

			<ol class="who" aria-label="Pick a system to follow">
				{#each order as id (id)}
					{@const r = lastRow(id)}
					<li>
						<button
							class:on={id === focus}
							aria-pressed={id === focus}
							onclick={() => (picked = id)}
							onpointerenter={() => (peek = id)}
							onpointerleave={() => (peek = null)}
						>
							<span class="rk mono">{r?.rank ?? '–'}</span>
							<i class="sw" style:--c={color(id)} aria-hidden="true"></i>
							<MakerLogo logo={history.systems[id]?.logo} name={label(id)} size={18} />
							<span class="nm">{label(id)}</span>
							<span class="rt mono">{r ? fmt(r.rating) : ''}</span>
						</button>
					</li>
				{/each}
			</ol>
		</div>
		<p class="note">
			Each step is the ranking as it was computed then, from the votes counted then.{#if trimmed}
				{' '}Drawn from the first {MIN_VOTES} votes: before that, ratings rest on too few to mean much.{/if}
		</p>

		<div class="visually-hidden">
			<table>
				<caption>{label(focus)} over time</caption>
				<thead><tr><th>When</th><th>Votes</th><th>Rank</th><th>Rating</th><th>95% interval</th></tr></thead>
				<tbody>
					{#each pts as p (p.at)}
						{@const r = p.rows.find((r) => r.system === focus)}
						{#if r}<tr><td>{whenFmt.format(p.t)}</td><td>{p.votes}</td><td>{r.rank ?? '–'}</td><td>{fmt(r.rating)}</td><td>{r.ci_low != null && r.ci_high != null ? `${fmt(r.ci_low)}–${fmt(r.ci_high)}` : ''}</td></tr>{/if}
					{/each}
				</tbody>
			</table>
		</div>
	</div>
{/if}

<style>
	.hist {
		border-top: 1px solid var(--line);
		padding: 14px 0 4px;
	}
	.bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 10px 18px;
		margin-bottom: 10px;
	}
	.key {
		display: inline-flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 6px;
		font-size: 0.7rem;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.key svg + :global(*),
	.key svg {
		flex: none;
	}
	.key svg:not(:first-child) {
		margin-left: 10px;
	}
	/* Brand colours, nudged toward the text colour so dark ones still show on a dark page (and light ones on a light page). */
	.hist {
		--mix: 82%;
	}
	.k-focus {
		stroke: color-mix(in srgb, var(--c) var(--mix), var(--ink));
		stroke-width: 2.5;
	}
	.k-band {
		fill: color-mix(in srgb, var(--c) 22%, transparent);
	}
	.kname {
		max-width: 200px;
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
	}
	.kmuted {
		margin-left: 10px;
	}
	.sw {
		display: inline-block;
		flex: none;
		width: 10px;
		height: 3px;
		border-radius: 2px;
		background: color-mix(in srgb, var(--c) var(--mix), var(--ink));
	}
	.tip .sw {
		margin-right: 7px;
		vertical-align: 3px;
	}
	:global(.hist .seg) {
		position: relative;
		display: inline-grid;
		grid-auto-flow: column;
		grid-auto-columns: 1fr;
		padding: 2px;
		border: 1px solid var(--line);
		border-radius: 9px;
		background: var(--surface-2);
	}
	:global(.hist .seg [data-part='indicator']) {
		left: var(--left);
		top: var(--top);
		width: var(--width);
		height: var(--height);
		border-radius: 7px;
		background: var(--bg);
		box-shadow: 0 0 0 1px var(--line-strong);
		transition: left var(--dur-2) var(--ease-out);
	}
	:global(.hist .seg [data-part='item']) {
		position: relative;
		z-index: 1;
		padding: 4px 14px;
		font-size: 0.82rem;
		color: var(--muted);
		cursor: pointer;
		text-align: center;
	}
	:global(.hist .seg [data-part='item'][data-state='checked']) {
		color: var(--ink);
		font-weight: 600;
	}
	.body {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 250px;
		gap: 20px;
	}
	@media (max-width: 860px) {
		.body {
			grid-template-columns: 1fr;
		}
	}
	.plot {
		position: relative;
		min-width: 0;
	}
	svg {
		display: block;
		overflow: visible;
		touch-action: pan-y;
	}
	.grid {
		stroke: var(--line);
	}
	.axis {
		stroke: var(--line-strong);
	}
	.tick {
		font: 11px var(--font-mono);
		fill: var(--muted);
	}
	.rest {
		fill: none;
		stroke: color-mix(in srgb, var(--c) var(--mix), var(--ink));
		stroke-width: 1.5;
		stroke-linejoin: round;
		opacity: 0.6;
		transition:
			opacity var(--dur-1) ease,
			stroke-width var(--dur-1) ease;
		pointer-events: none;
	}
	.rest.near {
		opacity: 0.95;
		stroke-width: 2.25;
	}
	.hit {
		fill: none;
		stroke: transparent;
		stroke-width: 12;
		cursor: pointer;
	}
	.focus {
		fill: none;
		stroke: color-mix(in srgb, var(--c) var(--mix), var(--ink));
		stroke-width: 2.5;
		stroke-linejoin: round;
		stroke-linecap: round;
		pointer-events: none;
	}
	.band {
		fill: color-mix(in srgb, var(--c) 16%, transparent);
		pointer-events: none;
	}
	.end {
		fill: color-mix(in srgb, var(--c) var(--mix), var(--ink));
		stroke: var(--bg);
		stroke-width: 2;
	}
	.cross {
		stroke: var(--line-strong);
		stroke-dasharray: 3 3;
		pointer-events: none;
	}
	.pt {
		fill: var(--bg);
		stroke: color-mix(in srgb, var(--c) var(--mix), var(--ink));
		stroke-width: 1.5;
		pointer-events: none;
	}
	.pt.on {
		fill: color-mix(in srgb, var(--c) var(--mix), var(--ink));
		stroke: var(--bg);
		stroke-width: 2;
	}
	.tip {
		position: absolute;
		top: 8px;
		transform: translateX(14px);
		z-index: 2;
		min-width: 220px;
		padding: 8px 10px;
		border: 1px solid var(--line-strong);
		border-radius: 8px;
		background: var(--surface);
		box-shadow: var(--shadow);
		pointer-events: none;
		font-size: 0.8rem;
	}
	.tip.flip {
		transform: translateX(calc(-100% - 14px));
	}
	.tip .when,
	.tip .more {
		margin: 0 0 4px;
		font-size: 0.68rem;
		letter-spacing: 0.04em;
		color: var(--muted);
	}
	.tip .more {
		margin: 4px 0 0;
	}
	.tip ol {
		display: grid;
		gap: 1px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.tip li,
	.who button {
		display: grid;
		grid-template-columns: 22px 10px auto minmax(0, 1fr) auto;
		align-items: center;
		gap: 8px;
		color: var(--ink-2);
	}
	.tip li {
		grid-template-columns: 22px minmax(0, 1fr) auto;
	}
	.tip li.on {
		color: var(--ink);
		font-weight: 600;
	}
	.rk {
		font-size: 0.74rem;
		color: var(--muted);
	}
	.nm {
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
	}
	.rt {
		font-size: 0.78rem;
	}
	.who {
		margin: 0;
		padding: 0;
		list-style: none;
		border-top: 1px solid var(--line);
		align-self: start;
		max-height: 320px;
		overflow: auto;
	}
	.who li + li {
		border-top: 1px solid var(--line);
	}
	.who button {
		width: 100%;
		padding: 6px 8px 6px 6px;
		border: 0;
		border-left: 2px solid transparent;
		background: none;
		font: inherit;
		font-size: 0.84rem;
		text-align: left;
		cursor: pointer;
		transition:
			background var(--dur-1) ease,
			border-color var(--dur-1) ease;
	}
	.who button:hover {
		background: var(--surface-2);
	}
	.who button.on {
		border-left-color: var(--signal);
		background: var(--signal-soft);
		color: var(--ink);
	}
	.who button.on .nm {
		font-weight: 600;
	}
	.note {
		margin: 10px 0 0;
		font-size: 0.8rem;
		color: var(--muted);
	}
</style>
