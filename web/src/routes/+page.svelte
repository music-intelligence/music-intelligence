<script lang="ts">
	import Seo, { SITE_NAME, GITHUB_URL, DISCORD_URL } from '#lib/components/Seo.svelte';
	import { PUBLIC_SPEC_URL } from '$app/env/public';
	import { isListeningTest } from '#lib/listening.ts';
	import { tick } from 'svelte';
	import PlayIcon from '~icons/iconoir/play-solid';
	import BattleSkeleton from '#lib/components/BattleSkeleton.svelte';
	import { page } from '$app/state';
	import { AREA_LABEL, seriesHref, systemHref, systemName, type Area } from '#lib/api.ts';
	import { groupRows } from '#lib/boardGroups.ts';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import Ranking from '#lib/components/Ranking.svelte';
	import BattleIcon from '~icons/iconoir/headset';
	import ArrowIcon from '~icons/iconoir/arrow-right';

	let { data } = $props();
	let arena = $state.raw<Promise<typeof import('#lib/components/BattleArena.svelte')> | null>(null);
	let inlineTask = $state('');
	let closeButton = $state<HTMLButtonElement>();
	let opener = $state<HTMLButtonElement>();

	async function begin(task = '') {
		inlineTask = task;
		arena = import('#lib/components/BattleArena.svelte');
		await tick();
		closeButton?.focus({ preventScroll: true });
		window.scrollTo(0, 0);
	}
	async function closeBattle() {
		arena = null;
		await tick();
		opener?.focus();
	}
	const judge = $derived(data.me && data.me.kind !== 'guest' ? data.me : null);
	const areas: Area[] = ['create', 'manipulate', 'understand', 'interact'];

	const votes = $derived(data.experiments.reduce((n, x) => n + x.experiment.votes, 0));
	/** Every take Music Intelligence has imported for listening, across all experiments. */
	const takes = $derived(data.experiments.reduce((n, x) => n + x.experiment.outputs, 0));
	const ranked = $derived(data.catalog.filter((e) => e.benchmarked.length).length);
	const fmt = (n: number) => n.toLocaleString('en');

	const stats = $derived([
		{ label: 'blind votes', value: votes },
		{ label: 'models catalogued', value: data.catalog.length },
		{ label: 'ranked by ear', value: ranked },
		{ label: 'takes in the pool', value: takes }
	]);

	// The flagship ranking in full, one row per model (its best variant), drawn on one rating scale.
	const board = $derived(data.board?.board ?? null);
	const systems = $derived(board?.systems ?? {});

	// The hero's side column: which model family leads now (shown by its best-rated member;
	// ratings are never pooled), and what is open for judging.
	const families = $derived(board ? groupRows(board.rows, board.systems, 'family').filter((g) => g.best.rating != null) : []);
	const lead = $derived(families[0] ?? null);
	const second = $derived(families[1] ?? null);
	/** A family's name, or the system's own when it belongs to none. */
	const famName = (g: (typeof families)[number]) => systems[g.best.system]?.series ?? systemName(systems[g.best.system], g.best.system);
	const famHref = (g: (typeof families)[number]) => {
		const sys = systems[g.best.system];
		return sys?.series ? seriesHref(sys.series) : systemHref(sys, g.best.system);
	};
	/** The leader is clear only when its interval no longer overlaps the runner-up's. */
	const clear = $derived(lead && second ? (lead.best.ci_low ?? lead.best.rating!) > (second.best.ci_high ?? second.best.rating!) : false);
	const open = $derived(
		data.experiments
			.map((x) => x.experiment)
			.filter(isListeningTest)
			.sort((a, b) => b.votes - a.votes)
	);
	const live = $derived(open.length > 0);

	const steps = [
		{ title: 'Same brief', text: 'Two tracks answer one prompt, made under the same rules. No hand-picking.' },
		{ title: 'Listen blind', text: 'Random order, matched loudness, no names. Only your ears decide.' },
		{ title: 'Vote, then reveal', text: 'The names appear, the ranking moves and your taste profile grows.' }
	];
	const principles = ['Blind', 'Open data', 'Not for sale', 'Honest intervals'];

	const siteLd = [
		{
			'@context': 'https://schema.org',
			'@type': 'WebSite',
			name: SITE_NAME,
			alternateName: 'MIB',
			url: page.url.origin + '/',
			description: 'An independent, open benchmark of music AI built on blind listening battles.'
		},
		{
			'@context': 'https://schema.org',
			'@type': 'Organization',
			name: SITE_NAME,
			alternateName: 'MIB',
			url: page.url.origin + '/',
			logo: page.url.origin + '/icon-512.png',
			sameAs: [GITHUB_URL, DISCORD_URL, PUBLIC_SPEC_URL.replace(/\/spec$/, '')]
		}
	];
