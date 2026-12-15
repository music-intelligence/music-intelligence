<script lang="ts">
	// Votes per day, stacked by kind of judge (people, AI judges, guests), with
	// a hover tooltip per day and the same numbers as a table for screen
	// readers. Colours are the site's blue, green and purple, checked with the
	// dataviz palette validator for light and dark.
	import type { AdminOverview } from '#lib/api.ts';

	let { days }: { days: AdminOverview['days'] } = $props();

	const SERIES = [
		{ key: 'person', label: 'People' },
		{ key: 'service', label: 'AI judges' },
		{ key: 'guest', label: 'Guests' }
	] as const;

	let width = $state(600);
	const H = 180;
	const PAD = { top: 10, right: 4, bottom: 22, left: 30 };
	const total = (d: AdminOverview['days'][number]) => d.person + d.service + d.guest;
	const max = $derived(Math.max(4, ...days.map(total)));
	// A round top for the axis: 1, 2, 2.5 or 5 times a power of ten, in 4 steps.
	const top = $derived.by(() => {
		const raw = max / 4;
		const p = 10 ** Math.floor(Math.log10(raw));
		const step = [1, 2, 2.5, 5, 10].map((m) => m * p).find((s) => s >= raw && Number.isInteger(s))!;
		return { step, top: step * 4 };
	});
	const plotW = $derived(Math.max(100, width - PAD.left - PAD.right));
	const plotH = H - PAD.top - PAD.bottom;
	const slot = $derived(plotW / Math.max(1, days.length));
	const barW = $derived(Math.max(3, Math.min(22, slot - 4)));
	const y = (v: number) => PAD.top + plotH - (v / top.top) * plotH;
	const sums = $derived(SERIES.map((s) => days.reduce((n, d) => n + d[s.key], 0)));

	let hover = $state<number | null>(null);
	const label = (iso: string) => new Date(iso + 'T12:00:00Z').toLocaleDateString(undefined, { month: 'short', day: 'numeric' });

	/** A bar segment's path: square bottom, 4px round top only on the top segment. */
	function seg(x: number, y0: number, y1: number, w: number, round: boolean) {
		const h = y0 - y1;
		if (h <= 0) return '';
		const r = round ? Math.min(4, w / 2, h) : 0;
		return `M${x},${y0} V${y1 + r} Q${x},${y1} ${x + r},${y1} H${x + w - r} Q${x + w},${y1} ${x + w},${y1 + r} V${y0} Z`;
	}
</script>

