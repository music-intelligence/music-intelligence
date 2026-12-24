<script lang="ts">
	import Seo from '#lib/components/Seo.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import { PUBLIC_SPEC_URL } from '$app/env/public';
	import type { DataOutcomes } from '#lib/api.ts';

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
				Everything here comes from counted votes: people's and AI judges' are kept apart, as in the rankings, and guests' are never included. Free to reuse under
				<a href="https://creativecommons.org/licenses/by/4.0/" rel="external noopener">CC BY 4.0</a>; please credit “Music Intelligence”. These are raw counts, not
				rankings: for those, see the <a href="/benchmarks">benchmarks</a>.{#if dump || torrent}
					You can also <a href="#downloads">download</a> {dump && torrent ? 'the whole public database and every take' : dump ? 'the whole public database' : 'every take'}.{/if}
			</p>
			<div class="d-actions">
				<a class="btn" href="/api/1/data/systems.csv" download>Download the CSV</a>
				<a class="d-link" href="#downloads">All downloads →</a>
			</div>
		</div>
		<div class="d-verdict">
			<span class="d-v-k">Votes by people</span>
			<span class="d-v-n">{n(t.votes)}</span>
			<span class="d-v-place">from <b>{n(t.judges)}</b> judges</span>
			{#if hasAI}<span class="d-v-sub">and {n(t.aiVotes)} by {n(t.aiJudges)} AI judges, kept apart</span>{/if}
		</div>
	</header>

	<dl class="d-sheet">
		<div><dt>Songs in battles</dt><dd>{n(t.takes)}</dd></div>
		<div><dt>Briefs</dt><dd>{n(t.briefs)}</dd></div>
		<div><dt>Systems</dt><dd>{n(t.systems)}</dd></div>
		<div><dt>Experiments</dt><dd>{n(t.experiments)}</dd></div>
	</dl>

	{#if rep.weeks.length}
		<section class="d-sec" id="weeks">
			<header class="d-head"><p class="n">01</p><h2>Votes per week</h2></header>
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
			<p class="n">{rep.weeks.length ? '02' : '01'}</p>
			<h2>By experiment</h2>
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

		{#each rep.experiments as e (e.id)}
			<article class="exp">
				<header>
					<h3>{e.task} <span class="mono muted small">{e.id}</span></h3>
					<p class="facts">
						<span><span class="k">Briefs</span> <span class="mono">{e.briefs}</span></span>
						<span><span class="k">Songs</span> {n(e.takes)} of {n(e.planned)} planned</span>
						<span><span class="k">Votes</span> {n(judges === 'ai' ? e.aiVotes : e.votes)}</span>
						<span><span class="k">Status</span> {e.status}</span>
					</p>
				</header>

				{#if (judges === 'ai' ? e.aiVotes : e.votes) === 0}
					<p class="muted small">No counted votes yet. Systems: {e.systems.map((s) => s.name).join(', ')}.</p>
				{:else}
					<div class="table-wrap">
						<table>
							<thead>
								<tr>
									<th>System</th>
									<th class="num">Songs</th>
									<th class="num">Battles</th>
									<th class="num">Won</th>
									<th class="num">Lost</th>
									<th class="num">Tie</th>
									<th class="num">Both bad</th>
									<th class="num"><Tip text="Battles won ÷ battles. Raw, not a rating: opponents differ."><span>Win rate</span></Tip></th>
									<th class="num"><Tip text="How often judges said its song follows the request more closely, of the votes that answered"><span>Follows</span></Tip></th>
									<th class="num"><Tip text="How often a judge marked its song unlistenable (noise, broken audio, garbled singing)"><span>Unlistenable</span></Tip></th>
									<th class="num"><Tip text="Mean time judges listened to its song before voting"><span>Listened</span></Tip></th>
								</tr>
							</thead>
							<tbody>
								{#each [...e.systems].sort((a, b) => (judges === 'ai' ? b.ai.votes - a.ai.votes : b.people.votes - a.people.votes)) as s (s.id)}
									{@const o: DataOutcomes = judges === 'ai' ? s.ai : s.people}
									<tr>
										<td><a href={s.model ? `/models/${s.model}` : `/systems/${s.id}`}>{s.name}</a></td>
										<td class="num">{s.takes || '–'}</td>
										<td class="num">{o.votes || '–'}</td>
										<td class="num">{o.votes ? (o.won ?? 0) : '–'}</td>
										<td class="num">{o.votes ? (o.lost ?? 0) : '–'}</td>
										<td class="num">{o.votes ? o.ties : '–'}</td>
										<td class="num">{o.votes ? o.bothBad : '–'}</td>
										<td class="num mono"><strong>{pct(o.won ?? 0, o.votes)}</strong></td>
										<td class="num mono">{pct(o.followsWon, o.followsOf)}</td>
										<td class="num mono">{o.votes ? pct(o.unlistenable, o.votes) : '–'}</td>
										<td class="num mono">{secs(o.listenS)}</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{/if}

				{#if e.slices.length && judges === 'people' && e.votes > 0}
					<h4>How votes went, by brief</h4>
					<p class="muted small">
						A slice is shown once it has at least {rep.sliceMin} votes from {rep.sliceJudges} or more people; smaller ones are hidden, so
						no one's votes can be picked out.
					</p>
					<div class="table-wrap">
						<table>
							<thead>
								<tr>
									<th></th>
									<th></th>
									<th class="num">Votes</th>
									<th class="num"><Tip text="One song chosen over the other"><span>Decided</span></Tip></th>
									<th class="num">Tie</th>
									<th class="num">Both bad</th>
									<th class="num"><Tip text="Votes where a song was marked unlistenable"><span>Unlistenable</span></Tip></th>
									<th class="num"><Tip text="Mean time listened to each song"><span>Listened</span></Tip></th>
								</tr>
							</thead>
							<tbody>
								{#each e.slices as sl, i (sl.kind + sl.value)}
									<tr>
										<td class="k">{i === 0 || e.slices[i - 1].kind !== sl.kind ? KIND[sl.kind] : ''}</td>
										<td>{sliceLabel(sl.kind, sl.value)}</td>
										{#if sl.shown && sl.data}
											<td class="num">{sl.data.votes}</td>
											<td class="num mono">{pct(sl.data.decisive ?? 0, sl.data.votes)}</td>
											<td class="num mono">{pct(sl.data.ties, sl.data.votes)}</td>
											<td class="num mono">{pct(sl.data.bothBad, sl.data.votes)}</td>
											<td class="num mono">{pct(sl.data.unlistenable, sl.data.votes)}</td>
											<td class="num mono">{secs(sl.data.listenS)}</td>
										{:else}
											<td colspan="6" class="muted small hidden">not enough votes yet</td>
										{/if}
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{/if}
			</article>
		{/each}
	</section>

	<section class="d-sec downloads" id="downloads">
		<header class="d-head"><p class="n">{rep.weeks.length ? '03' : '02'}</p><h2>Download</h2></header>
		<ul class="d-rows">
			{#if torrent}
				<li><a class="d-row-link" href="/api/1/data/takes.torrent" download>Every take</a> <span class="muted">{n(torrent.takes)} takes, the original files, with the database, {size(torrent.bytes)}, from {day(torrent.at)} · <a href={torrent.magnet}>magnet link</a> · <a href="/api/1/data/takes.rss">feed</a></span><span class="go">Torrent ↓</span></li>
			{/if}
			{#if dump}
				<li><a class="d-row-link" href="/api/1/data/music-intelligence.sqlite.gz" download>The public database</a> <span class="muted">briefs, systems, takes, rankings, directory and news, {size(dump.sqlite.bytes)}, made daily · <a href="/api/1/data/music-intelligence.csv.zip" download>as CSV files</a></span><span class="go">SQLite ↓</span></li>
			{/if}
			<li><a class="d-row-link" href="/api/1/data/systems.csv" download>mib-systems.csv</a> <span class="muted">one row per experiment, system and kind of judge</span><span class="go">CSV ↓</span></li>
			<li><a class="d-row-link" href="/api/1/data/weeks.csv" download>mib-votes-by-week.csv</a> <span class="muted">counted votes per week</span><span class="go">CSV ↓</span></li>
			<li><a class="d-row-link" href="/api/1/data">/1/data</a> <span class="muted">everything on this page as JSON</span><span class="go">JSON →</span></li>
			<li><a class="d-row-link" href="/api/1/leaderboards">/1/leaderboards</a> <span class="muted">every ranking as JSON</span><span class="go">JSON →</span></li>
		</ul>
		{#if torrent}
			<p class="d-note">
				The torrent changes only when takes are added or changed. Add the newer one over the same folder and your client downloads only what is new; with the feed it can do so by itself.
				CC BY 4.0 covers the data, not the audio: each system's own terms apply to its takes. The README inside lists them.
			</p>
		{/if}
		<p class="d-note">
			Everything else here comes from the public API, version 1, at <a href="https://api.musicintelligence.xyz/1/leaderboards"><code>https://api.musicintelligence.xyz/1/</code></a>
			(also <code>musicintelligence.xyz/api/1/</code>): JSON, no key needed to read. Refreshed every few minutes. Individual votes will be released per experiment, anonymised, as the
			<a href="{PUBLIC_SPEC_URL}/governance#open-data">open data policy</a> describes.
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
		background: var(--manipulate);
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
	/* Each experiment: a sub-heading with its facts, then its table. */
	.exp {
		padding: 22px 0 28px;
		border-top: 1px solid var(--line);
	}
	.exp:first-of-type {
		border-top: 0;
		padding-top: 0;
	}
	.exp h3 {
		margin: 0 0 8px;
		font-size: 1.15rem;
		font-weight: 650;
	}
	.exp h4 {
		margin: 24px 0 4px;
		font-family: var(--font-mono);
		font-size: 0.66rem;
		font-weight: 400;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.facts {
		display: flex;
		flex-wrap: wrap;
		gap: 6px 26px;
		font-size: 0.88rem;
		margin: 0 0 14px;
	}
	.k {
		color: var(--muted);
		font-family: var(--font-mono);
		font-size: 0.64rem;
		text-transform: uppercase;
		letter-spacing: 0.1em;
		margin-right: 4px;
	}
	td.k {
		white-space: nowrap;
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
	td a {
		color: var(--ink);
		text-decoration: none;
	}
	td a:hover {
		color: var(--signal-ink);
	}
	.hidden {
		font-style: italic;
	}
	.downloads .d-rows > li {
		display: grid;
		grid-template-columns: minmax(0, 260px) minmax(0, 1fr) auto;
		align-items: center;
		gap: 16px;
		padding: 12px 0;
	}
	.downloads .d-row-link {
		font-family: var(--font-mono);
		font-size: 0.9rem;
		color: var(--ink);
		text-decoration: none;
	}
	.downloads .d-rows > li:hover .d-row-link,
	.go {
		color: var(--signal-ink);
	}
	.go {
		font-family: var(--font-mono);
		font-size: 0.72rem;
	}
	@media (max-width: 640px) {
		.downloads .d-rows > li {
			grid-template-columns: minmax(0, 1fr) auto;
		}
		.downloads .muted {
			grid-row: 2;
		}
	}
</style>
