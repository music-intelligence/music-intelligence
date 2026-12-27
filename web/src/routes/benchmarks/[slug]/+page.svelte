<script lang="ts">
	import ListenLink from '#lib/components/ListenLink.svelte';
	import { listeningChoices } from '#lib/listening.ts';
	import Seo from '#lib/components/Seo.svelte';
	import { page } from '$app/state';
	import Ago from '#lib/components/Ago.svelte';
	import { PUBLIC_SPEC_URL } from '$app/env/public';
	import { AREA_LABEL, isDay, type LeaderboardRow } from '#lib/api.ts';
	import ProgressChart from '#lib/components/ProgressChart.svelte';
	import Ranking from '#lib/components/Ranking.svelte';
	import RatingHistory from '#lib/components/RatingHistory.svelte';
	import { Tabs } from '@ark-ui/svelte/tabs';
	import ReferenceTable from '#lib/components/ReferenceTable.svelte';
	import ShareBoard from '#lib/components/ShareBoard.svelte';
	import SourceLinks from '#lib/components/SourceLinks.svelte';

	let { data } = $props();
	const f = $derived(data.family);
	/** Experiments rated from votes; reference-scored ones (U1: answers checked against a key) are shown apart. */
	const experiments = $derived(data.experiments.filter((e) => e.kind !== 'reference'));
	const referenceExps = $derived(data.experiments.filter((e) => e.kind === 'reference'));
	const referenceBoards = $derived(data.lb.reference ?? []);
	/** A reference-scored pilot with results: shown even while the family is in preparation. */
	const scoredPilot = $derived(referenceBoards.some((r) => r.rows.length > 0));
	const board = $derived(data.lb.board);
	/** AI judges' ranking: same method, their votes only, never pooled with people's. */
	const aiBoard = $derived(data.lb.aiBoard?.votesRated ? data.lb.aiBoard : null);
	const systems = $derived(board?.systems ?? {});
	const specUrl = $derived(`${PUBLIC_SPEC_URL}/${f.spec}`);
	const live = $derived(experiments.some((e) => e.status === 'active'));
	/** Votes across its tasks; a live benchmark under NEW_BELOW of them is new, and says so. */
	const votes = $derived(experiments.reduce((n, e) => n + e.votes, 0));
	/** Takes that can be heard in its battles, over all its tasks. */
	const takes = $derived(experiments.reduce((n, e) => n + e.outputs, 0));
	const NEW_BELOW = 500;
	const isNew = $derived(f.status === 'active' && votes < NEW_BELOW);

	const unrated = (system: string): LeaderboardRow => ({ system, rating: null, rank: null, battles: 0, wins: 0, losses: 0, ties: 0, both_bad: 0 });
	/** Rated systems first (the API's order), then every other system entered, so no model is missing. */
	const withAll = (rows: LeaderboardRow[], entered: string[]) => {
		const seen = new Set(rows.map((r) => r.system));
		return [...rows, ...entered.filter((s) => !seen.has(s)).map(unrated)];
	};
	const allSystems = $derived([...new Set(experiments.flatMap((e) => e.systems))]);
	const overall = $derived(withAll(board?.rows ?? [], allSystems));
	const rowsOf = (id: string, entered: string[]) => withAll(data.lb.experiments.find((x) => x.experiment.id === id)?.rows ?? [], entered);
	const ratedCount = (rows: LeaderboardRow[]) => rows.filter((r) => r.rating != null).length;

	const ld = $derived([
		{
			'@context': 'https://schema.org',
			'@type': 'Dataset',
			name: `Music Intelligence ${f.title} benchmark`,
			description: f.summary,
			url: page.url.origin + page.url.pathname,
			license: 'https://creativecommons.org/licenses/by/4.0/',
			isAccessibleForFree: true,
			creator: { '@type': 'Organization', name: 'Music Intelligence', url: page.url.origin + '/' },
			keywords: ['music AI', 'benchmark', 'leaderboard', 'blind listening test', f.title],
			...(board ? { dateModified: board.computedAt } : {})
		},
		{
			'@context': 'https://schema.org',
			'@type': 'BreadcrumbList',
			itemListElement: [
				{ '@type': 'ListItem', position: 1, name: 'Benchmarks', item: page.url.origin + '/benchmarks' },
				{ '@type': 'ListItem', position: 2, name: f.title, item: page.url.origin + page.url.pathname }
			]
		}
	]);

	const ratedOverall = $derived(ratedCount(overall));
	const progress = $derived(!!board?.rows.some((r) => r.rating != null && isDay(systems[r.system]?.released)));
	const scoredBoards = $derived(referenceBoards.filter((r) => r.rows.length));
	/** By task only says something new when there is more than one task. */
	const byTask = $derived(experiments.length > 1);
	const status = $derived(f.status === 'active' ? 'live' : live || scoredPilot ? 'pilot' : 'preparation');
	/** The task shown first: the one with the most votes. */
	let task = $state('');
	$effect(() => {
		if (!experiments.some((e) => e.id === task)) task = [...experiments].sort((a, b) => b.votes - a.votes)[0]?.id ?? '';
	});

	/** Enough boards over time to draw a history: at least two moments with a ranking. */
	const hasHistory = $derived((data.history?.points.filter((p) => p.rows.length >= 2).length ?? 0) >= 2);

	// The section bar: what this page holds, in order; the one in view is marked.
	const sections = $derived(
		(
			[
				['ranking', f.status === 'active' ? 'Ranking' : 'Pilot results', live && !!overall.length],
				['tasks', 'By task', live && byTask],
				['progress', 'Progress', live && progress],
				['history', 'History', live && hasHistory],
				['ai-judges', 'AI judges', live && !!aiBoard],
				['scored', 'Scored pilot', scoredBoards.length > 0],
				['method', 'How it works', true]
			] as [string, string, boolean][]
		).filter(([, , on]) => on)
	);
	let active = $state('');
	$effect(() => {
		const ids = sections.map(([id]) => id);
		const onScroll = () => {
			let cur = ids[0] ?? '';
			for (const id of ids) {
				const el = document.getElementById(id);
				if (el && el.getBoundingClientRect().top < 160) cur = id;
			}
			// At the very bottom the last section counts, however short it is.
			if (innerHeight + scrollY >= document.body.scrollHeight - 4) cur = ids.at(-1) ?? cur;
			active = cur;
		};
		onScroll();
		addEventListener('scroll', onScroll, { passive: true });
		return () => removeEventListener('scroll', onScroll);
	});
