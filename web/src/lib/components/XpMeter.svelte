<script lang="ts">
	// The XP indicator: in the sidebar's account block (`side`: level, title, a thin bar
	// to the next level) and, on phones, a level ring in the top bar. Only the one on
	// screen celebrates. When the total rises (a
	// vote was just rewarded), a big "+N XP" bursts in the middle of the screen
	// and flies into the ring, the number counts up and the ring fills; a new
	// level gets its own moment. Reduced motion: the numbers just change.
	import { onMount, tick, untrack } from 'svelte';
	import type { XpInfo } from '#lib/api.ts';
	import { take, unlocked } from '#lib/achievements.svelte.ts';

	let { xp, who, side = false }: { xp: XpInfo; who: string; side?: boolean } = $props();

	let meter: HTMLAnchorElement | undefined = $state();
	let shown = $state(0); // the number on screen, counted up after a gain
	let fill = $state(0); // 0–1 of the way to the next level, as drawn
	let bursts = $state<{ id: number; amount: number; titles: string[] }[]>([]);
	let levelUp = $state<XpInfo | null>(null);
	let pulse = $state(false);

	/** Move overlays to <body>: the sticky header's backdrop-filter would otherwise contain them. */
	function portal(node: HTMLElement) {
		document.body.appendChild(node);
		return { destroy: () => node.remove() };
	}

	const progress = (x: XpInfo) => (x.next === null ? 1 : Math.min(1, (x.total - x.from) / (x.next - x.from)));
	const fmt = (n: number) => Math.round(n).toLocaleString('en');
	const R = 13;
	const C = 2 * Math.PI * R;

	let last: { who: string; total: number; level: number } | null = null;
	let reduced = false;
	let nextId = 0;

	onMount(() => {
		reduced = matchMedia('(prefers-reduced-motion: reduce)').matches;
	});

	$effect(() => {
		const now = { who, total: xp.total, level: xp.level };
		// The meter first appears with a guest's first vote: an achievement waiting means XP was just earned.
		const before = last ?? (untrack(() => unlocked.list.length) ? { who, total: 0, level: 1 } : null);
		last = now;
		// First paint, another account, or XP went down (removed votes): no show.
		if (!before || before.who !== now.who || now.total <= before.total || reduced || typeof window === 'undefined' || !onScreen()) {
			shown = now.total;
			fill = progress(xp);
			return;
		}
		// Untracked: the show's own state must not re-run this effect (that would skip to the end).
		const gain = { amount: now.total - before.total, from: before.total, level: now.level > before.level ? { ...xp } : null };
		untrack(() => celebrate(gain.amount, gain.from, gain.level));
	});

	/** Whether this meter is the one on screen (the other one is hidden or in a closed drawer). */
	function onScreen() {
		const r = meter?.getBoundingClientRect();
		return !!meter && !!r && r.width > 0 && r.right > 0 && getComputedStyle(meter).visibility !== 'hidden';
	}

	async function celebrate(amount: number, from: number, newLevel: XpInfo | null) {
		const id = ++nextId;
		bursts = [...bursts, { id, amount, titles: take().map((a) => a.title) }];
		await tick();
		const el = document.querySelector<HTMLElement>(`[data-burst="${id}"]`);
		const target = meter?.getBoundingClientRect();
		if (el && target) {
			const box = el.getBoundingClientRect();
			const dx = target.left + target.width / 2 - (box.left + box.width / 2);
			const dy = target.top + target.height / 2 - (box.top + box.height / 2);
			// Burst in, hold, then fly into the meter.
			await el.animate(
				[
					{ transform: 'translate(0,0) scale(0.4)', opacity: 0, offset: 0 },
					{ transform: 'translate(0,0) scale(1.15)', opacity: 1, offset: 0.14 },
					{ transform: 'translate(0,0) scale(1)', opacity: 1, offset: 0.24 },
					{ transform: 'translate(0,0) scale(1)', opacity: 1, offset: 0.6 },
					{ transform: `translate(${dx}px, ${dy}px) scale(0.12)`, opacity: 0.2, offset: 1 }
				],
				{ duration: 1900, easing: 'cubic-bezier(.5,0,.3,1)', fill: 'forwards' }
			).finished.catch(() => {});
		}
		bursts = bursts.filter((b) => b.id !== id);
		// Arrival: pulse, count up, fill the ring.
		pulse = true;
		setTimeout(() => (pulse = false), 700);
		countUp(from, xp.total, 700);
		fill = progress(xp);
		if (newLevel) {
			await new Promise((r) => setTimeout(r, 500));
			showLevelUp(newLevel);
		}
	}

	// The level-up card never blocks the page: clicks go through it to whatever is
	// underneath (a modal dialog, such as the judge profile, may be open and owns the
	// pointer), and any click or key, or a few seconds, put it away. By a token, not
	// by comparing objects: $state wraps the card's object in a proxy.
	let levelUpToken = 0;
	function showLevelUp(x: XpInfo) {
		const token = ++levelUpToken;
		levelUp = x;
		const close = () => {
			removeEventListener('pointerdown', close, true);
			removeEventListener('keydown', close, true);
			if (token === levelUpToken) levelUp = null;
		};
		// After this click's own events, so the click that earned the level doesn't close it.
		setTimeout(() => {
			addEventListener('pointerdown', close, true);
			addEventListener('keydown', close, true);
		}, 300);
		setTimeout(close, 3200);
	}

	function countUp(from: number, to: number, ms: number) {
		const start = performance.now();
		const step = (t: number) => {
			const k = Math.min(1, (t - start) / ms);
			shown = from + (to - from) * (1 - Math.pow(1 - k, 3));
			if (k < 1) requestAnimationFrame(step);
		};
		requestAnimationFrame(step);
	}

	const toNext = $derived(xp.next === null ? null : xp.next - xp.total);
	const tip = $derived(
		`Level ${xp.level} · ${xp.title} · ${fmt(xp.total)} XP` + (toNext === null ? '' : ` · ${fmt(toNext)} XP to level ${xp.level + 1}`)
	);
