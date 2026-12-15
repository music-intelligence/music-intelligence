<script lang="ts">
	// Setup check (optional): a few minutes of listening that say how this device
	// plays music. Every vote from this browser then records the check for 30
	// days. The sounds come from #lib/setupCheck.ts; the API scores the answers.
	import { onDestroy } from 'svelte';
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
		saveSetupCheck,
		setupSummary,
		sideCue,
		stop,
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

	// Trials, drawn once per visit.
	const sides = shuffle<'left' | 'right'>(['left', 'right', 'left', 'right']);
	const hugTargets = Array.from({ length: 6 }, () => (1 + Math.floor(Math.random() * 3)) as 1 | 2 | 3);
	const compTrials = shuffle<Clip>([...CLIPS, ...CLIPS]).map((clip) => ({ clip, compressed: coin<'a' | 'b'>('a', 'b') }));
	const bassTargets = Array.from({ length: 3 }, () => coin<'a' | 'b'>('a', 'b'));

	let stereoAnswers = $state<string[]>([]);
	let hugAnswers = $state<number[]>([]);
	let compAnswers = $state<string[]>([]);
	let bassAnswers = $state<string[] | null>([]);

	// Playback state for the current trial.
	let busy = $state(false); // a sound is playing
	let heard = $state(false); // the current trial was played through
	let lit = $state<string | null>(null); // the interval playing now (1–3, a, b)

	function nextStep() {
		stop();
		volumeOn = false;
		switcher?.stop();
		switcher = null;
		heard = false;
		step += 1;
		if (step === 4 && !clips) void fetchClips();
		if (step === STEPS.length - 1) void submit();
	}

	// Volume
	let volumeOn = $state(false);
	let volumeLoop: Switcher | null = null;
	async function toggleVolume() {
		if (volumeOn) {
			volumeLoop?.stop();
			volumeOn = false;
			return;
		}
		if (!clips) await fetchClips();
		if (!clips) return;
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
		heard = false;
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
		heard = false;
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
	function answerCompression(a: 'a' | 'b') {
		switcher?.stop();
		switcher = null;
		listen = null;
		triedA = triedB = false;
		compAnswers.push(a);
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
		lit = 'b';
		await play(bassTone(t === 'b'));
		lit = null;
		busy = false;
		heard = true;
	}
	function answerBass(a: string) {
		bassAnswers!.push(a);
		heard = false;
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
		stereoAnswers = [];
		hugAnswers = [];
		compAnswers = [];
		bassAnswers = [];
		result = null;
		step = 1;
	}

	onDestroy(() => {
		stop();
		switcher?.stop();
		volumeLoop?.stop();
	});

	const wireless = $derived(device === 'wireless');
	const onHeadphones = $derived(device === 'wired' || device === 'wireless');
	const score = (k: string) => (result?.scores[k] ? `${result.scores[k][0]} of ${result.scores[k][1]}` : '');
</script>

<Seo title="Check your listening setup" description="A three-minute listening check of the headphones or speakers you judge with: stereo, headphones, compression and bass." />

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

	<section class="card stage">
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
				<button class="btn" onclick={toggleVolume}>{volumeOn ? '■ Stop' : '▶ Play music'}</button>
				<button class="btn btn-primary" onclick={nextStep}>The volume is set</button>
			</div>
		{:else if step === 2}
			<h2>Left and right</h2>
			<p>Three notes play in one ear or on one side only. Where do you hear them?</p>
			<p class="mono muted">Sound {stereoAnswers.length + 1} of {sides.length}</p>
			<div class="actions">
				<button class="btn" onclick={playSide} disabled={busy}>{heard ? '↻ Play again' : '▶ Play'}</button>
			</div>
			<div class="answers">
				<button class="btn" disabled={!heard || busy} onclick={() => answerSide('left')}>Left</button>
				<button class="btn" disabled={!heard || busy} onclick={() => answerSide('both')}>Both sides the same</button>
				<button class="btn" disabled={!heard || busy} onclick={() => answerSide('right')}>Right</button>
			</div>
		{:else if step === 3}
			<h2>Headphone test</h2>
			<p>
				Three bursts of noise. One of them hides a faint tone, like a quiet whistle inside the hiss. Which one? Through headphones it is easy
				to hear; over speakers it vanishes, so there just guess.
			</p>
			<p class="mono muted">Sound {hugAnswers.length + 1} of {hugTargets.length}</p>
			<div class="actions">
				<button class="btn" onclick={playHuggins} disabled={busy}>{heard ? '↻ Play again' : '▶ Play'}</button>
			</div>
			<div class="answers">
				{#each [1, 2, 3] as n (n)}
					<button class="btn interval" class:lit={lit === String(n)} disabled={!heard || busy} onclick={() => answerHuggins(n)}>{n}</button>
				{/each}
			</div>
		{:else if step === 4}
			<h2>Compression</h2>
			<p>
				The same music twice: one is the original, the other a lower-quality copy (an MP3 at 64 kbps). Switch between A and B as often as
				you like. Which one is the copy? Listen to cymbals, hi-hats and the air around the instruments.
			</p>
			<p class="mono muted">Clip {compAnswers.length + 1} of {compTrials.length}</p>
			{#if clipError}
				<p class="error">{clipError}</p>
			{:else if !clips}
				<p class="muted">Loading the music…</p>
			{:else}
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
							<SegmentGroup.ItemText>▶ {side.toUpperCase()}</SegmentGroup.ItemText>
							<SegmentGroup.ItemControl />
							<SegmentGroup.ItemHiddenInput />
						</SegmentGroup.Item>
					{/each}
				</SegmentGroup.Root>
				<div class="answers">
					<button class="btn" disabled={!triedA || !triedB} onclick={() => answerCompression('a')}>A is the copy</button>
					<button class="btn" disabled={!triedA || !triedB} onclick={() => answerCompression('b')}>B is the copy</button>
				</div>
			{/if}
		{:else if step === 5}
			<h2>Deep bass <span class="muted small">(optional)</span></h2>
			<p>A low hum plays in A or in B, the other is silent. Where is the hum? Small speakers often can't play it at all.</p>
			<p class="mono muted">Sound {(bassAnswers ?? []).length + 1} of {bassTargets.length}</p>
			<div class="actions">
				<button class="btn" onclick={playBass} disabled={busy}>{heard ? '↻ Play again' : '▶ Play'}</button>
				<button class="btn btn-ghost" onclick={skipBass} disabled={busy}>Skip this step</button>
			</div>
			<div class="answers">
				{#each ['a', 'b'] as side (side)}
					<button class="btn interval" class:lit={lit === side} disabled={!heard || busy} onclick={() => answerBass(side)}>{side.toUpperCase()}</button>
				{/each}
			</div>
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
	.answers {
		display: flex;
		gap: 10px;
		flex-wrap: wrap;
	}
	.answers .btn {
		flex: 1 1 0;
		min-width: 90px;
	}
	.interval.lit {
		border-color: var(--signal);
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
