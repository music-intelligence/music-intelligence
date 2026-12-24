<script lang="ts">
	import { untrack } from 'svelte';
	import Seo from '#lib/components/Seo.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import { Accordion } from '@ark-ui/svelte/accordion';
	import { PUBLIC_SPEC_URL } from '$app/env/public';
	import type { DataOutcomes, DataReport } from '#lib/api.ts';

	let { data } = $props();
	const rep = $derived(data.report);
	const t = $derived(rep.totals);

	/** People's votes and AI judges' votes are never pooled: one or the other is shown. */
	let judges = $state<'people' | 'ai'>('people');
	const hasAI = $derived(t.aiVotes > 0);

	const n = (x: number) => x.toLocaleString('en');
	const pct = (a: number, b: number) => (b ? `${Math.round((a / b) * 100)}%` : '–');
	const secs = (s: number) => (s ? `${Math.round(s)} s` : '–');
	const langName = (() => {
		const names = typeof Intl !== 'undefined' && 'DisplayNames' in Intl ? new Intl.DisplayNames(['en'], { type: 'language' }) : null;
		return (code: string) => {
			try {
				return names?.of(code) ?? code;
			} catch {
				return code;
			}
		};
	})();
	const sliceLabel = (kind: string, value: string) => (kind === 'language' ? langName(value) : value.replace(/-/g, ' '));
	const KIND: Record<string, string> = { language: 'Language', prompt_style: 'Prompt style' };

	type Experiment = DataReport['experiments'][number];
	const votesOf = (e: Experiment) => (judges === 'ai' ? e.aiVotes : e.votes);
	const outcomes = (s: Experiment['systems'][number]): DataOutcomes => (judges === 'ai' ? s.ai : s.people);
	/** Most votes first; experiments without any are only named, below the list. */
	const voted = $derived(rep.experiments.filter((e) => votesOf(e) > 0).sort((a, b) => votesOf(b) - votesOf(a)));
	const waiting = $derived(rep.experiments.filter((e) => votesOf(e) === 0));
	// The busiest experiment starts open.
	let open = $state(untrack(() => voted.slice(0, 1).map((e) => e.id)));

	// Votes per week: people and AI judges stacked, each with its own colour and legend.
	const maxWeek = $derived(Math.max(1, ...rep.weeks.map((w) => w.votes + (hasAI ? w.aiVotes : 0))));
	const weekLabel = (w: string) => new Date(w + 'T00:00:00Z').toLocaleDateString('en', { day: 'numeric', month: 'short', timeZone: 'UTC' });

	// The database dump and the torrent, once the server has made them.
	const dump = $derived(data.files.dump);
	const torrent = $derived(data.files.torrent);
	const size = (b: number) => (b >= 1e9 ? `${(b / 1e9).toFixed(1)} GB` : b >= 1e6 ? `${(b / 1e6).toFixed(1)} MB` : `${Math.max(1, Math.round(b / 1e3))} KB`);
	const day = (iso: string) => new Date(iso).toLocaleDateString('en-GB', { day: 'numeric', month: 'long', timeZone: 'UTC' });

	const updated = $derived(new Date(rep.updated).toLocaleString('en', { dateStyle: 'medium', timeStyle: 'short' }));
</script>

<Seo title="Open data" description="Aggregated results of Music Intelligence: votes, systems and slices, free to reuse under CC BY 4.0." />