</script>

{#if side}
	<a class="xp-side" class:pulse href="/xp" bind:this={meter} title={tip} aria-label={tip}>
		<span class="lv mono" aria-hidden="true">{xp.level}</span>
		<span class="txt">
			<span class="top"><span class="ttl">{xp.title}</span><span class="num mono">{fmt(shown)} XP</span></span>
			<span class="bar" aria-hidden="true"><i style:width="{fill * 100}%"></i></span>
		</span>
	</a>
{:else}
	<a class="xp" class:pulse href="/xp" bind:this={meter} title={tip} aria-label={tip}>
		<svg class="ring" viewBox="0 0 32 32" width="30" height="30" aria-hidden="true">
			<circle cx="16" cy="16" r={R} class="track" />
			<circle cx="16" cy="16" r={R} class="arc" stroke-dasharray={C} stroke-dashoffset={C * (1 - fill)} />
			<text x="16" y="16" dy="0.35em" text-anchor="middle">{xp.level}</text>
		</svg>
		<span class="num mono">{fmt(shown)}<span class="unit">XP</span></span>
	</a>
{/if}

{#each bursts as b (b.id)}
	<div class="burst" data-burst={b.id} aria-hidden="true" use:portal>
		<span class="plus">+{b.amount}</span><span class="label">XP</span>
		{#if b.titles.length}
			<span class="unlocked"><span class="eyebrow">Achievement</span>{b.titles.join(' · ')}</span>
		{/if}
		{#each Array(12) as _, i}<i style:--a="{i * 30}deg" style:--d="{90 + (i % 3) * 40}px"></i>{/each}
	</div>
{/each}

{#if levelUp}
	<div class="levelup" role="status" use:portal>
		<div class="rays" aria-hidden="true"></div>
		<div class="card float">
			<p class="eyebrow">Level up</p>
			<div class="big">{levelUp.level}</div>
			<p class="title">{levelUp.title}</p>
			<p class="muted">{fmt(levelUp.total)} XP{levelUp.next !== null ? ` · next level at ${fmt(levelUp.next)}` : ''}</p>
		</div>
	</div>
{/if}

<style>
	/* In the sidebar: the level as a small number, the title and total, a thin bar beneath. */
	.xp-side {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 6px 8px;
		border-radius: 9px;
		color: var(--ink);
		text-decoration: none;
		transition:
			background 0.12s,
			box-shadow 0.25s;
	}
	.xp-side:hover {
		background: color-mix(in srgb, var(--ink) 5%, transparent);
	}
	.xp-side.pulse {
		box-shadow:
			0 0 0 2px var(--signal),
			0 0 24px color-mix(in srgb, var(--signal) 50%, transparent);
	}
	.lv {
		display: grid;
		place-items: center;
		flex: none;
		width: 32px;
		height: 32px;
		border-radius: 50%;
		box-shadow: inset 0 0 0 1.5px var(--signal);
		color: var(--signal-ink);
		font-size: 0.8rem;
		font-weight: 700;
	}
	.txt {
		display: grid;
		gap: 5px;
		flex: 1;
		min-width: 0;
	}
	.top {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 8px;
		line-height: 1.2;
	}
	.ttl {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 0.82rem;
		font-weight: 600;
	}
	.xp-side .num {
		font-size: 0.7rem;
		color: var(--muted);
	}
	.bar {
		height: 3px;
		border-radius: 2px;
		background: var(--line);
		overflow: hidden;
	}
	.bar i {
		display: block;
		height: 100%;
		border-radius: 2px;
		background: var(--signal);
		transition: width 0.9s cubic-bezier(0.3, 0.7, 0.2, 1);
	}
	.xp {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		padding: 3px 10px 3px 3px;
		border: 1px solid var(--line);
		border-radius: 999px;
		text-decoration: none;
		color: var(--ink);
		transition:
			transform 0.25s,
			box-shadow 0.25s,
			border-color 0.25s;
	}
	.xp:hover {
		border-color: color-mix(in srgb, var(--signal) 60%, var(--line));
	}
	.xp.pulse {
		transform: scale(1.18);
		border-color: var(--signal);
		box-shadow:
			0 0 0 6px color-mix(in srgb, var(--signal) 22%, transparent),
			0 0 28px color-mix(in srgb, var(--signal) 55%, transparent);
	}
	.ring {
		display: block;
		transform: rotate(-90deg);
	}
	.ring text {
		transform: rotate(90deg);
		transform-origin: 16px 16px;
		font: 600 12px var(--font-mono, ui-monospace, monospace);
		fill: var(--ink);
	}
	.track {
		fill: color-mix(in srgb, var(--signal) 10%, transparent);
		stroke: color-mix(in srgb, var(--ink) 14%, transparent);
		stroke-width: 3;
	}
	.arc {
		fill: none;
		stroke: var(--signal);
		stroke-width: 3;
		stroke-linecap: round;
		transition: stroke-dashoffset 0.9s cubic-bezier(0.3, 0.7, 0.2, 1);
	}
	.num {
		font-size: 0.85rem;
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.unit {
		margin-left: 3px;
		font-size: 0.7rem;
		color: var(--muted);
	}

	/* The gain, big in the middle of the screen, then flown into the meter. */
	.burst {
		position: fixed;
		left: 50%;
		top: 42%;
		translate: -50% -50%;
		z-index: 60;
		pointer-events: none;
		display: flex;
		align-items: baseline;
		flex-wrap: wrap;
		justify-content: center;
		gap: 10px;
		opacity: 0;
		color: var(--signal);
		text-shadow: 0 0 40px color-mix(in srgb, var(--signal) 60%, transparent);
	}
	.plus {
		font-size: clamp(4rem, 12vw, 8.5rem);
		font-weight: 700;
		line-height: 1;
		letter-spacing: -0.04em;
	}
	.label {
		font-size: clamp(1.6rem, 4vw, 3rem);
		font-weight: 600;
	}
	.unlocked {
		flex-basis: 100%;
		text-align: center;
		font-size: clamp(1.1rem, 2.6vw, 1.7rem);
		font-weight: 600;
		color: var(--ink);
		text-shadow: none;
	}
	.unlocked .eyebrow {
		display: block;
		font-size: 0.75rem;
		letter-spacing: 0.12em;
		text-transform: uppercase;
		color: var(--signal);
	}
	.burst i {
		position: absolute;
		left: 50%;
		top: 50%;
		width: 10px;
		height: 10px;
		margin: -5px;
		border-radius: 50%;
		background: var(--signal);
		animation: spark 0.9s cubic-bezier(0.2, 0.7, 0.3, 1) 0.15s both;
	}
	@keyframes spark {
		from {
			transform: rotate(var(--a)) translateX(0) scale(1);
			opacity: 1;
		}
		to {
			transform: rotate(var(--a)) translateX(var(--d)) scale(0.2);
			opacity: 0;
		}
	}

	/* A new level: a card over everything for a few seconds. */
	.levelup {
		position: fixed;
		inset: 0;
		z-index: 70;
		display: grid;
		place-items: center;
		background: color-mix(in srgb, var(--bg) 55%, transparent);
		backdrop-filter: blur(3px);
		pointer-events: none;
		animation: fade 0.3s ease-out;
	}
	.rays {
		position: absolute;
		width: 900px;
		height: 900px;
		background: repeating-conic-gradient(from 0deg, color-mix(in srgb, var(--signal) 16%, transparent) 0deg 8deg, transparent 8deg 24deg);
		mask: radial-gradient(circle, black 10%, transparent 60%);
		animation: spin 14s linear infinite;
	}
	.card {
		position: relative;
		text-align: center;
		padding: 34px 54px;
		border-radius: 24px;
		background: var(--card, var(--bg));
		border: 1px solid color-mix(in srgb, var(--signal) 50%, var(--line));
		box-shadow: 0 30px 80px color-mix(in srgb, var(--signal) 25%, transparent);
		animation: pop 0.6s cubic-bezier(0.2, 1.4, 0.4, 1);
	}
	.card .big {
		font-size: 6rem;
		font-weight: 700;
		line-height: 1;
		color: var(--signal);
	}
	.card .title {
		font-size: 1.5rem;
		margin: 6px 0 4px;
	}
	.card .muted {
		color: var(--muted);
		margin: 0;
	}
	@keyframes pop {
		from {
			transform: scale(0.5);
			opacity: 0;
		}
	}
	@keyframes fade {
		from {
			opacity: 0;
		}
	}
	@keyframes spin {
		to {
			transform: rotate(360deg);
		}
	}

	@media (max-width: 640px) {
		.num {
			display: none;
		}
		.xp {
			padding: 2px;
		}
	}
</style>
