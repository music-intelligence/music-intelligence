<script lang="ts">
	// Setup check (optional): short listening checks that say how this device plays
	// music. The overview lists every part; each runs on its own, in any order, or
	// all in a row. Each finished part saves a check carrying every part run so far
	// on this device, and votes from this browser record it while it counts (30
	// days from its oldest part). The sounds come from #lib/setupCheck.ts; the API
	// scores the answers (api/internal/server/setup.go).
	import { onDestroy, tick } from 'svelte';
	import { fade, fly } from 'svelte/transition';
	import { invalidate, pushState, replaceState } from '$app/navigation';
	import { page } from '$app/state';
	import { SegmentGroup } from '@ark-ui/svelte/segment-group';
	import Seo from '#lib/components/Seo.svelte';
	import ChoiceCards from '#lib/components/ui/ChoiceCards.svelte';
	import { api, ApiError, type Achievement } from '#lib/api.ts';
	import { announce } from '#lib/achievements.svelte.ts';
	import {
		CLIPS,
		DEVICES,
		PARTS,
		Switcher,
		bassTone,
		hugginsTrial,
		loadClips,
		loadParts,
		play,
		release,
		saveSetupCheck,
		setupSummary,
		sideCue,
		stopAll,
		type Clip,
		type ClipSet,
		type Device,
		type Part,
		type PartTrials,
		type SetupCheck
	} from '#lib/setupCheck.ts';

	const INFO: Record<Part, { title: string; what: string; time: string; optional?: boolean }> = {
		stereo: { title: 'Left and right', what: 'Do the left and right sides play where they should?', time: '20 s' },
		headphones: { title: 'Headphone test', what: 'Does each ear get its own sound, as through headphones?', time: '45 s' },
		compression: { title: 'Compression', what: 'Can you tell an MP3 copy from the original? Two levels: 32 kbps, then 64 kbps.', time: '1–3 min' },
		bass: { title: 'Deep bass', what: 'Does your setup play a 50 Hz hum?', time: '20 s', optional: true }
	};

	const shuffle = <T,>(xs: T[]): T[] => {
		const a = [...xs];
		for (let i = a.length - 1; i > 0; i--) {
			const j = Math.floor(Math.random() * (i + 1));
			[a[i], a[j]] = [a[j], a[i]];
		}
		return a;
	};
	const coin = <T,>(a: T, b: T) => (Math.random() < 0.5 ? a : b);

	// --- The check so far ------------------------------------------------------

	let device = $state<Device | null>(null);
	let check = $state<SetupCheck | null>(null); // the last one saved, for this device
	let trials = $state<PartTrials>({}); // every part's trials for this device
	$effect(() => {
		const saved = loadParts(page.data.me?.username);
		if (!saved) return;
		check = saved.check;
		trials = saved.trials;
		device = saved.check.device;
	});
	// A new device starts a new check; the old one still counts until a part is saved.
	const sameDevice = $derived(!!check && device === check.device);
	const result = (p: Part) => (sameDevice && check ? check[p] : null);
	// A part counts as run when the check has its result (checks from before parts have no times).
	const ran = (p: Part) => sameDevice && check?.[p] != null;
	const left = $derived(PARTS.filter((p) => !ran(p)));
	const anyRun = $derived(PARTS.some((p) => ran(p)));
	function pickDevice(d: Device) {
		device = d;
	}

	// --- Moving between the overview and a part --------------------------------

	// The part open, if it was opened on this visit (its trials are drawn); else the overview.
	let drawnFor = $state<Part | null>(null);
	const view = $derived(page.state.setupPart && page.state.setupPart === drawnFor ? page.state.setupPart : null);
	let queue = $state<Part[]>([]); // parts still to run in this go (run all)
	let finished = $state(false); // the open part is done: show its result
	let stage = $state<HTMLElement | null>(null);
	const still = typeof matchMedia !== 'undefined' && matchMedia('(prefers-reduced-motion: reduce)').matches;
	const slide = { x: 28, duration: still ? 0 : 240 };
	const appear = { duration: still ? 0 : 200 };

	async function open(p: Part, rest: Part[], replace = false) {
		stopAll();
		volumeOn = false;
		volumeLoop = null;
		reset(p);
		drawnFor = p;
		queue = rest;
		finished = false;
		(replace ? replaceState : pushState)('', { setupPart: p });
		if (p === 'compression' && !clips) void fetchClips();
		await tick();
		stage?.scrollIntoView({ behavior: still ? 'auto' : 'smooth', block: 'start' });
	}
	const runOne = (p: Part) => open(p, []);
	const runAll = () => left.length && open(left[0], left.slice(1));
	const next = () => queue.length && open(queue[0], queue.slice(1), true);
	function overview() {
		stopAll();
		if (page.state.setupPart) history.back();
	}
	// Leaving a part, by the back button too, silences it.
	let shown: Part | null = null;
	$effect(() => {
		if (view !== shown) {
			if (shown) {
				stopAll();
				switcher = null;
				listen = null;
				busy = false;
			}
			shown = view;
		}
	});

	// --- Trials ------------------------------------------------------------------

	let sides = $state<('left' | 'right')[]>([]);
	let hugTargets = $state<(1 | 2 | 3)[]>([]);
	let compTrials = $state<{ kbps: 32 | 64; clip: Clip; compressed: 'a' | 'b' }[]>([]);
	let bassTargets = $state<('a' | 'b')[]>([]);
	let answers = $state<(string | number)[]>([]);
	let level = $state<32 | 64>(32); // compression level now
	let levelDone = $state(false); // between the two compression levels

	const drawComp = (kbps: 32 | 64, n: number) =>
		shuffle<Clip>(n === 6 ? [...CLIPS, ...CLIPS] : [...shuffle([...CLIPS]), CLIPS[Math.floor(Math.random() * 3)]]).map((clip) => ({
			kbps,
			clip,
			compressed: coin<'a' | 'b'>('a', 'b')
		}));

	function reset(p: Part) {
		answers = [];
		heard = false;
		saved = 0;
		levelDone = false;
		level = 32;
		triedA = triedB = false;
		if (p === 'stereo') sides = shuffle<'left' | 'right'>(['left', 'right', 'left', 'right']);
		if (p === 'headphones') hugTargets = Array.from({ length: 6 }, () => (1 + Math.floor(Math.random() * 3)) as 1 | 2 | 3);
		if (p === 'compression') compTrials = drawComp(32, 4);
		if (p === 'bass') bassTargets = Array.from({ length: 3 }, () => coin<'a' | 'b'>('a', 'b'));
	}

	// Playback state for the current trial.
	let busy = $state(false); // a sound is playing
	let heard = $state(false); // the current trial was played through
	let lit = $state<string | null>(null); // the interval playing now (1–3, a, b)
	let saved = $state(0); // bumped on every answer: "Answer saved" shows briefly

	function answer(a: string | number, total: number, done: () => void) {
		answers.push(a);
		heard = false;
		saved += 1;
		if (answers.length === total) done();
	}

	// Volume (on the overview)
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
		// The judge may have opened a part, or left the page, while the music loaded.
		if (!clips || view || gone) return;
		volumeLoop?.stop();
		volumeLoop = new Switcher(clips.groove.ref, clips.groove.ref);
		volumeLoop.show('a');
		volumeOn = true;
	}

	// Left and right
	async function playSide() {
		busy = true;
		await play(sideCue(sides[answers.length]));
		busy = false;
		heard = true;
	}
	const answerSide = (a: string) =>
		answer(a, sides.length, () => finish('stereo', sides.map((side, i) => ({ side, answer: answers[i] }))));

	// Headphones (Huggins pitch)
	async function playHuggins() {
		busy = true;
		const t = hugTargets[answers.length];
		const timers = [0, 1500, 3000].map((ms, i) => setTimeout(() => (lit = String(i + 1)), ms));
		await play(hugginsTrial(t));
		timers.forEach(clearTimeout);
		lit = null;
		busy = false;
		heard = true;
	}
	const answerHuggins = (n: number) =>
		answer(n, hugTargets.length, () => finish('headphones', hugTargets.map((target, i) => ({ target, answer: answers[i] }))));

	// Compression: level 1 at 32 kbps; level 2 at 64 kbps only if all of level 1 was right.
	let clips = $state<Record<Clip, ClipSet> | null>(null);
	let clipError = $state<string | null>(null);
	let switcher: Switcher | null = null;
	let listen = $state<'a' | 'b' | null>(null);
	let triedA = $state(false);
	let triedB = $state(false);
	const levelTrials = $derived(compTrials.filter((t) => t.kbps === level));
	const levelAnswers = $derived(answers.slice(compTrials.length - levelTrials.length));
	async function fetchClips() {
		try {
			clips = await loadClips();
		} catch {
			clipError = 'The music for this part could not be loaded. Check your connection and reload the page.';
		}
	}
	function showSide(side: 'a' | 'b') {
		if (!clips || levelDone) return;
		const t = compTrials[answers.length];
		if (!switcher) {
			const { ref } = clips[t.clip];
			const low = t.kbps === 32 ? clips[t.clip].k32 : clips[t.clip].k64;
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
		answers.push(a);
		heard = false;
		saved += 1;
		if (answers.length < compTrials.length) {
			// Keep listening: the next clip starts on A (which version A is was drawn at random).
			showSide('a');
			return;
		}
		const right = compTrials.filter((t, i) => answers[i] === t.compressed).length;
		if (level === 32 && right === compTrials.length) {
			levelDone = true; // offer the 64 kbps level
			return;
		}
		finishCompression();
	}
	function startLevel2() {
		level = 64;
		levelDone = false;
		saved = 0;
		compTrials = [...compTrials, ...drawComp(64, 6)];
		showSide('a');
	}
	const finishCompression = () => {
		levelDone = false;
		finish('compression', compTrials.map((t, i) => ({ ...t, answer: answers[i] })));
	};

	// Bass: a 50 Hz tone in interval A or B.
	async function playBass() {
		busy = true;
		const t = bassTargets[answers.length];
		lit = 'a';
		await play(bassTone(t === 'a'));
		lit = null;
		await new Promise((r) => setTimeout(r, 500));
		if (gone || view !== 'bass') return;
		lit = 'b';
		await play(bassTone(t === 'b'));
		lit = null;
		busy = false;
		heard = true;
	}
	const answerBass = (a: string) =>
		answer(a, bassTargets.length, () => finish('bass', bassTargets.map((target, i) => ({ target, answer: answers[i] }))));

	// --- Saving: every part this device has, each time one finishes ---------------

	let saving = $state(false);
	let saveError = $state<string | null>(null);
	let pending: { part: Part; trials: unknown[] } | null = null;
	let earned = $state<Achievement | null>(null);

	function finish(part: Part, t: unknown[]) {
		pending = { part, trials: t };
		finished = true;
		void submit();
	}

	async function submit() {
		if (!pending || !device) return;
		saving = true;
		saveError = null;
		try {
			if (!page.data.me) {
				await api('/guest', { method: 'POST' });
				await invalidate('app:me');
			}
			// Parts from another device don't carry over.
			const mine: PartTrials = sameDevice ? { ...trials } : {};
			const at: Partial<Record<Part, string>> = sameDevice ? { ...check?.at } : {};
			mine[pending.part] = pending.trials;
			at[pending.part] = new Date().toISOString();
			const res = await api<SetupCheck & { achievement?: Achievement }>('/me/setup-checks', {
				method: 'POST',
				json: { device, ...mine, at }
			});
			const { achievement, ...saved } = res;
			check = saved;
			trials = mine;
			if (page.data.me) saveSetupCheck(page.data.me.username, saved, mine);
			pending = null;
			if (achievement) {
				earned = achievement;
				announce([achievement]);
				invalidate('app:me');
			}
		} catch (e) {
			saveError = e instanceof ApiError ? e.message : 'This part could not be saved.';
		} finally {
			saving = false;
		}
	}

	// --- Results ---------------------------------------------------------------

	const wireless = $derived(device === 'wireless');
	const onHeadphones = $derived(device === 'wired' || device === 'wireless');
	function score(p: Part): string {
		if (!check) return '';
		if (p === 'compression') {
			// Checks from before the 32 kbps level have one score, at 64 kbps.
			const [s, kbps] = check.scores.compression64 ? [check.scores.compression64, 64] : check.scores.compression32 ? [check.scores.compression32, 32] : [check.scores.compression, 64];
			return s ? `${s[0]} of ${s[1]} at ${kbps} kbps` : '';
		}
		const s = check.scores[p];
		if (!s) return '';
		return `${s[0]} of ${s[1]}`;
	}
	function advice(p: Part): string {
		const c = check;
		if (!c) return '';
		if (p === 'stereo')
			return c.stereo
				? 'Each side plays where it should.'
				: 'Left and right did not come through as expected. You may be hearing mono (a phone speaker, one earbud, or a mono setting in accessibility), or the sides are swapped.';
		if (p === 'headphones')
			return c.headphones
				? 'Passed: each ear gets its own sound.'
				: onHeadphones
					? 'Not passed. Check that both sides are on, and that nothing mixes the two ears (spatial audio or a mono setting can).'
					: 'As expected on speakers: this test only works through headphones.';
		if (p === 'compression') {
			const hide = wireless
				? 'Bluetooth compresses everything it plays, which can hide the difference; wired headphones usually show it.'
				: device === 'builtin'
					? 'Small speakers hide much of the difference; headphones usually show it.'
					: device === 'wired'
						? 'Wired headphones usually show it: try a quiet room, and listen to the cymbals and hi-hats.'
						: 'Many setups hide it; headphones usually show it.';
			if (c.compressionKbps === 64) return 'You told even a 64 kbps MP3 from the original: your setup shows fine detail.';
			if (c.compressionKbps === 32)
				return c.scores.compression64
					? `You heard the 32 kbps copy but not reliably the 64 kbps one. That is common: 64 kbps is hard to hear. ${hide}`
					: 'You heard the 32 kbps copy. Run it again and try the 64 kbps level for the finer detail.';
			return `You could not reliably tell even a 32 kbps MP3 from the original. ${hide}`;
		}
		return c.bass
			? 'You heard 50 Hz: your setup plays deep bass.'
			: 'No 50 Hz: small speakers and some earbuds can’t play it, so the deepest bass in songs won’t reach you.';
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

	// Keys A and B switch versions in the compression part.
	function onkeydown(e: KeyboardEvent) {
		if (view !== 'compression' || !clips || finished || levelDone || e.metaKey || e.ctrlKey || e.altKey) return;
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
	let gone = false;
	onDestroy(() => {
		gone = true;
		release();
	});
</script>

<svelte:window {onkeydown} />

<Seo title="Check your listening setup" description="Short listening checks of the headphones or speakers you judge with: stereo, headphones, compression and bass. Run them all or one at a time." />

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

{#snippet status(p: Part)}
	{#if ran(p)}
		<span class="status" class:ok={result(p) === true} class:bad={result(p) === false}>
			{result(p) ? '✓ Passed' : 'Not passed'}<span class="mono">{score(p)}</span>
		</span>
	{:else}
		<span class="status none">Not checked yet</span>
	{/if}
{/snippet}

<div class="wrap d-page">
	<header class="d-hero">
		<div>
			<p class="d-kicker"><a href="/rules">Judging</a><span>Optional</span><span>Run all or one at a time</span></p>
			<h1 class="sh1">Check your listening setup</h1>
			<p class="d-desc">
				Hear how your headphones or speakers play music before you judge. Votes count the same whatever your setup; Music Intelligence records which setup each vote was made
				on, to check that rankings hold on every kind of setup.
			</p>
		</div>
		<div class="d-verdict quiet">
			<span class="d-v-k">Your setup</span>
			{#if anyRun && check}
				<span class="d-v-n">{PARTS.filter((p) => result(p) === true).length}<small>/{PARTS.length}</small></span>
				<span class="d-v-place">checks passed</span>
				<span class="d-v-sub">{setupSummary(check)}</span>
			{:else}
				<span class="d-v-none">Not checked yet</span>
				<span class="d-v-sub">About {PARTS.length} short checks, a few minutes in all.</span>
			{/if}
		</div>
	</header>

	<section class="stage" bind:this={stage}>
		{#key view}
			<div class="view" in:fade={appear}>
				{#if !view}
					<!-- Overview: device, volume, and every part with its result. -->
					<div class="block">
						<header class="d-head"><p class="n">01</p><h2>What are you listening on right now?</h2></header>
						<p class="muted">Use what you judge with. If you switch, say between your phone and your laptop, check each one.</p>
						<div class="devices">
							<ChoiceCards options={DEVICES} value={device} label="What you are listening on" onchange={(v) => pickDevice(v as Device)} />
						</div>
						{#if check && device && device !== check.device}
							<p class="notice">Your results so far are for {setupSummary(check).split(' · ')[0].toLowerCase()}. Checks on this device start afresh.</p>
						{/if}
					</div>

					<div class="block">
						<header class="d-head"><p class="n">02</p><h2>Set a comfortable volume</h2></header>
						<p>Play the music and set your volume to a level you would happily listen at for a while. Keep it there for every check: some sounds are quiet on purpose.</p>
						{#if clipError}<p class="error">{clipError}</p>{/if}
						<div class="actions">
							<button class="btn" onclick={toggleVolume} disabled={volumeLoading}>{volumeLoading ? 'Loading…' : volumeOn ? '■ Stop' : '▶ Play music'}</button>
						</div>
					</div>

					<div class="block">
						<header class="d-head"><p class="n">03</p><h2>The checks</h2></header>
						{#if !device}<p class="hint">Say what you are listening on first.</p>{/if}
						<ul class="parts">
							{#each PARTS as p (p)}
								<li class:ok={result(p) === true} class:bad={result(p) === false}>
									<div class="part-head">
										<strong>{INFO[p].title}</strong>
										<span class="muted small">{INFO[p].time}{INFO[p].optional ? ' · optional' : ''}</span>
									</div>
									<span class="part-what">{INFO[p].what}</span>
									<div class="part-foot">
										{@render status(p)}
										<button class="btn btn-sm" disabled={!device} onclick={() => runOne(p)}>{ran(p) ? '↻ Run again' : '▶ Run'}</button>
									</div>
								</li>
							{/each}
						</ul>
						<div class="actions">
							{#if left.length}
								<button class="btn btn-primary" disabled={!device} onclick={runAll}>
									{anyRun ? `Run the ${left.length === 1 ? 'last check' : `other ${left.length}`}` : 'Run all checks'}
								</button>
							{/if}
							{#if anyRun}<a class="btn" class:btn-primary={!left.length} href="/battle">Start judging</a>{/if}
						</div>
					</div>

					{#if anyRun && check}
						<p class="muted small">
							<strong>{setupSummary(check)}.</strong> Votes from this browser carry this setup until {new Date(check.validUntil).toLocaleDateString(undefined, {
								dateStyle: 'medium'
							})}, 30 days after its oldest check. Every vote counts the same. Your results are private: your profile shows only that you
							checked.
						</p>
					{/if}
				{:else}
					<button class="back btn btn-ghost btn-sm" onclick={overview}>← All checks</button>

					{#if finished}
						<!-- The part's result, once saved. -->
						{#if saveError}
							<h2>Not saved</h2>
							<p class="error">{saveError}</p>
							<div class="actions"><button class="btn" onclick={submit}>Try again</button></div>
						{:else if saving || !check}
							<p class="muted">Saving…</p>
						{:else}
							<h2>{INFO[view].title}: {result(view) ? 'passed' : 'not passed'}</h2>
							<ul class="results">
								<li class:ok={result(view) === true}>
									<strong>{INFO[view].title}</strong><span class="mono">{score(view)}</span>
									<span>{advice(view)}</span>
								</li>
							</ul>
							{#if earned}
								<p class="earned">★ {earned.title} <span class="mono">+{earned.xp} XP</span></p>
							{/if}
							<div class="actions">
								{#if queue.length}
									<button class="btn btn-primary" onclick={next}>Next: {INFO[queue[0]].title} →</button>
								{/if}
								<button class="btn" class:btn-primary={!queue.length} onclick={overview}>All checks</button>
								<button class="btn btn-ghost" onclick={() => open(view!, queue, true)}>↻ Run again</button>
							</div>
						{/if}
					{:else if view === 'stereo'}
						<h2>Left and right</h2>
						<p>Three notes play in one ear or on one side only. Where do you hear them? Each sound is new, so listen to every one.</p>
						{@render progress(answers.length, sides.length, 'Sound')}
						{#key answers.length}
							<div class="trial-body" in:fly={slide}>
								<div class="actions">
									<button class="btn" class:btn-primary={!heard} onclick={playSide} disabled={busy}>
										{busy ? 'Playing…' : heard ? '↻ Play again' : `▶ Play sound ${answers.length + 1}`}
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
					{:else if view === 'headphones'}
						<h2>Headphone test</h2>
						<p>
							Each sound is three bursts of noise. One burst hides a faint tone, like a quiet whistle inside the hiss. Which one? Through
							headphones it is easy to hear; over speakers it vanishes, so there just guess.
						</p>
						{@render progress(answers.length, hugTargets.length, 'Sound')}
						{#key answers.length}
							<div class="trial-body" in:fly={slide}>
								<div class="actions">
									<button class="btn" class:btn-primary={!heard} onclick={playHuggins} disabled={busy}>
										{busy ? `Playing burst ${lit ?? '…'} of 3` : heard ? '↻ Play again' : `▶ Play sound ${answers.length + 1}`}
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
					{:else if view === 'compression'}
						<h2>Compression <span class="level">Level {level === 32 ? 1 : 2} of 2 · {level} kbps</span></h2>
						{#if levelDone}
							<div class="trial-body" in:fly={slide}>
								<p class="passed">✓ Level 1 passed: you heard the 32 kbps copy every time.</p>
								<p>
									Level 2 is the same game with a 64 kbps copy, which is much closer to the original. Most setups and most ears can't tell it
									reliably, so don't worry if you can't.
								</p>
								<div class="actions">
									<button class="btn btn-primary" onclick={startLevel2}>Try level 2</button>
									<button class="btn btn-ghost" onclick={finishCompression}>Stop here</button>
								</div>
							</div>
						{:else}
							<p>
								The same music twice: one is the original, the other a lower-quality copy (an MP3 at {level} kbps). Switch between A and B
								as often as you like; the music carries on from the same moment, only the quality changes. Which one is the copy?
							</p>
							<p class="hint">
								{level === 32
									? 'At 32 kbps the copy sounds muffled, as if a blanket were over the speakers: cymbals and hi-hats lose their shine.'
									: 'At 64 kbps the difference is small: listen to cymbals, hi-hats and the air around the instruments; the copy sounds duller or slightly swirly.'}<span
									class="keys"
								>
									Keys <kbd>A</kbd> and <kbd>B</kbd> switch too.</span
								>
							</p>
							{@render progress(levelAnswers.length, levelTrials.length, 'Clip')}
							{#if clipError}
								<p class="error">{clipError}</p>
							{:else if !clips}
								<p class="muted">Loading the music…</p>
							{:else}
								{#key answers.length}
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
						{/if}
					{:else if view === 'bass'}
						<h2>Deep bass <span class="muted small">(optional)</span></h2>
						<p>
							Each sound is two parts, A then B. A low hum plays in one of them; the other is silent. Where is the hum? Small speakers often
							can't play it at all.
						</p>
						{@render progress(answers.length, bassTargets.length, 'Sound')}
						{#key answers.length}
							<div class="trial-body" in:fly={slide}>
								<div class="actions">
									<button class="btn" class:btn-primary={!heard} onclick={playBass} disabled={busy}>
										{busy ? `Playing ${lit ? lit.toUpperCase() : '…'}` : heard ? '↻ Play again' : `▶ Play sound ${answers.length + 1}`}
									</button>
								</div>
								<p class="hint">Where was the hum?</p>
								<div class="answers">
									{#each ['a', 'b'] as side (side)}
										<button class="btn interval" class:lit={lit === side} disabled={!heard || busy} onclick={() => answerBass(side)}>{side.toUpperCase()}</button>
									{/each}
								</div>
							</div>
						{/key}
					{/if}
				{/if}
			</div>
		{/key}
	</section>
</div>

<style>
	h2 {
		font-size: 1.35rem;
		margin: 0 0 10px;
	}
	.small {
		font-size: 0.88rem;
	}
	.stage {
		max-width: 820px;
		margin-top: 64px;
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
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 10px;
		align-items: center;
	}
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
	/* Overview: three numbered blocks, then each part with its result. */
	.view {
		display: grid;
		gap: 14px;
	}
	.block {
		display: grid;
		gap: 14px;
	}
	.block + .block {
		margin-top: 48px;
	}
	.block :global(.d-head) {
		margin-bottom: 4px;
	}
	.sh1 {
		margin: 0;
		font-size: clamp(2.4rem, 5vw, 3.8rem);
		line-height: 1.05;
	}
	.d-v-n small {
		font-size: 0.4em;
		color: var(--muted);
		letter-spacing: 0;
	}
	/* Devices side by side where there is room, so the checks stay in view. */
	.devices :global(.choice-cards) {
		grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
	}
	/* The checks: one ruled row each, its result in words in its colour. */
	.parts {
		list-style: none;
		padding: 0;
		margin: 0;
		display: grid;
	}
	.parts li {
		display: grid;
		gap: 4px;
		padding: 16px 0;
		border-top: 1px solid var(--line);
	}
	.parts li:first-child {
		border-top: 0;
	}
	.part-head {
		display: flex;
		justify-content: space-between;
		gap: 12px;
		align-items: baseline;
	}
	.part-what {
		color: var(--muted);
		font-size: 0.92rem;
	}
	.part-foot {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 12px;
		flex-wrap: wrap;
	}
	.status {
		display: inline-flex;
		gap: 8px;
		align-items: baseline;
		font-size: 0.9rem;
		font-weight: 600;
	}
	.status .mono {
		font-weight: 400;
		color: var(--muted);
		font-size: 0.82rem;
	}
	.status.ok {
		color: var(--ok);
	}
	.status.bad {
		color: var(--bad);
	}
	.status.none {
		color: var(--muted);
		font-weight: 400;
	}
	.back {
		justify-self: start;
		margin-left: -10px;
	}
	.level {
		margin-left: 8px;
		font-family: var(--font-mono);
		font-size: 0.78rem;
		color: var(--signal-ink);
		vertical-align: 3px;
	}
	.passed {
		color: var(--ok);
		font-weight: 600;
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
		padding: 14px 0;
		border-top: 2px solid var(--bad);
		border-bottom: 1px solid var(--line);
	}
	.results li.ok {
		border-top-color: var(--ok);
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
