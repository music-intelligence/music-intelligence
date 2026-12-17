<script lang="ts">
	// A story's cover when it has no picture: waveforms drawn from its address, in its
	// section's colour, so every story gets its own and it never changes.
	let { seed, tone, label = '', ratio = '16 / 9', size = 'lg' }: { seed: string; tone: string; label?: string; ratio?: string; size?: 'lg' | 'sm' } = $props();

	function rng(s: string) {
		let h = 2166136261;
		for (let i = 0; i < s.length; i++) h = Math.imul(h ^ s.charCodeAt(i), 16777619);
		return () => {
			h += 0x6d2b79f5;
			let t = h;
			t = Math.imul(t ^ (t >>> 15), t | 1);
			t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
			return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
		};
	}

	const W = 1600;
	const H = 900;
	const waves = $derived.by(() => {
		const r = rng(seed);
		const n = 6 + Math.floor(r() * 4);
		return Array.from({ length: n }, (_, k) => {
			const y0 = H * (0.2 + (0.6 * (k + 0.5)) / n) + (r() - 0.5) * 40;
			const parts = Array.from({ length: 3 }, () => ({ f: 0.6 + r() * 5, a: 10 + r() * 70, p: r() * Math.PI * 2 }));
			const env = 0.3 + r() * 0.7;
			let d = '';
			for (let x = 0; x <= W; x += 8) {
				const t = x / W;
				const swell = Math.sin(Math.PI * t) ** (1 + env * 2);
				const y = y0 + swell * parts.reduce((s, q) => s + q.a * Math.sin(q.f * Math.PI * 2 * t + q.p), 0);
				d += `${x === 0 ? 'M' : 'L'}${x},${y.toFixed(1)}`;
			}
			return { d, o: 0.25 + 0.75 * r(), w: 1.5 + r() * 2.5 };
		});
	});
</script>

<div class="plate plate-{size}" style:--tone={tone} style:aspect-ratio={ratio} aria-hidden="true">
	<svg viewBox="0 0 {W} {H}" preserveAspectRatio="xMidYMid slice">
		{#each waves as w, i (i)}
			<path d={w.d} fill="none" stroke="var(--tone)" stroke-width={w.w} stroke-opacity={w.o} vector-effect="non-scaling-stroke" />
		{/each}
	</svg>
	{#if label}<span class="lab">{label}</span>{/if}
</div>

<style>
	.plate {
		position: relative;
		overflow: hidden;
		width: 100%;
		background:
			radial-gradient(120% 90% at 85% 10%, color-mix(in srgb, var(--tone) 16%, transparent), transparent 60%),
			color-mix(in srgb, var(--tone) 7%, var(--bg));
		border: 1px solid color-mix(in srgb, var(--tone) 18%, var(--line));
	}
	svg {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
	}
	.lab {
		position: absolute;
		left: 16px;
		bottom: 12px;
		font: 500 0.66rem/1 var(--font-mono);
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: color-mix(in srgb, var(--tone) 80%, var(--ink));
	}
	.plate-sm .lab {
		display: none;
	}
</style>