</script>

<Seo
	full
	title="Music Intelligence: how good is music AI, really?"
	description="An independent, open benchmark of music AI. Judge blind listening battles between AI music generators and see public rankings with honest uncertainty, for open-weight and proprietary systems alike."
	jsonld={siteLd}
/>

<div class="wrap page" class:playing={!!arena}>
	{#if arena}
		<section class="listening" aria-label="Blind battle">
			<div class="return">
				<button class="text-link" bind:this={closeButton} onclick={closeBattle}>← Back to overview</button>
			</div>
			{#await arena}
				<BattleSkeleton />
			{:then module}
				<module.default {inlineTask} />
			{:catch}
				<p role="alert">Couldn’t load the player. <a href="/battle" data-sveltekit-reload>Open the battle page</a></p>
			{/await}
		</section>
	{:else}
		<section class="hero">
			<div class="intro">
				<p class="kicker mono"><span class="pulse" aria-hidden="true"></span>Blind listening benchmark</p>
				<h1>How good is music&nbsp;AI, <span class="hl">really?</span></h1>
				<p class="sub">Two tracks, one brief, no names. Listen blind, pick your favourite and find out which model made each track.</p>
				<div class="actions">
					{#if live}<button class="btn btn-signal" bind:this={opener} onclick={() => begin()}><BattleIcon aria-hidden="true" />{judge ? 'Continue judging' : 'Start a battle'}</button>{/if}
					<a class="text-link" href="#ranking">See the ranking <ArrowIcon aria-hidden="true" /></a>
				</div>
				{#if live && !judge}<p class="trial">No account needed. Guest votes stay out of the rankings.</p>{/if}
			</div>

			{#if live || lead}
				<aside class="now" aria-label="The benchmark right now">
					{#if live}
						<p class="tag mono">Choose a blind battle</p>
						<ul class="tasks">
							{#each open as e (e.id)}
								<li>
									<button onclick={() => begin(e.taskId)} aria-label="Start {e.task} battle">
										<span class="play"><PlayIcon aria-hidden="true" /></span>
										<span>{e.task}</span>
										<span class="tv mono">{fmt(e.outputs)} takes</span>
									</button>
								</li>
							{/each}
						</ul>
					{:else if lead}
						{@const sys = systems[lead.best.system]}
						<p class="tag mono">Leading model family · music generation</p>
						<a class="leader" href={famHref(lead)}>
							<MakerLogo logo={sys?.logo} name={sys?.provider ?? lead.best.system} size={40} />
							<span class="ln">{famName(lead)}</span>
							<span class="lr mono">{Math.round(lead.best.rating!)}</span>
						</a>
						{#if sys?.series}<p class="best-of">Best rated: <a href={systemHref(sys, lead.best.system)}>{systemName(sys, lead.best.system)}</a>{lead.members.length > 1 ? `, of ${lead.members.length} rated in the family` : ''}</p>{/if}
						{#if second}
							<p class="margin">
								<strong>+{Math.round(lead.best.rating! - second.best.rating!)}</strong> over {famName(second)}, the next family{clear ? ': a clear lead.' : ', but their intervals still overlap: not settled yet.'}
							</p>
						{/if}
					{/if}
				</aside>
			{/if}
		</section>
	{/if}

	<!-- The numbers, as one ruled line. -->
	<dl class="stats" aria-label="Music Intelligence in numbers">
		{#each stats as s (s.label)}
			<div><dd>{fmt(s.value)}</dd><dt>{s.label}</dt></div>
		{/each}
	</dl>

	<!-- Each live benchmark's ranking, drawn on one rating scale so the overlap of intervals shows. -->
	{#each data.boards as b, i (b.family.slug)}
		{@const bs = b.board}
		{@const rated = bs ? bs.rows.filter((r) => r.rating != null).length : 0}
		{@const fv = data.experiments.filter((x) => x.experiment.familySlug === b.family.slug).reduce((n, x) => n + x.experiment.votes, 0)}
		{@const nsys = bs?.rows.length ?? Math.max(0, ...b.experiments.map((e) => e.rows.length))}
		<section class="sec board tone-{b.family.area}" id={i ? b.family.slug : 'ranking'}>
			<header class="sec-head">
				<p class="num mono">{String(i + 1).padStart(2, '0')}</p>
				<h2><span class="bcode mono">{b.family.code}</span>{b.family.title} <span class="muted">ranking</span></h2>
				<a class="text-link" href="/benchmarks/{b.family.slug}">Tasks, variants &amp; details <ArrowIcon aria-hidden="true" /></a>
			</header>
			{#if bs && rated}
				<Ranking rows={bs.rows} systems={bs.systems} views={false} winRate={false} label="{b.family.title} ranking" />
				{#if i === 0}<p class="note">Dot: rating. Line: 95% interval. Where lines overlap, the order is not settled yet.</p>{/if}
			{:else}
				<p class="unranked">
					Not ranked yet: {fmt(fv)} vote{fv === 1 ? '' : 's'} so far{nsys ? ` across ${nsys} system${nsys === 1 ? '' : 's'}` : ''}. The ranking appears once enough battles are judged.
					{#if !arena}
						{@const task = open.find((e) => e.familySlug === b.family.slug)}
						{#if task}<button class="text-link" onclick={() => begin(task.taskId)}>Judge a battle <ArrowIcon aria-hidden="true" /></button>{/if}
					{/if}
				</p>
			{/if}
		</section>
	{/each}

	<!-- The suite, as an index. -->
	<section class="sec">
		<header class="sec-head">
			<p class="num mono">{String(data.boards.length + 1).padStart(2, '0')}</p>
			<h2>Ten benchmarks <span class="muted">in four areas</span></h2>
			<a class="text-link" href="/benchmarks">All benchmarks <ArrowIcon aria-hidden="true" /></a>
		</header>
		<div class="index">
			{#each areas as area (area)}
				<div class="area tone-{area}">
					<p class="atitle">{AREA_LABEL[area]}</p>
					<ul>
						{#each data.families.filter((f) => f.area === area) as f (f.code)}
							<li>
								<a href="/benchmarks/{f.slug}" class:live={f.status === 'active'}>
									<span class="fcode mono">{f.code}</span>
									<span class="t">{f.title}</span>
									{#if f.status === 'active'}<span class="livetag mono">Live</span>{/if}
								</a>
							</li>
						{/each}
					</ul>
				</div>
			{/each}
		</div>
	</section>

	<!-- How a vote works. -->
	<section class="sec">
		<header class="sec-head">
			<p class="num mono">{String(data.boards.length + 2).padStart(2, '0')}</p>
			<h2>How a vote works</h2>
			<a class="text-link" href={PUBLIC_SPEC_URL + '/arena'} rel="external">Full method <ArrowIcon aria-hidden="true" /></a>
		</header>
		<ol class="steps">
			{#each steps as s, i (s.title)}
				<li>
					<span class="step mono">Step {i + 1}</span>
					<strong>{s.title}</strong>
					<span>{s.text}</span>
				</li>
			{/each}
		</ol>
		<p class="principles">
			{#each principles as p (p)}<span>{p}</span>{/each}
			<a href={PUBLIC_SPEC_URL + '/governance'} rel="external">Why Music Intelligence is independent</a>
		</p>
	</section>

	{#if !judge && !arena}
		<section class="join">
			<h2>Your ears are the benchmark.</h2>
			<div class="join-cta">
				<a class="btn btn-signal" href="/signup?next=%2Fbattle">Join the founding jury</a>
				{#if live}<button class="text-link" onclick={() => begin()}>or try a battle first <ArrowIcon aria-hidden="true" /></button>{/if}
			</div>
		</section>
	{/if}
</div>

<style>
	.page {
		padding-top: 56px;
	}
	.page.playing {
		padding-top: 20px;
	}
	.text-link {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		color: var(--signal-ink);
		font-size: 0.92rem;
		font-weight: 550;
		text-decoration: none;
		white-space: nowrap;
	}
	.text-link :global(svg) {
		width: 16px;
		height: 16px;
		transition: transform 0.15s;
	}
	.text-link:hover :global(svg) {
		transform: translateX(3px);
	}
	.muted {
		color: var(--muted);
	}

	/* ── Hero ─────────────────────────── */
	.hero {
		display: grid;
		grid-template-columns: minmax(0, 1.2fr) minmax(280px, 1fr);
		gap: 64px;
		align-items: center;
	}
	/* The side column: the leader and the open tasks, as plain ruled text. */
	.now {
		padding: 4px 0 4px 32px;
		border-left: 1px solid var(--line);
	}
	.tag {
		margin: 0 0 10px;
		font-size: 0.68rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.best-of {
		margin: 10px 0 0;
		font-size: 0.88rem;
		color: var(--muted);
	}
	.best-of a {
		color: var(--ink-2);
	}
	.leader {
		display: flex;
		align-items: center;
		gap: 14px;
		color: inherit;
		text-decoration: none;
	}
	.ln {
		flex: 1;
		min-width: 0;
		font-size: 1.6rem;
		font-weight: 700;
		letter-spacing: -0.03em;
		line-height: 1.1;
	}
	.leader:hover .ln {
		color: var(--signal-ink);
	}
	.lr {
		font-size: 1.6rem;
		font-weight: 600;
		color: var(--signal-ink);
	}
	.margin {
		margin: 10px 0 0;
		font-size: 0.9rem;
		color: var(--ink-2);
	}
	.trial {
		margin: 14px 0 0;
		color: var(--muted);
		font-size: 0.88rem;
	}
	.return {
		max-width: 1040px;
		margin: 0 auto 8px;
	}
	button.text-link {
		background: transparent;
		border: 0;
		padding: 0;
		cursor: pointer;
		font-family: inherit;
	}
	button.text-link:hover {
		text-decoration: underline;
	}
	.tasks {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.tasks button {
		display: grid;
		width: 100%;
		grid-template-columns: auto 1fr auto;
		align-items: center;
		gap: 12px;
		padding: 12px 0;
		background: transparent;
		border: 0;
		border-top: 1px solid var(--line);
		font: inherit;
		font-size: 1.05rem;
		font-weight: 600;
		letter-spacing: -0.02em;
		text-align: left;
		color: var(--ink);
		cursor: pointer;
	}
	.play {
		display: grid;
		place-items: center;
		width: 32px;
		height: 32px;
		border-radius: 50%;
		background: color-mix(in srgb, var(--signal) 9%, transparent);
		color: var(--signal-ink);
	}
	.play :global(svg) {
		width: 14px;
		height: 14px;
	}
	.tasks button:is(:hover, :focus-visible) {
		color: var(--signal-ink);
	}
	.tasks button:is(:hover, :focus-visible) .play {
		background: var(--signal);
		color: white;
	}
	.tv {
		font-size: 0.76rem;
		font-weight: 400;
		color: var(--muted);
	}
	@media (max-width: 960px) {
		.hero {
			grid-template-columns: 1fr;
			gap: 40px;
		}
		.now {
			padding-left: 0;
			border: 0;
		}
	}
	.kicker {
		display: flex;
		align-items: center;
		gap: 10px;
		margin: 0 0 18px;
		font-size: 0.72rem;
		letter-spacing: 0.12em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.pulse {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--ok);
		box-shadow: 0 0 0 0 color-mix(in srgb, var(--ok) 50%, transparent);
		animation: pulse 2s infinite;
	}
	@keyframes pulse {
		70% {
			box-shadow: 0 0 0 8px transparent;
		}
	}
	h1 {
		font-size: clamp(2.6rem, 5.4vw, 4.4rem);
		line-height: 0.98;
		letter-spacing: -0.045em;
		margin: 0 0 22px;
	}
	.hl {
		color: var(--signal);
	}
	.sub {
		max-width: 44ch;
		margin: 0;
		font-size: 1.08rem;
		color: var(--ink-2);
	}
	.actions {
		display: flex;
		align-items: center;
		gap: 22px;
		flex-wrap: wrap;
		margin-top: 30px;
	}
	.actions .btn {
		font-weight: 600;
		padding: 13px 20px;
	}
	.actions .btn :global(svg) {
		width: 18px;
		height: 18px;
	}

	@media (prefers-reduced-motion: reduce) {
		.pulse {
			animation: none;
		}
	}

	/* ── Numbers: one ruled line ─────────── */
	.stats {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		margin: 72px 0 0;
		border-top: 1px solid var(--rule);
		border-bottom: 1px solid var(--line);
	}
	.stats > div {
		padding: 18px 20px 20px;
		border-left: 1px solid var(--line);
	}
	.stats > div:first-child {
		border-left: 0;
		padding-left: 0;
	}
	.stats dd {
		margin: 0;
		font-size: clamp(1.8rem, 3vw, 2.4rem);
		font-weight: 650;
		letter-spacing: -0.04em;
		line-height: 1.1;
		font-variant-numeric: tabular-nums;
	}
	.stats dt {
		font-size: 0.85rem;
		color: var(--muted);
	}
	@media (max-width: 720px) {
		.stats {
			grid-template-columns: 1fr 1fr;
		}
		.stats > div:nth-child(odd) {
			border-left: 0;
			padding-left: 0;
		}
		.stats > div:nth-child(n + 3) {
			border-top: 1px solid var(--line);
		}
	}

	/* ── Sections ─────────────────────── */
	.sec {
		margin-top: 88px;
		scroll-margin-top: 80px;
	}
	.sec-head {
		display: grid;
		grid-template-columns: 48px 1fr auto;
		align-items: baseline;
		gap: 12px;
		margin-bottom: 22px;
	}
	.sec-head .num {
		margin: 0;
		font-size: 0.78rem;
		color: var(--signal);
	}
	h2 {
		margin: 0;
		font-size: clamp(1.4rem, 2.4vw, 1.8rem);
		letter-spacing: -0.035em;
	}
	@media (max-width: 720px) {
		.sec {
			margin-top: 64px;
		}
		.sec-head {
			grid-template-columns: 1fr;
			gap: 4px;
		}
	}

	.bcode {
		margin-right: 12px;
		font-size: 0.8rem;
		letter-spacing: 0.04em;
		color: var(--c, var(--muted));
		vertical-align: 0.3em;
	}
	/* The rankings follow each other closely: one subject, three boards. */
	.board + .board {
		margin-top: 72px;
	}
	.unranked {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 6px 18px;
		margin: 0;
		padding: 18px 0;
		border-top: 1px solid var(--line);
		border-bottom: 1px solid var(--line);
		color: var(--ink-2);
	}
	.note {
		margin: 12px 0 0;
		font-size: 0.82rem;
		color: var(--muted);
	}

	/* ── The benchmark index ──────────── */
	.index {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 32px;
	}
	.atitle {
		margin: 0 0 6px;
		padding-top: 12px;
		border-top: 2px solid var(--c);
		font-size: 0.82rem;
		font-weight: 650;
		color: var(--c);
	}
	.area ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.area li {
		border-bottom: 1px solid var(--line);
	}
	.area a {
		display: flex;
		align-items: baseline;
		gap: 10px;
		padding: 10px 0;
		font-size: 0.93rem;
		color: var(--ink-2);
		text-decoration: none;
		transition: color 0.12s, padding 0.15s;
	}
	.area a:hover {
		color: var(--ink);
		padding-left: 4px;
	}
	.area a.live {
		color: var(--ink);
		font-weight: 600;
	}
	.fcode {
		width: 22px;
		font-size: 0.7rem;
		color: var(--muted);
		flex-shrink: 0;
	}
	.livetag {
		margin-left: auto;
		font-size: 0.66rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--ok);
	}
	@media (max-width: 960px) {
		.index {
			grid-template-columns: 1fr 1fr;
		}
	}
	@media (max-width: 520px) {
		.index {
			grid-template-columns: 1fr;
		}
	}

	/* ── Steps ────────────────────────── */
	.steps {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		border-top: 1px solid var(--rule);
	}
	.steps li {
		display: grid;
		align-content: start;
		gap: 6px;
		padding: 18px 28px 22px 0;
	}
	.steps li + li {
		padding-left: 28px;
		border-left: 1px solid var(--line);
	}
	.step {
		font-size: 0.7rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--signal);
	}
	.steps strong {
		font-size: 1.15rem;
		font-weight: 650;
		letter-spacing: -0.02em;
	}
	.steps li > span:last-child {
		color: var(--ink-2);
		font-size: 0.93rem;
	}
	.principles {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px 22px;
		margin: 8px 0 0;
		padding-top: 16px;
		border-top: 1px solid var(--line);
		font-size: 0.88rem;
		color: var(--muted);
	}
	.principles span::before {
		content: '✓';
		margin-right: 7px;
		color: var(--ok);
	}
	.principles a {
		margin-left: auto;
		color: var(--ink-2);
	}
	@media (max-width: 760px) {
		.steps {
			grid-template-columns: 1fr;
		}
		.steps li,
		.steps li + li {
			padding: 16px 0;
			border-left: 0;
		}
		.steps li + li {
			border-top: 1px solid var(--line);
		}
	}

	/* ── Join ─────────────────────────── */
	.join {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 24px;
		flex-wrap: wrap;
		margin-top: 96px;
		padding-top: 28px;
		border-top: 1px solid var(--rule);
	}
	.join h2 {
		font-size: clamp(1.6rem, 3.2vw, 2.4rem);
		letter-spacing: -0.04em;
	}
	.join-cta {
		display: flex;
		align-items: center;
		gap: 18px;
		flex-wrap: wrap;
	}
	.join .btn {
		font-weight: 600;
	}
</style>
