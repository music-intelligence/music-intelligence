<script lang="ts">
	// Setup check (optional): a few minutes of listening that say how this device
	// plays music. Every vote from this browser then records the check for 30
	// days. The sounds come from #lib/setupCheck.ts; the API scores the answers.
	import { onDestroy, tick } from 'svelte';
	import { fade, fly } from 'svelte/transition';
	import { invalidate } from '$app/navigation';
	import { page } from '$app/state';
	import { Steps } from '@ark-ui/svelte/steps';
	import { SegmentGroup } from '@ark-ui/svelte/segment-group';
	import Seo from '#lib/components/Seo.svelte';
	import ChoiceCards from '#lib/components/ui/ChoiceCards.svelte';
	import { api, ApiError, type Achievement } from '#lib/api.ts';
	import { announce } from '#lib/achievements.svelte.ts';
	import {
		CLIPS,
		DEVICES,
		Switcher,
		bassTone,
		hugginsTrial,
		loadClips,
		loadSetupCheck,
		play,
		release,
		saveSetupCheck,
		setupSummary,
		sideCue,
		stopAll,
		type Clip,
		type Device,
		type SetupCheck
	} from '#lib/setupCheck.ts';

	const STEPS = ['Your setup', 'Volume', 'Left and right', 'Headphones', 'Compression', 'Bass', 'Done'];
	let step = $state(0);

	const shuffle = <T,>(xs: T[]): T[] => {
		const a = [...xs];
		for (let i = a.length - 1; i > 0; i--) {
			const j = Math.floor(Math.random() * (i + 1));
			[a[i], a[j]] = [a[j], a[i]];
		}
		return a;
	};
	const coin = <T,>(a: T, b: T) => (Math.random() < 0.5 ? a : b);

	let device = $state<Device | null>(null);
	// The check this browser already has (read in the browser only).
	let previous = $state<SetupCheck | null>(null);
	$effect(() => {
		previous = loadSetupCheck(page.data.me?.username);
	});

	// Trials, drawn afresh for every check.
	const drawSides = () => shuffle<'left' | 'right'>(['left', 'right', 'left', 'right']);
	const drawHug = () => Array.from({ length: 6 }, () => (1 + Math.floor(Math.random() * 3)) as 1 | 2 | 3);
	const drawComp = () => shuffle<Clip>([...CLIPS, ...CLIPS]).map((clip) => ({ clip, compressed: coin<'a' | 'b'>('a', 'b') }));
	const drawBass = () => Array.from({ length: 3 }, () => coin<'a' | 'b'>('a', 'b'));
	let sides = $state(drawSides());
	let hugTargets = $state(drawHug());
	let compTrials = $state(drawComp());
	let bassTargets = $state(drawBass());

	let stereoAnswers = $state<string[]>([]);
	let hugAnswers = $state<number[]>([]);
	let compAnswers = $state<string[]>([]);
	let bassAnswers = $state<string[] | null>([]);

	// Playback state for the current trial.
	let busy = $state(false); // a sound is playing
	let heard = $state(false); // the current trial was played through
	let lit = $state<string | null>(null); // the interval playing now (1–3, a, b)
	// Bumped on every answer: shows "Saved" briefly, so the next trial reads as new.
	let saved = $state(0);

	// Motion: new trials slide in, new steps fade in, unless the judge asked for less motion.
	const still = typeof matchMedia !== 'undefined' && matchMedia('(prefers-reduced-motion: reduce)').matches;
	const slide = { x: 28, duration: still ? 0 : 240 };
	const appear = { duration: still ? 0 : 200 };
	let stage = $state<HTMLElement | null>(null);

	function answered() {
		heard = false;
		saved += 1;
	}

	async function nextStep() {
		// Every sound stops between steps, the volume music included.
		stopAll();
		volumeOn = false;
		volumeLoop = null;
		switcher = null;
		heard = false;
		step += 1;
		if (step === 4 && !clips) void fetchClips();
		if (step === STEPS.length - 1) void submit();
		// Bring the new step into view (on a phone it can start below the fold).
		await tick();
		const top = stage?.getBoundingClientRect().top ?? 0;
		if (top < 0 || top > innerHeight * 0.6) stage?.scrollIntoView({ behavior: still ? 'auto' : 'smooth', block: 'start' });
	}

	// Volume
	let volumeOn = $state(false);
	let volumeLoading = $state(false);
	let volumeLoop: Switcher | null = null;
	async function toggleVolume() {
		if (volumeLoading) return;
		if (volumeOn) {
			volumeLoop?.stop();
			volumeLoop = null;
			volumeOn = false;
			return;
		}
		if (!clips) {
			volumeLoading = true;
			await fetchClips();
			volumeLoading = false;
		}
		// The judge may have moved on, or left the page, while the music loaded.
		if (!clips || step !== 1 || left) return;
		volumeLoop?.stop();
		volumeLoop = new Switcher(clips.groove.ref, clips.groove.ref);
		volumeLoop.show('a');
		volumeOn = true;
	}

	// Left and right
	async function playSide() {
		busy = true;
		await play(sideCue(sides[stereoAnswers.length]));
		busy = false;
		heard = true;
	}
	function answerSide(a: string) {
		stereoAnswers.push(a);
		answered();
		if (stereoAnswers.length === sides.length) nextStep();
	}

	// Headphones (Huggins pitch)
	async function playHuggins() {
		busy = true;
		const t = hugTargets[hugAnswers.length];
		const timers = [0, 1500, 3000].map((ms, i) => setTimeout(() => (lit = String(i + 1)), ms));
		await play(hugginsTrial(t));
		timers.forEach(clearTimeout);
		lit = null;
		busy = false;
		heard = true;
	}
	function answerHuggins(n: number) {
		hugAnswers.push(n);
		answered();
		if (hugAnswers.length === hugTargets.length) nextStep();
	}

	// Compression
	let clips = $state<Awaited<ReturnType<typeof loadClips>> | null>(null);
	let clipError = $state<string | null>(null);
	let switcher: Switcher | null = null;
	let listen = $state<'a' | 'b' | null>(null);
	let triedA = $state(false);
	let triedB = $state(false);
	async function fetchClips() {
		try {
			clips = await loadClips();
		} catch {
			clipError = 'The music for this step could not be loaded. Check your connection and reload the page.';
		}
	}
	function showSide(side: 'a' | 'b') {
		if (!clips) return;
		const t = compTrials[compAnswers.length];
		if (!switcher) {
			const { ref, low } = clips[t.clip];
			switcher = t.compressed === 'a' ? new Switcher(low, ref) : new Switcher(ref, low);
		}
		switcher.show(side);
		listen = side;
		if (side === 'a') triedA = true;
		else triedB = true;
	}
	function stopCompression() {
		switcher?.stop();
		switcher = null;
		listen = null;
	}
	function answerCompression(a: 'a' | 'b') {
		stopCompression();
		triedA = triedB = false;
		compAnswers.push(a);
		answered();
		// Keep listening: the next clip starts on A (which version A is was drawn at random).
		if (compAnswers.length < compTrials.length) showSide('a');
		if (compAnswers.length === compTrials.length) nextStep();
	}

	// Bass: a 50 Hz tone in interval A or B.
	async function playBass() {
		busy = true;
		const t = bassTargets[(bassAnswers ?? []).length];
		lit = 'a';
		await play(bassTone(t === 'a'));
		lit = null;
		await new Promise((r) => setTimeout(r, 500));
		if (left) return;
		lit = 'b';
		await play(bassTone(t === 'b'));
		lit = null;
		busy = false;
		heard = true;
	}
	function answerBass(a: string) {
		bassAnswers!.push(a);
		answered();
		if (bassAnswers!.length === bassTargets.length) nextStep();
	}
	function skipBass() {
		bassAnswers = null;
		nextStep();
	}

	// Done: the API scores the trials and keeps the check.
	let result = $state<(SetupCheck & { achievement?: Achievement }) | null>(null);
	let saveError = $state<string | null>(null);
	async function submit() {
		saveError = null;
		try {
			if (!page.data.me) {
				await api('/guest', { method: 'POST' });
				await invalidate('app:me');
			}
			const body = {
				device,
				stereo: sides.map((side, i) => ({ side, answer: stereoAnswers[i] })),
				headphones: hugTargets.map((target, i) => ({ target, answer: hugAnswers[i] })),
				compression: compTrials.map((t, i) => ({ ...t, answer: compAnswers[i] })),
				bass: bassAnswers && bassTargets.map((target, i) => ({ target, answer: bassAnswers![i] }))
			};
			result = await api<SetupCheck & { achievement?: Achievement }>('/me/setup-checks', { method: 'POST', json: body });
			if (page.data.me) saveSetupCheck(page.data.me.username, result);
			if (result.achievement) {
				announce([result.achievement]);
				invalidate('app:me');
			}
		} catch (e) {
			saveError = e instanceof ApiError ? e.message : 'Your check could not be saved.';
		}
	}

	function restart() {
		sides = drawSides();
		hugTargets = drawHug();
		compTrials = drawComp();
		bassTargets = drawBass();
		stereoAnswers = [];
		hugAnswers = [];
		compAnswers = [];
		bassAnswers = [];
		result = null;
		step = 1;
	}

	// The playhead under A/B: the same point in both, so a switch is seen to keep the music going.
	let pos = $state(0);
	$effect(() => {
		if (!listen) return;
		let frame = requestAnimationFrame(function tickPos() {
			pos = switcher?.position() ?? 0;
			frame = requestAnimationFrame(tickPos);
		});
		return () => cancelAnimationFrame(frame);
	});

	// Keys A and B switch versions in the compression step.
	function onkeydown(e: KeyboardEvent) {
		if (step !== 4 || !clips || e.metaKey || e.ctrlKey || e.altKey) return;
		// Typing in a text field is left alone; the A/B control's own radio inputs are not text.
		const el = e.target as HTMLElement | null;
		if (el?.closest('textarea, [contenteditable]') || (el instanceof HTMLInputElement && !['radio', 'checkbox'].includes(el.type))) return;
		const k = e.key.toLowerCase();
		if (k === 'a' || k === 'b') {
			e.preventDefault();
			showSide(k);
		}
	}

	// Leaving the page silences everything, even a sound still loading or queued.
	let left = false;
	onDestroy(() => {
		left = true;
		release();
	});

	const wireless = $derived(device === 'wireless');
	const onHeadphones = $derived(device === 'wired' || device === 'wireless');
	const score = (k: string) => (result?.scores[k] ? `${result.scores[k][0]} of ${result.scores[k][1]}` : '');
