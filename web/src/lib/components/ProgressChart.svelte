<script lang="ts">
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import { isDay, systemHref, systemLabel, type LeaderboardRow, type System } from '#lib/api.ts';

	/**
	 * Rating against the model's release date: one dot per rated system, its 95%
	 * interval as a whisker, and a step line per weights group through the best
	 * rating reached so far, so the frontier and the open/closed gap are visible.
	 */
	let {
		rows,
		systems,
		focus,
		focusLabel = 'These models'
	}: {
		rows: LeaderboardRow[];
		systems: Record<string, System>;
		/** Systems to pick out (a maker's): drawn in colour and named; the rest of the board is grey context. */
		focus?: string[];
		focusLabel?: string;
	} = $props();

	type Group = 'open' | 'closed' | 'mine' | 'field';
	const GROUP_LABEL = $derived<Record<Group, string>>({ open: 'Open weights', closed: 'Closed', mine: focusLabel, field: 'Everyone else' });
	const GROUPS = $derived<Group[]>(focus ? ['mine', 'field'] : ['open', 'closed']);
	const DAY = 86_400_000;

	type Point = { id: string; label: string; logo?: string | null; href: string; group: Group; t: number; date: string; row: LeaderboardRow; rating: number; record: boolean };

	const points = $derived.by(() => {
		const out: Point[] = [];
		for (const row of rows) {
			const s = systems[row.system];
			if (row.rating == null || !isDay(s?.released)) continue;
			out.push({
				id: row.system,
				label: systemLabel(s, row.system),
				logo: s.logo,
				href: systemHref(s, row.system),
				group: focus ? (focus.includes(row.system) ? 'mine' : 'field') : s.weights === 'open' ? 'open' : 'closed',
				t: Date.parse(s.released + 'T00:00:00Z'),
				date: s.released,
				row,
				rating: row.rating,
				record: false
			});
		}
		// A record: the best rating in its group up to and including its date.
		for (const g of GROUPS) {
			let best = -Infinity;
			for (const p of out.filter((p) => p.group === g).sort((a, b) => a.t - b.t || b.rating - a.rating)) {
				if (p.rating > best) {
					best = p.rating;
					p.record = true;
				}
			}
		}
		return out;
	});

	/** Systems on the board that cannot be placed, and why. */
	const missing = $derived(
		rows
			.filter((r) => !focus || focus.includes(r.system))
			.filter((r) => r.rating == null || !isDay(systems[r.system]?.released))
			.map((r) => ({ label: systemLabel(systems[r.system], r.system), why: r.rating == null ? 'not rated yet' : systems[r.system]?.released ? 'no exact release day' : 'no release date' }))
	);

	let width = $state(720);
	const height = 340;
	const m = { top: 14, right: 20, bottom: 30, left: 52 };
	const iw = $derived(Math.max(200, width - m.left - m.right));
	const ih = height - m.top - m.bottom;

	const xDomain = $derived.by(() => {
		const ts = points.map((p) => p.t);
		const lo = Math.min(...ts), hi = Math.max(...ts);
		const pad = Math.max(20 * DAY, (hi - lo) * 0.06);
		return [lo - pad, hi + pad];
	});
	const yDomain = $derived.by(() => {
		const vals = points.flatMap((p) => [p.row.ci_low ?? p.rating, p.row.ci_high ?? p.rating]);
		const step = 100;
		return [Math.floor(Math.min(...vals) / step) * step, Math.ceil(Math.max(...vals) / step) * step];
	});
	const x = (t: number) => m.left + ((t - xDomain[0]) / (xDomain[1] - xDomain[0])) * iw;
	/** Systems released the same day sit side by side, 12px apart, in rating order. */
	const dodge = $derived.by(() => {
		const byDay = new Map<number, Point[]>();
		for (const p of points) byDay.set(p.t, [...(byDay.get(p.t) ?? []), p]);
		const out = new Map<string, number>();
		for (const same of byDay.values()) {
			same.sort((a, b) => b.rating - a.rating);
			same.forEach((p, i) => out.set(p.id, (i - (same.length - 1) / 2) * 12));
		}
		return out;
	});
	const px = (p: Point) => x(p.t) + (dodge.get(p.id) ?? 0);
	const y = (v: number) => m.top + ih - ((v - yDomain[0]) / (yDomain[1] - yDomain[0] || 1)) * ih;

	const yTicks = $derived.by(() => {
		const span = yDomain[1] - yDomain[0];
		const step = [100, 200, 250, 500, 1000].find((s) => span / s <= 6) ?? 1000;
		const out: number[] = [];
		for (let v = Math.ceil(yDomain[0] / step) * step; v <= yDomain[1]; v += step) out.push(v);
		return out;
	});
	/** Month starts, thinned to fit: every 1, 2, 3, 4, 6 or 12 months from the first. */
	const xTicks = $derived.by(() => {
		const months: Date[] = [];
		const d = new Date(xDomain[0]);
		let cur = new Date(Date.UTC(d.getUTCFullYear(), d.getUTCMonth() + 1, 1));
		while (cur.getTime() <= xDomain[1]) {
			months.push(cur);
			cur = new Date(Date.UTC(cur.getUTCFullYear(), cur.getUTCMonth() + 1, 1));
		}
		const fit = Math.max(2, Math.floor(iw / 70));
		const every = [1, 2, 3, 4, 6, 12].find((n) => months.length / n <= fit) ?? 12;
		return months.filter((_, i) => i % every === 0);
	});
	const monthFmt = new Intl.DateTimeFormat('en', { month: 'short', year: '2-digit', timeZone: 'UTC' });
	const dayFmt = new Intl.DateTimeFormat('en', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' });

	/** Step line through each group's records, carried on to the right edge. */
	const frontier = (g: Group) => {
		const rec = points.filter((p) => p.group === g && p.record).sort((a, b) => a.t - b.t);
		if (!rec.length) return '';
		let d = `M${px(rec[0])},${y(rec[0].rating)}`;
		for (let i = 1; i < rec.length; i++) d += ` H${px(rec[i])} V${y(rec[i].rating)}`;
		return d + ` H${m.left + iw}`;
	};

	let hover = $state<Point | null>(null);
	// Higher ratings drawn on top; a maker's own models above everyone else's.
	const ordered = $derived([...points].sort((a, b) => (a.group === 'mine' ? 1 : 0) - (b.group === 'mine' ? 1 : 0) || a.rating - b.rating));
	const fmt = (v: number) => Math.round(v).toString();
	/** Label to the right of the dot; to the left near the right edge, or when same-day neighbours sit to its right. */
	/** Named on the chart: each group's records, or, picking out a maker, every one of theirs. */
	const named = (p: Point) => (focus ? p.group === 'mine' : p.record);
	const labelLeft = (p: Point) => px(p) > m.left + iw - 150 || (dodge.get(p.id) ?? 0) < 0;
	/** Label heights, nudged apart so names near each other on the same side never overlap. */
	const labelY = $derived.by(() => {
		const out = new Map<string, number>();
		const placed: { x: number; y: number; left: boolean }[] = [];
		for (const p of points.filter(named).sort((a, b) => y(a.rating) - y(b.rating))) {
			const left = labelLeft(p);
			let ly = y(p.rating);
			for (const q of placed) if (q.left === left && Math.abs(q.x - px(p)) < 150 && ly - q.y < 15) ly = q.y + 15;
			placed.push({ x: px(p), y: ly, left });
			out.set(p.id, ly);
		}
		return out;
	});
</script>

{#if points.length}
	<div class="chart">
		<div class="legend" aria-hidden="true">
			{#each GROUPS as g (g)}
				<span class="key"><svg width="22" height="10"><line x1="1" y1="5" x2="21" y2="5" class="step g-{g}" /><circle cx="11" cy="5" r="4" class="dot g-{g}" /></svg>{GROUP_LABEL[g]}</span>
			{/each}
			<span class="key muted">Line: best rating so far · whisker: 95% interval</span>
		</div>
		<div class="plot" bind:clientWidth={width}>
			<svg {width} {height} role="img" aria-label="Rating by release date: {points.map((p) => `${p.label} ${fmt(p.rating)}, released ${p.date}`).join('; ')}">
				{#each yTicks as v (v)}
					<line class="grid" x1={m.left} x2={m.left + iw} y1={y(v)} y2={y(v)} />
					<text class="tick" x={m.left - 8} y={y(v)} dy="0.32em" text-anchor="end">{v}</text>
				{/each}
				{#each xTicks as mo (mo.getTime())}
					<line class="axis-tick" x1={x(mo.getTime())} x2={x(mo.getTime())} y1={m.top + ih} y2={m.top + ih + 4} />
					<text class="tick" x={x(mo.getTime())} y={m.top + ih + 18} text-anchor="middle">{monthFmt.format(mo)}</text>
				{/each}
				<line class="axis" x1={m.left} x2={m.left + iw} y1={m.top + ih} y2={m.top + ih} />

				{#each [...GROUPS].reverse() as g (g)}
					<path class="step g-{g}" d={frontier(g)} />
				{/each}

				{#each ordered as p (p.id)}
					{#if p.row.ci_low != null && p.row.ci_high != null && p.group !== 'field'}
						<line class="whisker g-{p.group}" x1={px(p)} x2={px(p)} y1={y(p.row.ci_low)} y2={y(p.row.ci_high)} />
					{/if}
				{/each}
				{#each ordered as p (p.id)}
					<a href={p.href} aria-label="{p.label}: rating {fmt(p.rating)}, released {dayFmt.format(new Date(p.t))}"
						onpointerenter={() => (hover = p)} onpointerleave={() => (hover = null)}
						onfocus={() => (hover = p)} onblur={() => (hover = null)}>
						<circle class="hit" cx={px(p)} cy={y(p.rating)} r="13" />
						<circle class="dot g-{p.group}" class:on={hover?.id === p.id} cx={px(p)} cy={y(p.rating)} r="5.5" />
					</a>
					{#if named(p)}
						<text class="label" x={px(p) + (labelLeft(p) ? -10 : 10)} y={labelY.get(p.id) ?? y(p.rating)} dy="0.32em" text-anchor={labelLeft(p) ? 'end' : 'start'}>{p.label}</text>
					{/if}
				{/each}
			</svg>
			{#if hover}
				<div class="tip" style:left="{px(hover)}px" style:top="{y(hover.rating)}px" class:flip={px(hover) > width - 220}>
					<strong class="who"><MakerLogo logo={hover.logo} name={hover.label} size={18} />{hover.label}</strong>
					<span class="row"><span class="sw g-{hover.group}"></span>{GROUP_LABEL[hover.group]}</span>
					<span class="row mono">Rating {fmt(hover.rating)}{#if hover.row.ci_low != null && hover.row.ci_high != null}&nbsp;({fmt(hover.row.ci_low)}–{fmt(hover.row.ci_high)}){/if}</span>
					{#if hover.row.rank != null}<span class="row mono">Rank {hover.row.rank}</span>{/if}
					<span class="row mono">Released {dayFmt.format(new Date(hover.t))}</span>
				</div>
			{/if}
		</div>
		{#if missing.length}
			<p class="note muted">Not plotted: {missing.map((x) => `${x.label} (${x.why})`).join(', ')}.</p>
		{/if}
	</div>
{/if}

<style>
	.who {
		display: inline-flex;
		align-items: center;
		gap: 7px;
	}
	.chart {
		--open: #00b894;
		--closed: #6a4ce2;
		border-top: 1px solid var(--line);
		border-radius: 0;
		background: none;
		padding: 16px 0 12px;
	}
	:global(:root[data-theme='dark']) .chart {
		--open: #00a888;
		--closed: #9887ef;
	}
	@media (prefers-color-scheme: dark) {
		:global(:root:not([data-theme='light'])) .chart {
			--open: #00a888;
			--closed: #9887ef;
		}
	}
	.legend {
		display: flex;
		flex-wrap: wrap;
		gap: 6px 18px;
		font-size: 0.85rem;
		color: var(--ink-2);
		margin-bottom: 8px;
	}
	.key {
		display: inline-flex;
		align-items: center;
		gap: 6px;
	}
	.plot {
		position: relative;
	}
	svg {
		display: block;
		overflow: visible;
	}
	.grid {
		stroke: var(--line);
		stroke-width: 1;
	}
	.axis {
		stroke: var(--line-strong);
	}
	.axis-tick {
		stroke: var(--line-strong);
	}
	.tick {
		font: 11px var(--font-mono);
		fill: var(--muted);
	}
	.step {
		fill: none;
		stroke-width: 2;
		stroke-dasharray: 5 4;
		opacity: 0.75;
	}
	.whisker {
		stroke-width: 2;
		stroke-linecap: round;
		opacity: 0.35;
	}
	.dot {
		stroke: var(--surface);
		stroke-width: 2;
		transition: r 0.12s;
	}
	.dot.on {
		r: 7.5;
	}
	.hit {
		fill: transparent;
	}
	a {
		cursor: pointer;
		outline: none;
	}
	a:focus-visible .dot {
		stroke: var(--ink);
	}
	.g-open {
		stroke: var(--open);
	}
	.g-closed {
		stroke: var(--closed);
	}
	.dot.g-open {
		fill: var(--open);
		stroke: var(--surface);
	}
	.dot.g-closed {
		fill: var(--closed);
		stroke: var(--surface);
	}
	.label {
		font-size: 12px;
		fill: var(--ink-2);
		paint-order: stroke;
		stroke: var(--surface);
		stroke-width: 4px;
		stroke-linejoin: round;
		pointer-events: none;
	}
	.tip {
		position: absolute;
		transform: translate(14px, -50%);
		pointer-events: none;
		display: grid;
		gap: 2px;
		min-width: 180px;
		padding: 8px 10px;
		border: 1px solid var(--line-strong);
		border-radius: 8px;
		background: var(--surface);
		box-shadow: var(--shadow);
		font-size: 0.82rem;
		color: var(--ink-2);
		z-index: 2;
	}
	.tip.flip {
		transform: translate(calc(-100% - 14px), -50%);
	}
	.tip strong {
		color: var(--ink);
	}
	.tip .row {
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.sw {
		width: 9px;
		height: 9px;
		border-radius: 50%;
	}
	.sw.g-open {
		background: var(--open);
	}
	.sw.g-closed {
		background: var(--closed);
	}
	/* Picking out one maker: its models in the accent, everyone else as grey context. */
	.g-mine {
		stroke: var(--signal);
	}
	.dot.g-mine {
		fill: var(--signal);
		stroke: var(--surface);
	}
	.sw.g-mine {
		background: var(--signal);
	}
	.g-field {
		stroke: var(--line-strong);
	}
	.dot.g-field {
		fill: var(--line-strong);
		stroke: var(--surface);
	}
	.sw.g-field {
		background: var(--line-strong);
	}
	.note {
		margin: 10px 0 0;
		font-size: 0.82rem;
	}
</style>
