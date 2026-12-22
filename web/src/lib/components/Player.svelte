<script module lang="ts">
	/** The player sounding now: starting another pauses it, so two songs never play at once on any page.
	 *  Players of one group (a battle's song, A and B played in step) don't pause each other. */
	let sounding: { audio: HTMLAudioElement; group?: string } | null = null;
</script>

<script lang="ts">
	// One side of a blind battle: a waveform you can click anywhere to play from
	// there, and the pick button for this side. Measures how much of the track was
	// actually played, to 0.1 s: stretches heard twice count once and seeking
	// never adds time, so the vote can require listening to both sides.
	import type { Snippet } from 'svelte';
	import { Toggle } from '@ark-ui/svelte/toggle';
	import { PULSE_FPS, pulseOf, type Pulse } from '#lib/pulse.ts';

	let {
		label,
		src,
		duration,
		peaks = [],
		need = 0,
		listened = $bindable(0),
		heard = $bindable([]),
		trail = $bindable([]),
		time = $bindable(0),
		picked = false,
		locked = false,
		onpick,
		onplay,
		footer,
		plain = false,
		flagged = false,
		onflag,
		flagAfter = 0,
		muted = false,
		glow = false,
		group,
		ontoggle,
		onseek
	}: {
		label: string;
		src: string;
		duration: number;
		peaks?: number[];
		need?: number;
		listened?: number;
		/** The merged stretches played so far, [from, to] in seconds; given back, listening carries on from there. */
		heard?: [number, number][];
		/** Every stretch heard, in the order it was played: [from, to] in seconds and when it started (Unix ms). A seek, replay or pause starts a new one. */
		trail?: [number, number, number][];
		/** The playhead in seconds; given back, the track starts there. */
		time?: number;
		picked?: boolean;
		locked?: boolean;
		onpick?: () => void;
		onplay?: () => void;
		footer?: Snippet;
		/** No letter header: a single track (an editor's take page), not one side of a battle. */
		plain?: boolean;
		/** This side is marked unlistenable (battles): the other side wins without more listening. */
		flagged?: boolean;
		/** Shows the Unlistenable button; it unlocks after flagAfter seconds of this side were played. */
		onflag?: () => void;
		flagAfter?: number;
		/** Playing but silent: one of several tracks played in step, not the one being listened to. Silent time isn't counted as heard. */
		muted?: boolean;
		/** A soft light behind the track while it is heard, pulsing with its music (battles). */
		glow?: boolean;
		/** Players that play together in step (see sounding). */
		group?: string;
		/** Replaces the play button's own play/pause (tracks played in step). */
		ontoggle?: () => void;
		/** The judge moved the playhead (waveform or arrow keys), to the given second. */
		onseek?: (t: number) => void;
	} = $props();

	let audio: HTMLAudioElement | undefined = $state();
	let playing = $state(false);
	let total = $state(0);
	let hover = $state<number | null>(null); // 0..1 under the pointer
	/** What the browser has downloaded so far, as [from, to] fractions of the track. */
	let loaded = $state<[number, number][]>([]);
	/** Asked to play, but waiting for audio to arrive. */
	let waiting = $state(false);
	let failed = $state(false);
	let last: number | null = null; // position at the previous tick while playing
	let frame = 0;

	const fmt = (s: number) => `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, '0')}`;
	const length = $derived(total || duration);
	const progress = $derived(length ? Math.min(1, time / length) : 0);
	const bars = $derived(peaks.length ? peaks : Array.from({ length: 120 }, () => 28));
	const left = $derived(Math.max(0, need - listened));
	const clipId = `played-${Math.random().toString(36).slice(2)}`;

	export function pause() {
		audio?.pause();
	}
	export function play() {
		audio?.play().catch((e) => {
			if (e.name !== 'AbortError') failed = true;
		});
	}
	export function toggle() {
		if (!audio) return;
		if (audio.paused) play();
		else audio.pause();
	}
	export function seekBy(seconds: number) {
		if (!audio) return;
		const t = Math.max(0, Math.min(length, audio.currentTime + seconds));
		seek(t);
		onseek?.(t);
	}
	/** The audio element itself, for playing several tracks in step. */
	export const element = () => audio;
	export const isPlaying = () => playing;
	/** Go to a second of the track, playing on if it was playing. */
	export function seek(t: number) {
		if (!audio) return;
		if (memory && !fromMemory) useMemory(t);
		else audio.currentTime = t;
	}

	// The whole track in memory. A browser streams only so far ahead (Chrome about 100 s, Safari as it
	// likes), so a jump past that waits for the network. fetchAll downloads the file whole; the audio
	// element moves over to that copy at the next pause or seek, never in the middle of listening.
	let memory: string | null = null; // the copy's blob: address, once complete
	let fromMemory = false;
	let fetched = 0; // 0..1 of the file
	let fetching: AbortController | null = null;

	/** Download the whole track now, so that every seek is instant. Playing goes on (or starts) from the stream meanwhile. */
	export async function fetchAll() {
		if (memory || fetching) return;
		const line = (navigator as Navigator & { connection?: { saveData?: boolean } }).connection;
		if (line?.saveData) return;
		const me = (fetching = new AbortController());
		try {
			// no-store: the browser's cache would make this wait for the audio element's own request for the same file.
			const res = await fetch(src, { signal: me.signal, cache: 'no-store', priority: 'low' });
			if (!res.ok || !res.body) throw new Error(`HTTP ${res.status}`);
			const size = Number(res.headers.get('content-length')) || 0;
			const parts: BlobPart[] = [];
			let got = 0;
			for (const reader = res.body.getReader(); ; ) {
				const { done, value } = await reader.read();
				if (done) break;
				parts.push(value);
				got += value.length;
				if (size) fetched = Math.min(1, got / size);
				updateLoaded();
			}
			if (me.signal.aborted) return;
			const file = new Blob(parts, { type: res.headers.get('content-type') ?? 'audio/mp4' });
			memory = URL.createObjectURL(file);
			if (glow) pulseOf(file).then((p) => (pulse = p));
			fetched = 1;
			updateLoaded();
			if (audio?.paused) useMemory(audio.currentTime);
		} catch {
			fetched = 0; // it still plays from the stream; the next play tries again
		} finally {
			if (fetching === me) fetching = null;
		}
	}

	function useMemory(t: number) {
		if (!audio || !memory || fromMemory) return;
		const on = !audio.paused;
		fromMemory = true;
		last = null;
		time = t;
		audio.preload = 'auto';
		audio.src = memory;
		audio.currentTime = t; // before the metadata is in, this is where it will start
		if (on) play();
	}

	// The glow: steady until the song is downloaded and measured, then it follows the bass and the level.
	let light: HTMLSpanElement | undefined = $state();
	let pulse: Pulse | null = null;
	let beat = 0;
	let swell = 0.5;
	let lit = 0; // when the glow was last moved (ms)
	function shine(t: number) {
		if (!light) return;
		const now = performance.now();
		const dt = Math.min(0.1, (now - lit) / 1000);
		lit = now;
		const i = pulse ? Math.min(pulse.length / 2 - 1, Math.max(0, Math.floor(t * PULSE_FPS))) * 2 : -1;
		const bass = pulse ? pulse[i] : 0;
		// Up at once with a kick, down slowly.
		beat += (bass - beat) * (1 - Math.exp(-dt / (bass > beat ? 0.025 : 0.22)));
		swell += ((pulse ? pulse[i + 1] : 0.5) - swell) * (1 - Math.exp(-dt / 0.3));
		light.style.setProperty('--beat', beat.toFixed(3));
		light.style.setProperty('--swell', swell.toFixed(3));
	}

	function updateLoaded() {
		if (!audio || !length) return;
		const b = audio.buffered;
		const out: [number, number][] = fetched ? [[0, fetched]] : [];
		for (let i = 0; i < b.length; i++) out.push([b.start(i) / length, Math.min(1, b.end(i) / length)]);
		loaded = out;
	}

	function addHeard(from: number, to: number) {
		const all = [...heard, [from, to] as [number, number]].sort((x, y) => x[0] - y[0]);
		const merged: [number, number][] = [];
		for (const [a, b] of all) {
			const prev = merged[merged.length - 1];
			if (prev && a <= prev[1] + 0.05) prev[1] = Math.max(prev[1], b);
			else merged.push([a, b]);
		}
		heard = merged;
		listened = Math.round(merged.reduce((n, [a, b]) => n + (b - a), 0) * 10) / 10;
		// The play order: carry on the last stretch if this follows straight on, else start one.
		const prev = trail[trail.length - 1];
		trail = prev && Math.abs(from - prev[1]) < 0.3 ? [...trail.slice(0, -1), [prev[0], to, prev[2]]] : [...trail, [from, to, Date.now()]];
	}

	/** Every animation frame while playing: move the playhead and count heard time. */
	function tick() {
		if (!audio) return;
		const t = audio.currentTime;
		time = t;
		if (glow && !audio.muted) shine(t);
		if (!audio.paused && !audio.seeking && !audio.muted && last !== null && t > last && t - last < 1) addHeard(last, t);
		last = audio.paused || audio.seeking ? null : t;
		if (!audio.paused) frame = requestAnimationFrame(tick);
	}

	$effect(() => {
		const track = audio;
		return () => {
			cancelAnimationFrame(frame);
			track?.pause();
			fetching?.abort();
			if (memory) URL.revokeObjectURL(memory);
			memory = null;
			if (sounding?.audio === track) sounding = null;
		};
	});
	$effect(() => {
		if (audio) audio.muted = muted;
	});

	const ratio = (e: PointerEvent) => {
		const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
		return Math.max(0, Math.min(1, (e.clientX - r.left) / r.width));
	};

	/** Click (or drag) anywhere on the waveform: jump there and play. */
	function onpointerdown(e: PointerEvent) {
		if (!audio || !length) return;
		(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
		last = null;
		const t = ratio(e) * length;
		seek(t);
		time = t;
		if (onseek) onseek(t);
		else play();
	}
	function onpointermove(e: PointerEvent) {
		hover = ratio(e);
		if (audio && e.buttons === 1 && length) {
			const t = hover * length;
			seek(t);
			time = t;
			onseek?.(t);
		}
	}

	function onkeydown(e: KeyboardEvent) {
		if (e.key === 'ArrowRight') seekBy(5);
		else if (e.key === 'ArrowLeft') seekBy(-5);
		else if (e.key === 'Home') seekBy(-length);
		else return;
		e.preventDefault();
		e.stopPropagation();
	}
</script>

<section class="side" class:playing={playing && !muted} class:picked class:flagged aria-label="Version {label}">
	{#if glow}<span class="glow" bind:this={light} aria-hidden="true"></span>{/if}
	{#if !plain}
	<header>
		<span class="letter">{label}</span>
		<span class="meta">
			{#if need && !flagged}
				<span class="heard mono" class:done={left === 0}>
					{#if left === 0}
						<svg viewBox="0 0 16 16" width="12" height="12" aria-hidden="true"><path d="M3 8.5 6.5 12 13 4.5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" /></svg>
						Listened
					{:else}
						{left.toFixed(1)}s to go
					{/if}
				</span>
			{/if}
			{#if onflag && !locked}
				<Toggle.Root
					class="flag"
					pressed={flagged}
					disabled={!flagged && listened < flagAfter}
					title={flagged
						? `Undo: ${label} is listenable after all`
						: listened < flagAfter
							? `Play ${label} for ${flagAfter}s first`
							: `Noise, broken audio, or singing you cannot make out: the other version wins`}
					onPressedChange={() => onflag()}
				>
					<svg viewBox="0 0 16 16" width="12" height="12" aria-hidden="true"><path d="M3.5 14V2.5m0 0h8l-1.8 3 1.8 3h-8" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" /></svg>
					Unlistenable{#if flagged}<span aria-hidden="true"> ✕</span>{/if}
				</Toggle.Root>
			{/if}
		</span>
	</header>
	{/if}

	<audio
		bind:this={audio}
		{src}
		preload="metadata"
		onerror={() => {
			if (fromMemory && audio) {
				// The copy won't play: back to the stream, where it was.
				if (memory) URL.revokeObjectURL(memory);
				memory = null;
				fromMemory = false;
				fetched = 0;
				audio.src = src;
				audio.currentTime = time;
				if (playing) play();
				return;
			}
			failed = true;
			waiting = playing = false;
		}}
		onloadeddata={() => (failed = false)}
		onplay={() => {
			if (sounding && sounding.audio !== audio && !(group && sounding.group === group)) sounding.audio.pause();
			sounding = audio ? { audio, group } : null;
			playing = true;
			last = audio?.currentTime ?? null;
			cancelAnimationFrame(frame);
			frame = requestAnimationFrame(tick);
			onplay?.();
		}}
		onpause={() => {
			waiting = false;
			tick();
			playing = false;
			last = null;
			if (audio && !audio.ended) useMemory(audio.currentTime);
		}}
		onended={() => {
			playing = false;
			last = null;
		}}
		onseeking={() => (last = null)}
		onprogress={updateLoaded}
		onwaiting={() => (waiting = !audio?.paused)}
		onplaying={() => (waiting = false)}
		oncanplay={() => {
			waiting = false;
			updateLoaded();
		}}
		onseeked={() => {
			if (audio) time = audio.currentTime;
		}}
		onloadedmetadata={() => {
			total = audio?.duration ?? 0;
			updateLoaded();
			// Back where the judge left off (a reload resumes the battle).
			if (audio && time > 0 && audio.currentTime === 0) audio.currentTime = Math.min(time, total || time);
		}}
	></audio>

	<div class="deck">
		<button class="play" class:waiting onclick={() => (ontoggle ? ontoggle() : toggle())} aria-label={playing && !muted ? `Pause ${label}` : `Play ${label}`} aria-busy={waiting}>
			{#if waiting}<span class="ring" aria-hidden="true"></span>{/if}
			{#if playing && !muted}
				<svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true"><rect x="6" y="5" width="4" height="14" rx="1" fill="currentColor" /><rect x="14" y="5" width="4" height="14" rx="1" fill="currentColor" /></svg>
			{:else}
				<svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true"><path d="M8 5.5v13a1 1 0 0 0 1.5.86l10.5-6.5a1 1 0 0 0 0-1.72L9.5 4.64A1 1 0 0 0 8 5.5Z" fill="currentColor" /></svg>
			{/if}
		</button>

		<div
			class="wave"
			role="slider"
			tabindex="0"
			aria-label="Position in version {label}"
			aria-valuemin={0}
			aria-valuemax={Math.round(length)}
			aria-valuenow={Math.round(time)}
			aria-valuetext="{fmt(time)} of {fmt(length)}"
			{onpointerdown}
			{onpointermove}
			onpointerleave={() => (hover = null)}
			{onkeydown}
		>
			<svg viewBox="0 0 {bars.length} 100" preserveAspectRatio="none" aria-hidden="true">
				<defs>
					<clipPath id={clipId}><rect x="0" y="0" width={progress * bars.length} height="100" /></clipPath>
					<clipPath id="{clipId}-loaded">
						{#each loaded as [a, b], i (i)}<rect x={a * bars.length} y="0" width={(b - a) * bars.length} height="100" />{/each}
					</clipPath>
				</defs>
				<g class="rest">
					{#each bars as p, i (i)}
						<rect x={i + 0.18} width="0.64" y={(100 - Math.max(6, p)) / 2} height={Math.max(6, p)} rx="0.3" />
					{/each}
				</g>
				<!-- Downloaded so far: a step brighter than the rest, below what was played. -->
				<g class="loaded" clip-path="url(#{clipId}-loaded)">
					{#each bars as p, i (i)}
						<rect x={i + 0.18} width="0.64" y={(100 - Math.max(6, p)) / 2} height={Math.max(6, p)} rx="0.3" />
					{/each}
				</g>
				<g class="done" clip-path="url(#{clipId})">
					{#each bars as p, i (i)}
						<rect x={i + 0.18} width="0.64" y={(100 - Math.max(6, p)) / 2} height={Math.max(6, p)} rx="0.3" />
					{/each}
				</g>
			</svg>
			{#if time > 0 || playing}<span class="head" style:left="{progress * 100}%"></span>{/if}
			{#if hover !== null}
				<span class="hover" style:left="{hover * 100}%"><span class="tip mono">{fmt(hover * length)}</span></span>
			{/if}
		</div>
	</div>

	{#if failed}
		<div role="alert" class="error">
			Audio unavailable.
			<button class="btn btn-sm" onclick={() => { failed = false; audio?.load(); }}>Retry {label}</button>
		</div>
	{/if}
	<div class="time mono"><span>{fmt(time)}</span><span>{fmt(length)}</span></div>

	{#if onpick && !locked}
		<Toggle.Root class="pick" pressed={picked} onPressedChange={(on) => on && onpick()}>
			{#if picked}
				<svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><path d="M3 8.5 6.5 12 13 4.5" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" /></svg>
				Picked {label}
			{:else}
				Pick {label}
			{/if}
		</Toggle.Root>
	{/if}
	{@render footer?.()}
</section>

<style>
	/* One side of the duel: open, under a rule that turns blue when it plays or is picked. */
	.side {
		position: relative;
		padding: 18px 0 0;
		border-top: 1px solid var(--rule);
		display: grid;
		gap: 14px;
		align-content: start;
	}
	.side::before {
		content: '';
		position: absolute;
		top: -1px;
		left: 0;
		width: 0;
		height: 3px;
		background: var(--signal);
		transition: width 0.3s ease;
	}
	.side.playing::before {
		width: 40%;
	}
	.side.picked::before {
		width: 100%;
	}
	/* The light behind the track being heard: it falls from the line on top. */
	.side {
		isolation: isolate;
	}
	.glow {
		--beat: 0;
		--swell: 0.5;
		position: absolute;
		inset: 0 -20px -20px;
		z-index: -1;
		overflow: hidden;
		pointer-events: none;
		opacity: 0;
		transition: opacity 0.7s ease;
	}
	.playing .glow {
		opacity: 1;
		transition-duration: 0.35s;
	}
	.glow::before,
	.glow::after {
		content: '';
		position: absolute;
		inset: 0;
		transform-origin: 50% 0%;
	}
	.glow::before {
		background: radial-gradient(ellipse 62% 95% at 50% 0%, color-mix(in srgb, var(--signal) 34%, transparent), color-mix(in srgb, var(--signal) 12%, transparent) 50%, transparent);
		opacity: calc(0.45 + 0.55 * var(--swell));
	}
	.glow::after {
		background: radial-gradient(ellipse 45% 70% at 50% 0%, color-mix(in srgb, var(--signal) 48%, transparent), transparent);
		opacity: var(--beat);
		transform: scale(calc(0.75 + 0.4 * var(--beat)));
	}
	@media (max-width: 600px) {
		.glow {
			inset-inline: -14px;
		}
	}
	/* Less motion asked for: the light stays, without pulsing. */
	@media (prefers-reduced-motion: reduce) {
		.glow::before {
			opacity: 0.75;
		}
		.glow::after {
			display: none;
		}
	}
	header {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		gap: 10px;
	}
	.meta {
		display: inline-flex;
		align-items: center;
		gap: 10px;
		flex-wrap: wrap;
		justify-content: flex-end;
	}
	.side :global(.flag) {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		padding: 4px 9px;
		border: 1px solid var(--line);
		border-radius: 8px;
		background: transparent;
		color: var(--muted);
		font: inherit;
		font-size: 0.8rem;
		cursor: pointer;
		transition:
			color 0.15s,
			border-color 0.15s,
			background 0.15s;
	}
	/* A finger needs a bigger target than a pointer. */
	@media (pointer: coarse) {
		.side :global(.flag) {
			padding: 8px 12px;
		}
	}
	.side :global(.flag:hover:not([data-disabled])) {
		color: var(--bad);
		border-color: color-mix(in srgb, var(--bad) 50%, transparent);
	}
	.side :global(.flag[data-disabled]) {
		opacity: 0.45;
		cursor: not-allowed;
	}
	.side :global(.flag[data-state='on']) {
		color: var(--bad);
		border-color: var(--bad);
		background: color-mix(in srgb, var(--bad) 12%, transparent);
	}
	.side.flagged {
		border-top-style: dashed;
		border-top-color: var(--bad);
	}
	.side.flagged .wave,
	.side.flagged .play {
		opacity: 0.55;
	}
	.letter {
		font-size: 3.2rem;
		font-weight: 700;
		letter-spacing: -0.05em;
		line-height: 0.9;
		transition: color 0.15s;
	}
	.playing .letter,
	.picked .letter {
		color: var(--signal);
	}
	.heard {
		font-size: 0.78rem;
		color: var(--muted);
		display: inline-flex;
		align-items: center;
		gap: 5px;
	}
	.heard.done {
		color: var(--ok);
	}
	.deck {
		display: flex;
		align-items: center;
		gap: 14px;
	}
	.play {
		width: 52px;
		height: 52px;
		border-radius: 50%;
		border: 0;
		background: var(--ink);
		color: var(--bg);
		display: grid;
		place-items: center;
		cursor: pointer;
		flex: none;
		transition:
			background 0.15s,
			transform 0.08s;
	}
	/* Waiting for audio: a ring turns around the play button. */
	.play {
		position: relative;
	}
	.ring {
		position: absolute;
		inset: -5px;
		border-radius: 50%;
		border: 2px solid color-mix(in srgb, var(--signal) 25%, transparent);
		border-top-color: var(--signal);
		animation: spin 0.8s linear infinite;
		pointer-events: none;
	}
	@keyframes spin {
		to {
			rotate: 360deg;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.ring {
			animation-duration: 2.4s;
		}
	}
	.playing .play {
		background: var(--signal);
		color: #fff;
	}
	.play:hover {
		background: var(--signal-ink);
		color: #fff;
	}
	.play:active {
		transform: scale(0.95);
	}
	.wave {
		position: relative;
		flex: 1;
		height: 72px;
		cursor: pointer;
		touch-action: none;
		border-radius: 6px;
		outline-offset: 4px;
	}
	.wave svg {
		width: 100%;
		height: 100%;
		display: block;
	}
	.rest rect {
		fill: var(--line-strong);
	}
	.loaded rect {
		fill: color-mix(in srgb, var(--ink-2) 16%, var(--line-strong));
		transition: fill 0.2s;
	}
	.done rect {
		fill: var(--signal);
	}
	.side:not(.playing) .done rect {
		fill: color-mix(in srgb, var(--signal) 70%, var(--line-strong));
	}
	.head,
	.hover {
		position: absolute;
		top: -4px;
		bottom: -4px;
		width: 2px;
		margin-left: -1px;
		pointer-events: none;
	}
	.head {
		background: var(--ink);
		border-radius: 2px;
	}
	.hover {
		background: color-mix(in srgb, var(--ink) 35%, transparent);
	}
	.tip {
		position: absolute;
		bottom: calc(100% + 4px);
		left: 50%;
		transform: translateX(-50%);
		font-size: 0.7rem;
		padding: 2px 6px;
		border-radius: 6px;
		background: var(--ink);
		color: var(--bg);
		white-space: nowrap;
	}
	.time {
		display: flex;
		justify-content: space-between;
		font-size: 0.75rem;
		color: var(--muted);
		padding-left: 66px;
		margin-top: -6px;
	}
	.side :global(.pick) {
		font: inherit;
		font-weight: 600;
		font-size: 1rem;
		padding: 13px 16px;
		border-radius: 10px;
		border: 1px solid var(--line-strong);
		background: transparent;
		color: var(--ink);
		cursor: pointer;
		display: inline-flex;
		justify-content: center;
		align-items: center;
		gap: 8px;
		transition:
			background 0.15s,
			border-color 0.15s,
			color 0.15s;
	}
	.side :global(.pick:hover) {
		border-color: var(--ink);
		background: var(--chrome);
	}
	.side :global(.pick[data-state='on']),
	.side :global(.pick[data-state='on']:hover) {
		background: var(--signal);
		border-color: var(--signal);
		color: #fff;
	}
</style>