<div class="wrap d-page">
	<header class="d-hero">
		<div>
			<p class="d-kicker"><span>Open data</span><a href="https://creativecommons.org/licenses/by/4.0/" rel="external noopener">{rep.licence}</a><span>Updated {updated}</span></p>
			<h1 class="oh1">The benchmark in numbers</h1>
			<p class="d-desc">
				Vote counts, takes and rankings from the benchmark. The data is free to reuse under
				<a href="https://creativecommons.org/licenses/by/4.0/" rel="external noopener">CC BY 4.0</a>: please credit “Music Intelligence”. The numbers here are raw counts; for
				rankings, see the <a href="/benchmarks">benchmarks</a>.
			</p>
		</div>
		<div class="d-verdict">
			<span class="d-v-k">Votes by people</span>
			<span class="d-v-n">{n(t.votes)}</span>
			<span class="d-v-place">from <b>{n(t.judges)}</b> judges</span>
			{#if hasAI}<span class="d-v-sub">and {n(t.aiVotes)} by {n(t.aiJudges)} AI {t.aiJudges === 1 ? 'judge' : 'judges'}, kept apart</span>{/if}
		</div>
	</header>

	<dl class="d-sheet totals">
		<div><dt>Takes</dt><dd>{n(t.takes)}</dd></div>
		<div><dt>Briefs</dt><dd>{n(t.briefs)}</dd></div>
		<div><dt>Systems</dt><dd>{n(t.systems)}</dd></div>
		<div><dt>Experiments</dt><dd>{n(t.experiments)}</dd></div>
	</dl>

	<section class="d-sec" id="downloads">
		<header class="d-head"><p class="n">01</p><h2>Download</h2></header>
		{#if torrent || dump}
			<div class="files">
				{#if torrent}
					<article class="file">
						<h3>Every take</h3>
						<p class="size">{size(torrent.bytes)} <span>{n(torrent.takes)} takes, {day(torrent.at)}</span></p>
						<p class="what">The original audio as each system delivered it, with the public database inside.</p>
						<div class="get">
							<a class="btn btn-primary" href="/api/1/data/takes.torrent" download>Torrent file</a>
							<a class="btn" href={torrent.magnet}>Magnet link</a>
							<a class="d-link" href="/api/1/data/takes.rss">Feed</a>
						</div>
						<p class="fine">Each system’s own terms apply to its audio; the README inside lists them. When a new torrent comes out, add it over the same folder to get only the new takes.</p>
					</article>
				{/if}
				{#if dump}
					<article class="file">
						<h3>The public database</h3>
						<p class="size">{size(dump.sqlite.bytes)} <span>made daily, {day(dump.at)}</span></p>
						<p class="what">Briefs, systems, takes, rankings, the directory and news.</p>
						<div class="get">
							<a class="btn btn-primary" href="/api/1/data/music-intelligence.sqlite.gz" download>SQLite</a>
							<a class="btn" href="/api/1/data/music-intelligence.csv.zip" download>CSV files</a>
						</div>
						<p class="fine">
							Without accounts or individual votes. Those will be released per experiment, anonymised: see the
							<a href="{PUBLIC_SPEC_URL}/governance#open-data">open data policy</a>.
						</p>
					</article>
				{/if}
			</div>
		{/if}
		<div class="small-files">
			<div>
				<h4>Just the numbers</h4>
				<ul>
					<li><a href="/api/1/data/systems.csv" download>Results by system</a> <span>CSV</span></li>
					<li><a href="/api/1/data/weeks.csv" download>Votes per week</a> <span>CSV</span></li>
				</ul>
			</div>
			<div>
				<h4>API</h4>
				<ul>
					<li><a href="/api/1/data">This page</a> <span>JSON</span></li>
					<li><a href="/api/1/leaderboards">Every ranking</a> <span>JSON</span></li>
				</ul>
				<p class="fine">At <code>https://api.musicintelligence.xyz/1/</code>. No key needed to read.</p>
			</div>
		</div>
	</section>

	{#if rep.weeks.length}
		<section class="d-sec" id="weeks">
			<header class="d-head"><p class="n">02</p><h2>Votes per week</h2></header>
			{#if hasAI}
				<div class="legend">
					<span><i class="sw people"></i>People</span>
					<span><i class="sw ai"></i>AI judges</span>
				</div>
			{/if}
			<div class="chart" role="img" aria-label="Votes per week: {rep.weeks.map((w) => `${weekLabel(w.week)} ${w.votes}`).join(', ')}">
				{#each rep.weeks as w (w.week)}
					<div class="col" title="Week of {weekLabel(w.week)}: {w.votes} by people{hasAI ? `, ${w.aiVotes} by AI judges` : ''}">
						<span class="v mono">{w.votes + (hasAI ? w.aiVotes : 0)}</span>
						<div class="bars">
							{#if hasAI && w.aiVotes}<span class="bar ai" style:height="{(w.aiVotes / maxWeek) * 100}%"></span>{/if}
							<span class="bar people" style:height="{(w.votes / maxWeek) * 100}%"></span>
						</div>
						<span class="x mono">{weekLabel(w.week)}</span>
					</div>
				{/each}
			</div>
		</section>
	{/if}

	<section class="d-sec" id="experiments">
		<div class="d-head exp-head">
			<p class="n">{rep.weeks.length ? '03' : '02'}</p>
			<h2>Results by experiment</h2>
			{#if hasAI}
				<Select
					label="Judges"
					value={judges}
					options={[
						{ value: 'people', label: 'People' },
						{ value: 'ai', label: 'AI judges' }
					]}
					onchange={(v) => (judges = v as 'people' | 'ai')}
				/>
			{/if}
		</div>

		<Accordion.Root multiple value={open} onValueChange={(d) => (open = d.value)}>
			{#each voted as e (e.id)}
				{@const systems = e.systems.filter((s) => outcomes(s).votes > 0).sort((a, b) => outcomes(b).votes - outcomes(a).votes)}
				{@const idle = e.systems.filter((s) => outcomes(s).votes === 0)}
				{@const slices = judges === 'people' ? e.slices.filter((sl) => sl.shown && sl.data) : []}
				{@const has = (f: (o: DataOutcomes) => number) => systems.some((s) => f(outcomes(s)) > 0)}
				{@const ties = has((o) => o.ties)}
				{@const bad = has((o) => o.bothBad)}
				{@const follows = systems.filter((s) => outcomes(s).followsOf > 0).length * 2 > systems.length}
				{@const broken = has((o) => o.unlistenable)}
				{@const heard = has((o) => o.listenS)}
				<Accordion.Item value={e.id} class="exp">
					<h3>
						<Accordion.ItemTrigger class="exp-row">
							<svg class="chev" viewBox="0 0 16 16" width="12" height="12" aria-hidden="true"><path d="m6 3.5 4.5 4.5L6 12.5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg>
							<span class="name">{e.task}</span>
							<span class="fact"><b>{n(votesOf(e))}</b> {votesOf(e) === 1 ? 'vote' : 'votes'}</span>
							<span class="fact"><b>{n(e.takes)}</b> takes</span>
							<span class="fact"><b>{systems.length}</b> {systems.length === 1 ? 'system' : 'systems'}</span>
						</Accordion.ItemTrigger>
					</h3>
					<Accordion.ItemContent class="exp-body">
						<div class="table-wrap">
							<table>
								<thead>
									<tr>
										<th>System</th>
										<th class="num"><Tip text="Battles won ÷ battles. Raw, not a rating: opponents differ."><span>Win rate</span></Tip></th>
										<th class="num">Battles</th>
										<th class="num">Won</th>
										<th class="num">Lost</th>
										{#if ties}<th class="num">Tie</th>{/if}
										{#if bad}<th class="num">Both bad</th>{/if}
										{#if follows}<th class="num"><Tip text="How often judges said its song follows the request more closely, of the votes that answered"><span>Follows</span></Tip></th>{/if}
										{#if broken}<th class="num"><Tip text="How often a judge marked its song unlistenable (noise, broken audio, garbled singing)"><span>Unlistenable</span></Tip></th>{/if}
										{#if heard}<th class="num"><Tip text="Mean time judges listened to its song before voting"><span>Listened</span></Tip></th>{/if}
									</tr>
								</thead>
								<tbody>
									{#each systems as s (s.id)}
										{@const o = outcomes(s)}
										<tr>
											<td><a href={s.model ? `/models/${s.model}` : `/systems/${s.id}`}>{s.name}</a></td>
											<td class="num mono"><strong>{pct(o.won ?? 0, o.votes)}</strong></td>
											<td class="num">{o.votes}</td>
											<td class="num">{o.won ?? 0}</td>
											<td class="num">{o.lost ?? 0}</td>
											{#if ties}<td class="num" class:nil={!o.ties}>{o.ties}</td>{/if}
											{#if bad}<td class="num" class:nil={!o.bothBad}>{o.bothBad}</td>{/if}
											{#if follows}<td class="num mono">{pct(o.followsWon, o.followsOf)}</td>{/if}
											{#if broken}<td class="num mono" class:nil={!o.unlistenable}>{pct(o.unlistenable, o.votes)}</td>{/if}
											{#if heard}<td class="num mono">{secs(o.listenS)}</td>{/if}
										</tr>
									{/each}
								</tbody>
							</table>
						</div>
						{#if idle.length}<p class="d-note">No votes yet: {idle.map((s) => s.name).join(', ')}.</p>{/if}

						{#if slices.length}
							<h4>How votes went, by brief</h4>
							<div class="table-wrap">
								<table>
									<thead>
										<tr>
											<th>Briefs</th>
											<th class="num">Votes</th>
											<th class="num"><Tip text="One song chosen over the other"><span>Decided</span></Tip></th>
											<th class="num">Tie</th>
											<th class="num">Both bad</th>
											<th class="num"><Tip text="Votes where a song was marked unlistenable"><span>Unlistenable</span></Tip></th>
											<th class="num"><Tip text="Mean time listened to each song"><span>Listened</span></Tip></th>
										</tr>
									</thead>
									<tbody>
										{#each slices as sl (sl.kind + sl.value)}
											{@const d = sl.data!}
											<tr>
												<td>{sliceLabel(sl.kind, sl.value)} <span class="muted small">{KIND[sl.kind].toLowerCase()}</span></td>
												<td class="num">{d.votes}</td>
												<td class="num mono">{pct(d.decisive ?? 0, d.votes)}</td>
												<td class="num mono">{pct(d.ties, d.votes)}</td>
												<td class="num mono">{pct(d.bothBad, d.votes)}</td>
												<td class="num mono">{pct(d.unlistenable, d.votes)}</td>
												<td class="num mono">{secs(d.listenS)}</td>
											</tr>
										{/each}
									</tbody>
								</table>
							</div>
						{/if}
						<p class="exp-id mono">{e.id}</p>
					</Accordion.ItemContent>
				</Accordion.Item>
			{/each}
		</Accordion.Root>
		{#if waiting.length}<p class="d-note">No votes yet: {waiting.map((e) => e.task).join(', ')}.</p>{/if}
		<p class="d-note">
			Guests’ votes are never counted, and people’s and AI judges’ are never mixed. Votes are also split by language and prompt style, once a group has at least {rep.sliceMin} votes from {rep.sliceJudges}
			people, so that nobody’s votes can be picked out.
		</p>
	</section>
</div>

<style>
	.oh1 {
		margin: 0;
		font-size: clamp(2.4rem, 5vw, 3.8rem);
		line-height: 1.05;
	}
	.muted {
		color: var(--muted);
	}
	.small {
		font-size: 0.8rem;
	}
	.exp-head :global([data-scope='select'][data-part='root']) {
		justify-self: end;
	}
	.legend {
		display: flex;
		gap: 16px;
		font-size: 0.85rem;
		margin-bottom: 8px;
	}
	.legend span {
		display: inline-flex;
		align-items: center;
		gap: 6px;
	}
	.sw {
		width: 10px;
		height: 3px;
		display: inline-block;
	}
	.people {
		background: var(--signal);
	}
	.ai {
		background: color-mix(in srgb, var(--ink) 38%, transparent);
	}
	/* Votes per week: thin columns over one baseline, the number on top. */
	.chart {
		display: flex;
		align-items: stretch;
		gap: 10px;
		height: 200px;
		padding: 8px 0 0;
		overflow-x: auto;
		overflow-y: hidden;
	}
	.col {
		display: flex;
		flex-direction: column;
		align-items: center;
		min-width: 34px;
		max-width: 64px;
		flex: 1;
	}
	.bars {
		flex: 1;
		width: 100%;
		padding: 0 34%;
		box-sizing: border-box;
		border-bottom: 1px solid var(--rule);
		display: flex;
		flex-direction: column;
		justify-content: flex-end;
		gap: 2px;
	}
	.bar {
		display: block;
		width: 100%;
	}
	.v {
		font-size: 0.7rem;
		color: var(--ink-2);
		margin-bottom: 4px;
	}
	.x {
		font-size: 0.65rem;
		color: var(--muted);
		margin-top: 6px;
		white-space: nowrap;
	}
	.totals {
		grid-template-columns: repeat(4, minmax(0, 1fr));
	}
	/* The two big files side by side, a hairline between them. */
	.files {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 340px), 1fr));
		gap: 40px 0;
	}
	.file {
		display: flex;
		flex-direction: column;
	}
	.file + .file {
		padding-left: 36px;
		border-left: 1px solid var(--line);
	}
	.file:has(+ .file) {
		padding-right: 36px;
	}
	.file h3 {
		margin: 0 0 14px;
		font-size: 1.05rem;
		font-weight: 600;
	}
	.size {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 4px 12px;
		margin: 0;
		font-size: 2.3rem;
		font-weight: 700;
		line-height: 1;
		letter-spacing: -0.035em;
	}
	.size span {
		font-size: 0.88rem;
		font-weight: 400;
		letter-spacing: 0;
		color: var(--muted);
	}
	.what {
		margin: 16px 0 0;
		color: var(--ink-2);
		text-wrap: pretty;
	}
	.get {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 10px;
		margin: 20px 0 16px;
	}
	.get .d-link {
		margin-left: 8px;
	}
	.fine {
		margin: 0;
		font-size: 0.82rem;
		color: var(--muted);
		text-wrap: pretty;
	}
	.small-files {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 340px), 1fr));
		gap: 28px 72px;
		margin-top: 40px;
		padding-top: 24px;
		border-top: 1px solid var(--line);
	}
	.small-files ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.small-files li {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		gap: 12px;
		padding: 6px 0;
	}
	.small-files li a {
		color: var(--ink);
		text-decoration: none;
	}
	.small-files li a:hover {
		color: var(--signal-ink);
	}
	.small-files li span {
		font-family: var(--font-mono);
		font-size: 0.72rem;
		color: var(--muted);
	}
	.small-files .fine {
		margin-top: 8px;
	}
	h4 {
		margin: 0 0 8px;
		font-family: var(--font-mono);
		font-size: 0.68rem;
		font-weight: 500;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	/* Each experiment: one line that opens to its table. */
	:global(.exp) {
		border-bottom: 1px solid var(--line);
	}
	.exp-head {
		margin-bottom: 0;
	}
	#experiments h3 {
		margin: 0;
		font: inherit;
	}
	:global(.exp-row) {
		display: grid;
		grid-template-columns: 12px minmax(0, 1fr) repeat(3, 96px);
		align-items: baseline;
		gap: 0 14px;
		width: 100%;
		padding: 14px 0;
		border: 0;
		background: none;
		color: var(--ink);
		font: inherit;
		text-align: left;
		cursor: pointer;
	}
	.chev {
		align-self: center;
		color: var(--muted);
		transition: transform 0.15s;
	}
	:global(.exp-row[data-state='open']) .chev {
		transform: rotate(90deg);
	}
	.name {
		font-size: 1.05rem;
		font-weight: 600;
	}
	:global(.exp-row:hover) .name {
		color: var(--signal-ink);
	}
	.fact {
		text-align: right;
		font-size: 0.84rem;
		color: var(--muted);
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.fact b {
		font-weight: 550;
		color: var(--ink);
	}
	:global(.exp-body) {
		padding: 2px 0 26px 26px;
	}
	:global(.exp-body) h4 {
		margin-top: 28px;
	}
	.exp-id {
		margin: 16px 0 0;
		font-size: 0.7rem;
		color: var(--muted);
	}
	#experiments > .d-note {
		margin-top: 16px;
	}
	table {
		font-size: 0.88rem;
	}
	th,
	td {
		padding: 7px 10px;
	}
	th {
		white-space: nowrap;
	}
	.nil {
		color: color-mix(in srgb, var(--muted) 60%, transparent);
	}
	td a {
		color: var(--ink);
		text-decoration: none;
	}
	td a:hover {
		color: var(--signal-ink);
	}
	:global(.exp-body) td:first-child {
		white-space: nowrap;
	}
	@media (max-width: 760px) {
		.exp-head :global([data-scope='select'][data-part='root']) {
			grid-column: 1 / -1;
			justify-self: start;
			margin-top: 8px;
		}
		.totals {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.file + .file {
			padding: 32px 0 0;
			border-left: 0;
			border-top: 1px solid var(--line);
		}
		.file:has(+ .file) {
			padding-right: 0;
		}
		:global(.exp-row) {
			grid-template-columns: 12px minmax(0, 1fr) auto;
		}
		.fact ~ .fact {
			display: none;
		}
		:global(.exp-body) {
			padding-left: 0;
		}
	}
</style>