</script>

<Seo title="{f.title} benchmark ({f.code})" image="/og/benchmarks/{f.slug}.png" imageAlt="{f.title} leaderboard on Music Intelligence" description="{f.summary} {f.status === 'active' ? 'Live rankings with a 95% interval on every rating.' : `In preparation: ${f.phase}.`}" jsonld={ld} />

<div class="wrap page tone-{f.area}" class:has-toc={sections.length > 1}>
	<header class="head">
		<div class="intro">
			<div class="words">
				<p class="kicker mono"><span class="code">{f.code}</span><span>{AREA_LABEL[f.area]}</span><span>{f.phase}</span></p>
				<div class="title-row">
					<h1>{f.title}</h1>
					<span class="state mono {status}">{status === 'live' ? 'Live' : status === 'pilot' ? 'Pilot' : 'In preparation'}</span>
				</div>
				<p class="lede">{f.summary}</p>
				{#if live}
					<div class="actions">
						<ListenLink choices={listeningChoices(experiments)} label="Listen & vote" />
						{#if board && f.status === 'active' && ratedOverall >= 2}
							<ShareBoard
								slug={f.slug}
								input={{ code: f.code, title: f.title, area: f.area, url: page.url.origin + page.url.pathname, votesRated: board.votesRated, computedAt: board.computedAt, rows: board.rows, systems }}
							/>
						{/if}
					</div>
				{/if}
			</div>
			<img class="art" src="/illustrations/{f.slug}.webp" width="960" height="384" alt="" />
		</div>

		{#if live}
			{#if board?.votesRated}<dl class="facts">
				<div><dd>{board.votesRated.toLocaleString('en')}</dd><dt>votes rated</dt></div>
				<div><dd>{ratedOverall}</dd><dt>models rated</dt></div>
				<div><dd>{takes.toLocaleString('en')}</dd><dt>{takes === 1 ? 'take' : 'takes'}</dt></div>
				<div><dd>{experiments.length}</dd><dt>{experiments.length === 1 ? 'task' : 'tasks'}</dt></div>
				<div><dd><Ago at={board.computedAt} /></dd><dt>updated</dt></div>
			</dl>{:else if !isNew}<p class="muted first">No votes rated yet: yours can be among the first.</p>{/if}
		{/if}
	</header>

	{#if isNew}
		<p class="newbar">
			<span class="nb-k mono">New benchmark</span>
			<span>{votes.toLocaleString('en')} vote{votes === 1 ? '' : 's'} so far, so the order can still move a lot. Every vote counts.</span>
		</p>
	{/if}

	{#if f.status !== 'active'}
		<div class="notice prep">
			{#if live}
				<p><strong>A pilot is collecting votes.</strong> This benchmark is planned for {f.phase}; its first pilot task is open. Few votes so far, so read the results as early signs.</p>
			{:else if scoredPilot}
				<p><strong>A pilot is being scored.</strong> Questions with known answers, scored automatically with no listeners. A small set and a few systems: early signs, not the benchmark's ranking.</p>
			{:else}
				<p><strong>In preparation.</strong> Its tasks and scoring are specified, but it is not collecting results yet; it is planned for {f.phase}.</p>
			{/if}
			<p class="links"><a href={specUrl}>Read the specification →</a>{#if !live}<a href="/benchmarks/music-generation">Vote in music generation →</a>{/if}</p>
		</div>
	{/if}

	{#if sections.length > 1}
		<nav class="toc" aria-label="On this page">
			{#each sections as [id, title] (id)}<a href="#{id}" class:on={active === id}>{title}</a>{/each}
		</nav>
	{/if}

	{#if live}
		{#if overall.length}
			<section id="ranking" class="sec">
				<Ranking rows={overall} {systems} label="{f.title} ranking">
					{#snippet head()}
						<div class="sec-head flush">
							<h2>{f.status === 'active' ? 'Ranking' : 'Pilot results'}</h2>
							<p>Pooled over {experiments.length === 1 ? 'its task' : `all ${experiments.length} tasks`}, each counting equally.</p>
						</div>
					{/snippet}
				</Ranking>
				<p class="note">Dot: rating. Line: 95% interval. Where lines overlap, the order is not settled yet.</p>
			</section>
		{:else}
			<p class="muted empty">No task is collecting votes yet. The first one opens soon.</p>
		{/if}

		{#if byTask}
			<section id="tasks" class="sec">
				<div class="sec-head">
					<h2>By task</h2>
					<p>Each task's own ranking, from its votes alone.</p>
				</div>
				<Tabs.Root value={task} onValueChange={(d) => (task = d.value)} class="task-tabs">
					<Tabs.List class="task-list" aria-label="Task">
						{#each experiments as e (e.id)}
							<Tabs.Trigger value={e.id}>{e.task} <span class="mono tcount">{e.votes}</span></Tabs.Trigger>
						{/each}
						<Tabs.Indicator />
					</Tabs.List>
					{#each experiments as e (e.id)}
						{@const rows = rowsOf(e.id, e.systems)}
						<Tabs.Content value={e.id}>
							<div class="task-meta">
								<p class="mono muted">
									{e.status === 'active' ? 'Collecting votes' : e.status} · {e.systems.length} systems · {e.outputs} takes · {e.votes} votes
								</p>
								<SourceLinks small source={{ json: `/experiments/${e.id}/leaderboard`, file: `benchmark/experiments/${e.id}.yaml` }} />
							</div>
							{#if e.question}<p class="question">“{e.question}”</p>{/if}
							<Ranking {rows} {systems} views={false} label="{e.task} ranking" />
							{#if ratedCount(rows) < 2}<p class="note">Not enough votes for ratings in this task yet.</p>{/if}
						</Tabs.Content>
					{/each}
				</Tabs.Root>
			</section>
		{/if}

		{#if progress}
			<section id="progress" class="sec">
				<div class="sec-head">
					<h2>Progress over time</h2>
					<p>Each rated model at its release date; dashed lines follow the best open and closed ratings so far.</p>
				</div>
				<ProgressChart rows={overall} {systems} />
			</section>
		{/if}

		{#if hasHistory && data.history}
			<section id="history" class="sec">
				<div class="sec-head">
					<h2>Rating history</h2>
					<p>How the ranking moved as the votes came in. Pick a system to follow it.</p>
				</div>
				<RatingHistory history={data.history} />
			</section>
		{/if}

		{#if aiBoard}
			<section id="ai-judges" class="sec">
				<div class="sec-head">
					<h2>AI judges</h2>
					<p>The same battles judged by models that listen through an agent. A separate ranking: it never counts toward people's.</p>
				</div>
				{#if data.lb.judges.length}
					<p class="judges">
						{#each data.lb.judges as j (j.username)}
							<a href="/u/{j.username}" title={j.note || undefined}>@{j.username} <span class="mono">{j.votes}</span></a>
						{/each}
					</p>
				{/if}
				<Ranking rows={withAll(aiBoard.rows, allSystems)} systems={{ ...systems, ...aiBoard.systems }} views={false} label="AI judges ranking" />
			</section>
		{/if}
	{/if}

	{#if scoredBoards.length}
		<section id="scored" class="sec">
			{#each scoredBoards as rb (rb.experiment)}
				{@const e = referenceExps.find((x) => x.id === rb.experiment)}
				<div class="sec-head">
					<h2>{e?.task ?? 'Pilot results'}</h2>
					<p>
						The same musical question asked as note events, as audio, and as audio with a fixed analysis toolkit. Accuracy against an answer key, not ratings from votes.
						{#if rb.computedAt}Scored <Ago at={rb.computedAt} />.{/if}
					</p>
				</div>
				<ReferenceTable board={rb} />
			{/each}
		</section>
	{/if}

	<section id="method" class="sec method">
		<div class="sec-head">
			<h2>How it works</h2>
		</div>
		<div class="cols">
			{#if experiments.length || !scoredBoards.length}<div>
				<h3>Scoring</h3>
				<p>
					Bradley-Terry ratings on an Elo-like scale centred at 1000; ties and "both bad" count as half a win each. Intervals and rank ranges come from bootstrapping the
					votes.
				</p>
				{#if board}<p class="mono muted spec">{board.method}</p>{/if}
				<p class="links">
					<a href={PUBLIC_SPEC_URL + '/evaluation#statistics'}>Statistics →</a>
					<a href={specUrl}>{f.title} in the specification →</a>
				</p>
			</div>{/if}
			{#if f.tracks.length}
				<div>
					<h3>Task tracks</h3>
					<ul class="tracks">
						{#each f.tracks as t (t)}<li>{t}</li>{/each}
					</ul>
				</div>
			{/if}
		</div>
	</section>
</div>

<style>
	.page {
		padding-top: 44px;
		padding-bottom: 40px;
	}
	.page.has-toc {
		--ranking-top: 104px;
	}
	.head {
		container-type: inline-size;
	}
	/* Words on the left with the one action under them; the illustration takes the right half. */
	.intro {
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(0, 0.95fr);
		align-items: center;
		gap: 12px 48px;
	}
	/* Inside its column, with room on every side: never touching the top bar or the page edge. */
	.art {
		width: 100%;
		max-width: 620px;
		height: auto;
		padding: 12px 16px;
		justify-self: center;
	}
	@container (max-width: 640px) {
		.intro {
			grid-template-columns: minmax(0, 1fr);
			gap: 20px;
		}
		.art {
			grid-row: 1;
			width: min(86%, 380px);
			margin: -16px auto 0;
		}
	}
	.kicker {
		display: flex;
		gap: 0 10px;
		flex-wrap: wrap;
		margin: 0 0 14px;
		font-size: 0.72rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.kicker span + span::before {
		content: '·';
		margin-right: 10px;
	}
	.kicker .code {
		font-size: inherit;
		font-weight: 700;
	}
	.title-row {
		display: flex;
		align-items: baseline;
		gap: 8px 16px;
		flex-wrap: wrap;
	}
	.title-row h1 {
		margin: 0;
	}
	.state {
		font-size: 0.72rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.state.live {
		color: var(--ok);
	}
	.state.live::before {
		content: '● ';
	}
	.state.pilot {
		color: var(--c);
	}
	.head .lede {
		margin: 12px 0 0;
	}
	/* The figures on a ruled line of their own under the hero. */
	.facts {
		display: flex;
		gap: 12px 48px;
		flex-wrap: wrap;
		margin: 30px 0 0;
		padding-top: 20px;
		border-top: 1px solid var(--line);
	}
	.facts div {
		display: grid;
		gap: 2px;
	}
	.facts dd {
		margin: 0;
		font-size: 1.5rem;
		font-weight: 650;
		letter-spacing: -0.02em;
		font-variant-numeric: tabular-nums;
	}
	.facts dd :global(*) {
		text-decoration: none;
		color: inherit;
	}
	.facts dt {
		font-size: 0.8rem;
		color: var(--muted);
	}
	.actions {
		display: flex;
		align-items: center;
		gap: 8px 18px;
		flex-wrap: wrap;
		margin-top: 26px;
	}
	/* A plain information line for a benchmark that opened recently. */
	.newbar {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 4px 16px;
		margin: 28px 0 0;
		padding: 12px 0 12px 14px;
		border-left: 2px solid var(--c, var(--signal));
		color: var(--ink-2);
		font-size: 0.92rem;
	}
	.nb-k {
		font-size: 0.7rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--c, var(--signal));
	}
	.prep {
		margin-top: 28px;
		max-width: 72ch;
	}
	.prep p {
		margin: 0;
	}
	.links {
		display: flex;
		gap: 4px 18px;
		flex-wrap: wrap;
		margin-top: 8px !important;
		font-size: 0.9rem;
	}

	/* Section bar: underline tabs that stay under the top bar. */
	.toc {
		position: sticky;
		top: 60px;
		z-index: 4;
		display: flex;
		gap: 24px;
		overflow-x: auto;
		scrollbar-width: none;
		margin-top: 36px;
		border-bottom: 1px solid var(--line);
		background: var(--bg);
		font-size: 0.9rem;
	}
	.toc a {
		flex: none;
		padding: 12px 0 11px;
		color: var(--muted);
		text-decoration: none;
		box-shadow: inset 0 -2px 0 transparent;
		transition: color 0.12s, box-shadow 0.15s;
	}
	.toc a:hover {
		color: var(--ink);
	}
	.toc a.on {
		color: var(--ink);
		font-weight: 600;
		box-shadow: inset 0 -2px 0 var(--c);
	}

	.sec {
		margin-top: 56px;
		scroll-margin-top: 112px;
	}
	.sec-head {
		margin-bottom: 18px;
	}
	.sec-head.flush {
		margin-bottom: 0;
	}
	.sec-head h2 {
		margin: 0;
	}
	.sec-head p {
		max-width: 72ch;
		margin: 4px 0 0;
		color: var(--muted);
	}
	.note {
		margin: 12px 0 0;
		font-size: 0.82rem;
		color: var(--muted);
	}
	.empty {
		margin-top: 40px;
	}
	.first {
		margin: 30px 0 0;
	}
	.muted {
		color: var(--muted);
	}

	/* Tasks: one at a time, picked from a row of tabs. */
	:global(.task-list) {
		position: relative;
		display: flex;
		gap: 22px;
		overflow-x: auto;
		scrollbar-width: none;
		border-bottom: 1px solid var(--line);
	}
	:global(.task-list [data-part='trigger']) {
		flex: none;
		padding: 10px 0;
		border: 0;
		background: none;
		color: var(--muted);
		font: inherit;
		font-size: 0.95rem;
		cursor: pointer;
	}
	:global(.task-list [data-part='trigger']:hover),
	:global(.task-list [data-part='trigger'][data-selected]) {
		color: var(--ink);
	}
	:global(.task-list [data-part='trigger'][data-selected]) {
		font-weight: 600;
	}
	:global(.task-list [data-part='indicator']) {
		bottom: -1px;
		left: var(--left);
		width: var(--width);
		height: 2px;
		background: var(--c);
		transition: left 0.2s, width 0.2s;
	}
	.tcount {
		margin-left: 4px;
		font-size: 0.72rem;
		color: var(--muted);
		font-weight: 400;
	}
	.task-meta {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		flex-wrap: wrap;
		margin: 16px 0 6px;
	}
	.task-meta p {
		margin: 0;
		font-size: 0.8rem;
	}
	.question {
		max-width: 72ch;
		margin: 0 0 18px;
		color: var(--ink-2);
	}

	.judges {
		display: flex;
		flex-wrap: wrap;
		gap: 6px 18px;
		margin: 0 0 16px;
		font-size: 0.9rem;
	}
	.judges a {
		color: var(--ink-2);
		text-decoration: none;
	}
	.judges a:hover {
		color: var(--ink);
	}
	.judges .mono {
		color: var(--muted);
		font-size: 0.78rem;
	}

	.method .cols {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
		gap: 24px 48px;
		padding-top: 16px;
		border-top: 1px solid var(--rule);
	}
	.method h3 {
		margin: 0 0 8px;
		font-size: 0.95rem;
	}
	.method p {
		margin: 0;
		color: var(--ink-2);
		font-size: 0.92rem;
	}
	.method .spec {
		margin-top: 8px;
		font-size: 0.74rem;
		color: var(--muted);
	}
	.tracks {
		margin: 0;
		padding: 0;
		list-style: none;
		font-size: 0.92rem;
		color: var(--ink-2);
	}
	.tracks li {
		padding: 6px 0;
		border-bottom: 1px solid var(--line);
	}
	@media (max-width: 720px) {
		.facts {
			gap: 24px;
		}
	}
</style>