</script>

<Seo title="Check your listening setup" description="A three-minute listening check of the headphones or speakers you judge with: stereo, headphones, compression and bass." />

<svelte:window {onkeydown} />

{#snippet progress(done: number, total: number, noun: string)}
	<div class="trial" aria-live="polite">
		<span class="dots" aria-hidden="true">
			{#each Array.from({ length: total }, (_, i) => i) as i (i)}
				<span class="dot" class:done={i < done} class:current={i === done}></span>
			{/each}
		</span>
		<span class="trial-n">{noun} {Math.min(done + 1, total)} of {total}</span>
		{#key saved}
			{#if saved && done > 0}<span class="saved" role="status">✓ Answer saved, here's the next one</span>{/if}
		{/key}
	</div>
{/snippet}

<div class="wrap page">
	<p class="eyebrow">Optional · about three minutes</p>
	<h1>Check your listening setup</h1>
	<p class="lede">
		Hear how your headphones or speakers play music before you judge. Votes count the same whatever your setup; MIB records which setup
		each vote was made on, to check that rankings hold on every kind of setup.
	</p>

	<Steps.Root class="steps" count={STEPS.length} step={step} linear>
		<Steps.List class="steps-list">
			{#each STEPS as title, i (title)}
				<Steps.Item class="steps-item" index={i}>
					<Steps.Indicator class="steps-indicator">{i < step ? '✓' : i + 1}</Steps.Indicator>
					<span class="steps-title">{title}</span>
				</Steps.Item>
			{/each}
		</Steps.List>
	</Steps.Root>

	<section class="card stage" bind:this={stage}>
		{#key step}
		<div class="step" in:fade={appear}>
		{#if step === 0}
			{#if previous}
				<p class="notice">
					This browser has a check from {new Date(previous.createdAt).toLocaleDateString(undefined, { dateStyle: 'medium' })}: {setupSummary(previous)}.
					Check again if you changed what you listen on.
				</p>
			{/if}
			<h2>What are you listening on right now?</h2>
			<p class="muted">Use what you judge with. If you switch, say between your phone and your laptop, check each one.</p>
			<ChoiceCards options={DEVICES} value={device} label="What you are listening on" onchange={(v) => (device = v as Device)} />
			<div class="actions">
				<button class="btn btn-primary" disabled={!device} onclick={nextStep}>Start</button>
			</div>
		{:else if step === 1}
			<h2>Set a comfortable volume</h2>
			<p>Play the music and set your volume to a level you would happily listen at for a while. Keep it there for the whole check: some sounds are quiet on purpose.</p>
			{#if clipError}<p class="error">{clipError}</p>{/if}
			<div class="actions">
				<button class="btn" onclick={toggleVolume} disabled={volumeLoading}>{volumeLoading ? 'Loading…' : volumeOn ? '■ Stop' : '▶ Play music'}</button>
				<button class="btn btn-primary" onclick={nextStep}>The volume is set</button>
			</div>
		{:else if step === 2}
			<h2>Left and right</h2>
			<p>Three notes play in one ear or on one side only. Where do you hear them? Each sound is new, so listen to every one.</p>
			{@render progress(stereoAnswers.length, sides.length, 'Sound')}
			{#key stereoAnswers.length}
				<div class="trial-body" in:fly={slide}>
					<div class="actions">
						<button class="btn" class:btn-primary={!heard} onclick={playSide} disabled={busy}>
							{busy ? 'Playing…' : heard ? '↻ Play again' : `▶ Play sound ${stereoAnswers.length + 1}`}
						</button>
					</div>
					<div class="answers">
						<button class="btn" disabled={!heard || busy} onclick={() => answerSide('left')}>Left</button>
						<button class="btn" disabled={!heard || busy} onclick={() => answerSide('both')}>Both sides the same</button>
						<button class="btn" disabled={!heard || busy} onclick={() => answerSide('right')}>Right</button>
					</div>
					{#if !heard && !busy}<p class="hint">Play the sound to answer.</p>{/if}
				</div>
			{/key}
		{:else if step === 3}
			<h2>Headphone test</h2>
			<p>
				Each sound is three bursts of noise. One burst hides a faint tone, like a quiet whistle inside the hiss. Which one? Through headphones
				it is easy to hear; over speakers it vanishes, so there just guess.
			</p>
			{@render progress(hugAnswers.length, hugTargets.length, 'Sound')}
			{#key hugAnswers.length}
				<div class="trial-body" in:fly={slide}>
					<div class="actions">
						<button class="btn" class:btn-primary={!heard} onclick={playHuggins} disabled={busy}>
							{busy ? `Playing burst ${lit ?? '…'} of 3` : heard ? '↻ Play again' : `▶ Play sound ${hugAnswers.length + 1}`}
						</button>
					</div>
					<p class="hint">Which burst had the tone?</p>
					<div class="answers">
						{#each [1, 2, 3] as n (n)}
							<button class="btn interval" class:lit={lit === String(n)} disabled={!heard || busy} onclick={() => answerHuggins(n)}>Burst {n}</button>
						{/each}
					</div>
				</div>
			{/key}
		{:else if step === 4}
			<h2>Compression</h2>
			<p>
				The same music twice: one is the original, the other a lower-quality copy (an MP3 at 64 kbps). Switch between A and B as often as
				you like; the music carries on from the same moment, only the quality changes. Which one is the copy?
			</p>
			<p class="hint">
				The difference is small on purpose. Listen to cymbals, hi-hats and the air around the instruments: the copy sounds duller or
				slightly swirly.<span class="keys"> Keys <kbd>A</kbd> and <kbd>B</kbd> switch too.</span>
			</p>
			{@render progress(compAnswers.length, compTrials.length, 'Clip')}
			{#if clipError}
				<p class="error">{clipError}</p>
			{:else if !clips}
				<p class="muted">Loading the music…</p>
			{:else}
				{#key compAnswers.length}
					<div class="trial-body" in:fly={slide}>
						<SegmentGroup.Root
							class="ab"
							orientation="horizontal"
							value={listen}
							aria-label="Listen to A or B"
							onValueChange={(d) => d.value && showSide(d.value as 'a' | 'b')}
						>
							<SegmentGroup.Indicator />
							{#each ['a', 'b'] as side (side)}
								<SegmentGroup.Item value={side}>
									<SegmentGroup.ItemText>{listen === side ? '♪' : '▶'} {side.toUpperCase()}</SegmentGroup.ItemText>
									<SegmentGroup.ItemControl />
									<SegmentGroup.ItemHiddenInput />
								</SegmentGroup.Item>
							{/each}
						</SegmentGroup.Root>
						<div class="now">
							<span class="now-label" aria-live="polite">
								{#if listen}Now playing <strong>{listen.toUpperCase()}</strong>{:else}Press A or B to play{/if}
							</span>
							<span class="playhead" aria-hidden="true"><span style:width="{listen ? pos * 100 : 0}%"></span></span>
							{#if listen}<button class="btn btn-sm btn-ghost" onclick={stopCompression}>■ Stop</button>{/if}
						</div>
						<div class="answers">
							<button class="btn" disabled={!triedA || !triedB} onclick={() => answerCompression('a')}>A is the copy</button>
							<button class="btn" disabled={!triedA || !triedB} onclick={() => answerCompression('b')}>B is the copy</button>
						</div>
						{#if !triedA || !triedB}
							<p class="hint">Listen to {!triedA && !triedB ? 'both A and B' : !triedA ? 'A too' : 'B too'} to answer.</p>
						{/if}
					</div>
				{/key}
			{/if}
		{:else if step === 5}
			<h2>Deep bass <span class="muted small">(optional)</span></h2>
			<p>Each sound is two parts, A then B. A low hum plays in one of them; the other is silent. Where is the hum? Small speakers often can't play it at all.</p>
			{@render progress((bassAnswers ?? []).length, bassTargets.length, 'Sound')}
			{#key (bassAnswers ?? []).length}
				<div class="trial-body" in:fly={slide}>
					<div class="actions">
						<button class="btn" class:btn-primary={!heard} onclick={playBass} disabled={busy}>
							{busy ? `Playing ${lit ? lit.toUpperCase() : '…'}` : heard ? '↻ Play again' : `▶ Play sound ${(bassAnswers ?? []).length + 1}`}
						</button>
						<button class="btn btn-ghost" onclick={skipBass} disabled={busy}>Skip this step</button>
					</div>
					<p class="hint">Where was the hum?</p>
					<div class="answers">
						{#each ['a', 'b'] as side (side)}
							<button class="btn interval" class:lit={lit === side} disabled={!heard || busy} onclick={() => answerBass(side)}>{side.toUpperCase()}</button>
						{/each}
					</div>
				</div>
			{/key}
		{:else if saveError}
			<h2>Not saved</h2>
			<p class="error">{saveError}</p>
			<div class="actions"><button class="btn" onclick={submit}>Try again</button></div>
		{:else if !result}
			<p class="muted">Saving your check…</p>
		{:else}
			<h2>{setupSummary(result)}</h2>
			<ul class="results">
				<li class:ok={result.stereo}>
					<strong>Left and right</strong><span class="mono">{score('stereo')}</span>
					<span>
						{result.stereo
							? 'Each side plays where it should.'
							: 'Left and right did not come through as expected. You may be hearing mono (a phone speaker, one earbud, or a mono setting in accessibility), or the sides are swapped.'}
					</span>
				</li>
				<li class:ok={result.headphones}>
					<strong>Headphone test</strong><span class="mono">{score('headphones')}</span>
					<span>
						{result.headphones
							? 'Passed: each ear gets its own sound.'
							: onHeadphones
								? 'Not passed. Check that both sides are on, and that nothing mixes the two ears (spatial audio or a mono setting can).'
								: 'As expected on speakers: this test only works through headphones.'}
					</span>
				</li>
				<li class:ok={result.compression}>
					<strong>Compression</strong><span class="mono">{score('compression')}</span>
					<span>
						{result.compression
							? 'You told a 64 kbps MP3 from the original, so your setup shows fine detail.'
							: wireless
								? 'You could not reliably tell a 64 kbps MP3 from the original. Bluetooth compresses everything it plays, which can hide the difference; wired headphones usually show it.'
								: device === 'builtin'
									? 'You could not reliably tell a 64 kbps MP3 from the original. Small speakers hide much of the difference; headphones usually show it.'
									: 'You could not reliably tell a 64 kbps MP3 from the original. Many setups hide it; headphones usually show it.'}
					</span>
				</li>
				<li class:ok={result.bass === true} class:skipped={result.bass === null}>
					<strong>Deep bass</strong><span class="mono">{result.bass === null ? 'skipped' : score('bass')}</span>
					<span>
						{result.bass === null
							? 'Skipped.'
							: result.bass
								? 'You heard 50 Hz: your setup plays deep bass.'
								: 'No 50 Hz: small speakers and some earbuds can’t play it, so the deepest bass in songs won’t reach you.'}
					</span>
				</li>
			</ul>
			{#if result.achievement}
				<p class="earned">★ {result.achievement.title} <span class="mono">+{result.achievement.xp} XP</span></p>
			{/if}
			<p class="muted small">
				Votes from this browser now carry this setup for 30 days. Every vote counts the same. Your results are private: your profile shows
				only that you checked.
			</p>
			<div class="actions">
				<a class="btn btn-primary" href="/battle">Start judging</a>
				<button class="btn btn-ghost" onclick={restart}>Check again</button>
			</div>
		{/if}
		</div>
		{/key}
	</section>
</div>

<style>
	.page {
		padding-top: 40px;
		max-width: 760px;
	}
	h1 {
		font-size: clamp(2rem, 4vw, 2.8rem);
		margin: 0 0 10px;
	}
	h2 {
		font-size: 1.35rem;
		margin: 0 0 10px;
	}
	.lede {
		color: var(--muted);
		margin: 0 0 24px;
	}
	.small {
		font-size: 0.88rem;
	}
	.stage {
		margin-top: 16px;
		display: grid;
		gap: 14px;
	}
	.stage p {
		margin: 0;
	}
	.notice {
		border-left: 3px solid var(--signal);
		padding-left: 12px;
	}
	.error {
		color: var(--bad);
	}
	.actions,
	/* Answers sit side by side in one row, on a phone too: 2 or 3 equal columns. */
	.answers {
		display: grid;
		grid-auto-flow: column;
		grid-auto-columns: 1fr;
		gap: 10px;
	}
	.answers .btn {
		min-width: 0;
		line-height: 1.2;
		text-align: center;
	}
	@media (max-width: 480px) {
		.answers {
			gap: 8px;
		}
		.answers .btn {
			padding: 12px 8px;
		}
	}
	.step,
	.trial-body {
		display: grid;
		gap: 14px;
	}
	.hint {
		color: var(--muted);
		font-size: 0.92rem;
	}
	@media (hover: none) {
		.keys {
			display: none;
		}
	}
	kbd {
		font-family: var(--font-mono);
		font-size: 0.8em;
		border: 1px solid var(--line-strong);
		border-bottom-width: 2px;
		border-radius: 4px;
		padding: 0 5px;
	}
	/* Which trial this is: a dot per trial, the count, and a short "saved" after each answer. */
	.trial {
		display: flex;
		align-items: center;
		gap: 12px;
		flex-wrap: wrap;
		padding: 10px 0;
		border-top: 1px solid var(--line);
		border-bottom: 1px solid var(--line);
	}
	.dots {
		display: flex;
		gap: 6px;
	}
	.dot {
		width: 10px;
		height: 10px;
		border-radius: 50%;
		border: 1.5px solid var(--line-strong);
		transition: background 0.2s, border-color 0.2s, transform 0.2s;
	}
	.dot.done {
		background: var(--signal);
		border-color: var(--signal);
	}
	.dot.current {
		border-color: var(--signal);
		transform: scale(1.25);
	}
	.trial-n {
		font-family: var(--font-mono);
		font-size: 0.85rem;
		font-weight: 600;
	}
	.saved {
		color: var(--ok);
		font-size: 0.88rem;
		animation: saved 2.2s ease forwards;
	}
	@keyframes saved {
		0%,
		70% {
			opacity: 1;
		}
		100% {
			opacity: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.saved {
			animation: none;
		}
	}
	/* Compression: what is playing, and where in the loop (the same point in A and B). */
	.now {
		display: grid;
		grid-template-columns: auto 1fr auto;
		align-items: center;
		gap: 12px;
		min-height: 34px;
	}
	.now-label {
		font-size: 0.95rem;
		color: var(--muted);
	}
	.now-label strong {
		color: var(--signal-ink);
		font-size: 1.1rem;
	}
	.playhead {
		height: 4px;
		border-radius: 2px;
		background: var(--line);
		overflow: hidden;
	}
	.playhead span {
		display: block;
		height: 100%;
		background: var(--signal);
	}
	/* The interval playing now, clear even though answers wait until the sound ends. */
	.interval.lit {
		opacity: 1;
		border-color: var(--signal);
		background: color-mix(in srgb, var(--signal) 18%, transparent);
		color: var(--signal-ink);
	}
	/* Ark UI Steps: a row of numbered dots with titles. */
	:global(.steps-list) {
		display: flex;
		gap: 6px;
		flex-wrap: wrap;
	}
	:global(.steps-item) {
		display: flex;
		align-items: center;
		gap: 6px;
		color: var(--muted);
		font-size: 0.82rem;
	}
	:global(.steps-item[data-current]) {
		color: var(--ink);
	}
	:global(.steps-indicator) {
		display: inline-grid;
		place-items: center;
		width: 22px;
		height: 22px;
		border-radius: 50%;
		border: 1px solid var(--line-strong);
		font-family: var(--font-mono);
		font-size: 0.72rem;
	}
	:global(.steps-item[data-current] .steps-indicator) {
		border-color: var(--signal);
		color: var(--signal-ink);
	}
	:global(.steps-item[data-complete] .steps-indicator) {
		background: var(--signal-soft);
		border-color: transparent;
		color: var(--signal-ink);
	}
	.steps-title {
		margin-right: 8px;
	}
	/* Ark UI SegmentGroup: the A / B listening switch. */
	:global(.ab) {
		position: relative;
		display: grid;
		grid-template-columns: 1fr 1fr;
		border: 1px solid var(--line-strong);
		border-radius: 999px;
		padding: 4px;
	}
	:global(.ab [data-part='item']) {
		position: relative;
		z-index: 1;
		text-align: center;
		padding: 12px;
		cursor: pointer;
		font-weight: 600;
		font-size: 1.05rem;
	}
	:global(.ab [data-part='indicator']) {
		background: var(--signal-soft);
		border-radius: 999px;
		width: var(--width);
		height: var(--height);
		left: var(--left);
		top: var(--top);
	}
	:global(.ab [data-part='item'][data-state='checked']) {
		color: var(--signal-ink);
	}
	.results {
		list-style: none;
		padding: 0;
		margin: 0;
		display: grid;
		gap: 10px;
	}
	.results li {
		display: grid;
		grid-template-columns: 1fr auto;
		gap: 2px 12px;
		padding: 12px 14px;
		border: 1px solid var(--line);
		border-left: 3px solid var(--bad);
		border-radius: 10px;
	}
	.results li.ok {
		border-left-color: var(--ok);
	}
	.results li.skipped {
		border-left-color: var(--line-strong);
	}
	.results li > span:last-child {
		grid-column: 1 / -1;
		color: var(--muted);
		font-size: 0.92rem;
	}
	.earned {
		color: var(--signal-ink);
		font-weight: 600;
	}
</style>
