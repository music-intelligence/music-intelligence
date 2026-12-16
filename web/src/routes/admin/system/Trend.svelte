<script lang="ts">
	// One metric over the last hour: a thin line over a faint area, its latest
	// value large above it, and a crosshair that reads any moment.
	let {
		label,
		points,
		format,
		max: fixedMax
	}: { label: string; points: { t: number; v: number }[]; format: (v: number) => string; max?: number } = $props();

	let width = $state(300);
	const height = 72;
	const lo = 0;
	const hi = $derived(Math.max(fixedMax ?? 0, ...points.map((p) => p.v), 1e-9) * (fixedMax ? 1 : 1.15));
	const t0 = $derived(points[0]?.t ?? 0);
	const t1 = $derived(Math.max(points[points.length - 1]?.t ?? 1, t0 + 1));
	const x = (t: number) => ((t - t0) / (t1 - t0)) * width;
	const y = (v: number) => height - 2 - ((v - lo) / (hi - lo)) * (height - 6);
	const line = $derived(points.map((p, i) => `${i ? 'L' : 'M'}${x(p.t).toFixed(1)},${y(p.v).toFixed(1)}`).join(''));
	const area = $derived(points.length ? `${line}L${x(t1).toFixed(1)},${height}L${x(t0).toFixed(1)},${height}Z` : '');
	const latest = $derived(points[points.length - 1]);
	const peak = $derived(points.length ? Math.max(...points.map((p) => p.v)) : 0);

	let at = $state<number | null>(null);
	function move(e: PointerEvent) {
		const bx = (e.currentTarget as Element).getBoundingClientRect();
		const px = e.clientX - bx.left;
		let best = 0;
		for (let i = 1; i < points.length; i++) if (Math.abs(x(points[i].t) - px) < Math.abs(x(points[best].t) - px)) best = i;
		at = best;
	}
	const shown = $derived(at == null ? latest : points[at]);
	const time = new Intl.DateTimeFormat('en-GB', { hour: '2-digit', minute: '2-digit', second: '2-digit' });
</script>

<figure class="trend">
	<figcaption>
		<span class="lbl mono">{label}</span>
		<span class="val">{shown ? format(shown.v) : '–'}</span>
		<span class="sub mono">{at != null && shown ? time.format(shown.t) : `peak ${format(peak)}`}</span>
	</figcaption>
	<div class="plot" bind:clientWidth={width}>
		{#if points.length > 1}
			<svg {width} {height} role="img" aria-label="{label} over the last hour: now {latest ? format(latest.v) : '–'}, peak {format(peak)}" onpointermove={move} onpointerleave={() => (at = null)}>
				<path class="area" d={area} />
				<path class="line" d={line} />
				{#if at != null}
					<line class="cross" x1={x(points[at].t)} x2={x(points[at].t)} y1="0" y2={height} />
					<circle class="dot" cx={x(points[at].t)} cy={y(points[at].v)} r="3.5" />
				{:else if latest}
					<circle class="dot" cx={x(latest.t)} cy={y(latest.v)} r="3" />
				{/if}
			</svg>
		{:else}
			<p class="wait mono">Collecting: a reading every 10 s</p>
		{/if}
	</div>
</figure>

<style>
	.trend {
		margin: 0;
		padding: 14px 0 0;
		border-top: 1px solid var(--line);
		min-width: 0;
	}
	figcaption {
		display: grid;
		grid-template-columns: 1fr auto;
		align-items: baseline;
		gap: 2px 10px;
		margin-bottom: 8px;
	}
	.lbl {
		grid-column: 1 / -1;
		font-size: 0.68rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.val {
		font-size: 1.5rem;
		font-weight: 650;
		letter-spacing: -0.02em;
		font-variant-numeric: tabular-nums;
	}
	.sub {
		font-size: 0.7rem;
		color: var(--muted);
	}
	svg {
		display: block;
		overflow: visible;
		touch-action: pan-y;
	}
	.area {
		fill: color-mix(in srgb, var(--signal) 12%, transparent);
	}
	.line {
		fill: none;
		stroke: var(--signal);
		stroke-width: 2;
		stroke-linejoin: round;
	}
	.cross {
		stroke: var(--line-strong);
		stroke-dasharray: 3 3;
	}
	.dot {
		fill: var(--signal);
		stroke: var(--bg);
		stroke-width: 2;
	}
	.wait {
		height: 72px;
		margin: 0;
		display: grid;
		place-items: center;
		font-size: 0.7rem;
		color: var(--muted);
		border: 1px dashed var(--line);
		border-radius: 6px;
	}
</style>