<div class="chart">
	<ul class="legend">
		{#each SERIES as s, i (s.key)}
			<li><span class="swatch s-{s.key}"></span>{s.label} <span class="mono muted">{sums[i].toLocaleString('en-US')}</span></li>
		{/each}
	</ul>
	<div class="plot" bind:clientWidth={width}>
		<svg {width} height={H} role="img" aria-label="Votes per day for the last {days.length} days, by kind of judge" onmouseleave={() => (hover = null)}>
			{#each [0, 1, 2, 3, 4] as t (t)}
				<line class="grid" x1={PAD.left} x2={width - PAD.right} y1={y(t * top.step)} y2={y(t * top.step)} />
				<text class="tick" x={PAD.left - 6} y={y(t * top.step)} dy="0.32em" text-anchor="end">{t * top.step}</text>
			{/each}
			{#each days as d, i (d.day)}
				{@const x = PAD.left + i * slot + (slot - barW) / 2}
				{@const stack = SERIES.map((s) => d[s.key])}
				{@const last = stack.findLastIndex((v) => v > 0)}
				<g class:dim={hover != null && hover !== i}>
					{#each SERIES as s, k (s.key)}
						{@const below = stack.slice(0, k).reduce((a, b) => a + b, 0)}
						{#if stack[k] > 0}
							<!-- a 2px surface gap between stacked segments -->
							<path class="s-{s.key}" d={seg(x, y(below) - (k > 0 ? 1 : 0), y(below + stack[k]) + (k < last ? 1 : 0), barW, k === last)} />
						{/if}
					{/each}
				</g>
				{#if i % 7 === (days.length - 1) % 7}
					<text class="tick" x={x + barW / 2} y={H - 6} text-anchor="middle">{label(d.day)}</text>
				{/if}
				<!-- the hit target is the whole day's column -->
				<rect class="hit" x={PAD.left + i * slot} y={PAD.top} width={slot} height={plotH} onmouseenter={() => (hover = i)} role="presentation" />
			{/each}
		</svg>
		{#if hover != null}
			{@const d = days[hover]}
			{@const cx = PAD.left + hover * slot + slot / 2}
			<div class="tip" style:left="{Math.min(Math.max(cx, 80), width - 80)}px">
				<strong>{label(d.day)}</strong>
				{#each SERIES as s (s.key)}
					<span class="row"><span class="swatch s-{s.key}"></span>{s.label}<span class="v">{d[s.key]}</span></span>
				{/each}
				<span class="row sum">Votes<span class="v">{total(d)}</span></span>
				<span class="row muted">Battles dealt<span class="v">{d.dealt}</span></span>
			</div>
		{/if}
	</div>
	<table class="sr">
		<caption>Votes per day by kind of judge</caption>
		<thead><tr><th>Day</th>{#each SERIES as s (s.key)}<th>{s.label}</th>{/each}<th>Dealt</th></tr></thead>
		<tbody>
			{#each days as d (d.day)}
				<tr><td>{d.day}</td><td>{d.person}</td><td>{d.service}</td><td>{d.guest}</td><td>{d.dealt}</td></tr>
			{/each}
		</tbody>
	</table>
</div>

<style>
	.chart {
		--s-person: #2f5bd3;
		--s-service: #13876a;
		--s-guest: #8a45d1;
	}
	:global(:root[data-theme='dark']) .chart {
		--s-person: #6f93ff;
		--s-service: #2fb488;
		--s-guest: #a47ae6;
	}
	@media (prefers-color-scheme: dark) {
		:global(:root:not([data-theme='light'])) .chart {
			--s-person: #6f93ff;
			--s-service: #2fb488;
			--s-guest: #a47ae6;
		}
	}
	.legend {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 16px;
		list-style: none;
		margin: 0 0 8px;
		padding: 0;
		font-size: 0.82rem;
		color: var(--ink-2);
	}
	.legend li {
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.swatch {
		width: 10px;
		height: 10px;
		border-radius: 3px;
		flex: none;
		background: var(--c);
	}
	.s-person {
		--c: var(--s-person);
		fill: var(--s-person);
	}
	.s-service {
		--c: var(--s-service);
		fill: var(--s-service);
	}
	.s-guest {
		--c: var(--s-guest);
		fill: var(--s-guest);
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
	.tick {
		fill: var(--muted);
		font-family: var(--font-mono);
		font-size: 10px;
	}
	g {
		transition: opacity 0.12s;
	}
	g.dim {
		opacity: 0.35;
	}
	.hit {
		fill: transparent;
	}
	.tip {
		position: absolute;
		top: -6px;
		translate: -50% -100%;
		display: flex;
		flex-direction: column;
		gap: 3px;
		min-width: 150px;
		padding: 9px 11px;
		border-radius: 10px;
		border: 1px solid var(--line-strong);
		background: var(--surface);
		box-shadow: var(--shadow);
		font-size: 0.8rem;
		pointer-events: none;
		z-index: 2;
	}
	.tip .row {
		display: flex;
		align-items: center;
		gap: 6px;
		color: var(--ink-2);
	}
	.tip .v {
		margin-left: auto;
		font-family: var(--font-mono);
		color: var(--ink);
		font-variant-numeric: tabular-nums;
	}
	.tip .sum {
		border-top: 1px solid var(--line);
		padding-top: 3px;
		margin-top: 2px;
		font-weight: 600;
	}
	.sr {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0 0 0 0);
	}
</style>
