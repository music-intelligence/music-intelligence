<script lang="ts">
	import PageHead from '#lib/components/admin/PageHead.svelte';
	import Stat from '#lib/components/admin/Stat.svelte';
	import VotesChart from '#lib/components/admin/VotesChart.svelte';
	import { adminBattleHref } from '#lib/api.ts';
	import { ago, KIND_LABEL } from '#lib/admin.ts';
	import Warning from '~icons/iconoir/warning-triangle';
	import Arrow from '~icons/iconoir/arrow-right';

	let { data } = $props();
	const o = $derived(data.overview);
	const t = $derived(o.totals);
	const fmt = (n: number) => n.toLocaleString('en-US');

	/** What may need an editor, most pressing first; rows with nothing to do are left out. */
	const attention = $derived(
		[
			{ n: t.openNow, label: 'open battles waiting for a vote', href: '/admin/battles?state=open' },
			{ n: t.unlistenable, label: 'takes marked unlistenable by a judge', href: '/admin/takes?show=unlistenable' },
			{ n: t.flagged, label: 'takes flagged by the technical checks', href: '/admin/takes?show=flagged' },
			{ n: t.unheard, label: `takes never in a voted battle (of ${fmt(t.takes)})`, href: '/admin/takes?show=unvoted' }
		].filter((a) => a.n > 0)
	);
</script>

<svelte:head><title>Admin · Overview · Music Intelligence</title></svelte:head>

<div class="a-page">
	<PageHead title="Overview" summary="How the arena is doing: votes, judges, experiments and what needs a look.">
		{#snippet actions()}
			<a class="btn btn-sm" href="/admin/battles">Battle log</a>
			<a class="btn btn-sm" href="/admin/planner">Planner</a>
		{/snippet}
	</PageHead>

	<div class="stats">
		<Stat label="Votes, last 7 days" value={t.votes7d} prev={t.votesPrev7d} note="vs the 7 before" href="/admin/battles?state=voted" />
		<Stat label="Votes, last 24 h" value={t.votes24h} note="{fmt(t.votes)} in all" />
		<Stat label="Judges, last 7 days" value={t.judges7d} prev={t.judgesPrev7d} note="who voted" />
		<Stat label="Open battles" value={t.openNow} note="waiting for a vote" href="/admin/battles?state=open" tone={t.openNow ? 'signal' : undefined} />
		<Stat label="New accounts, 7 days" value={t.newPeople7d} note="+{fmt(t.guests7d)} guest{t.guests7d === 1 ? '' : 's'} · {fmt(t.people)} {t.people === 1 ? 'person' : 'people'} in all" href="/admin/users" />
		<Stat label="Setup checks, 7 days" value={t.setupChecks7d} href="/admin/setup-checks" />
	</div>

	<div class="grid">
		<section class="a-panel chart-panel">
			<header><h2>Votes per day</h2><span class="meta">last {o.days.length} days, UTC</span></header>
			<div class="body"><VotesChart days={o.days} /></div>
		</section>

		<section class="a-panel">
			<header><h2>Most active judges</h2><span class="meta">votes, 30 days</span></header>
			{#if o.judges.length}
				<ol class="judges">
					{#each o.judges as j, i (j.user)}
						<li>
							<span class="rank mono">{i + 1}</span>
							<a href="/admin/battles?q={encodeURIComponent(j.user)}" class="who">{j.user}</a>
							{#if j.kind !== 'person'}<span class="badge kind">{KIND_LABEL[j.kind]}</span>{/if}
							<span class="n mono">{fmt(j.votes)}</span>
							<span class="when muted">{j.lastAt ? ago(j.lastAt) : ''}</span>
						</li>
					{/each}
				</ol>
			{:else}
				<p class="a-empty">No votes in the last 30 days.</p>
			{/if}
		</section>

		<section class="a-panel">
			<header><h2>Needs a look</h2></header>
			{#if attention.length}
				<ul class="attention">
					{#each attention as a (a.href)}
						<li>
							<a href={a.href}>
								<Warning class="warn" aria-hidden="true" />
								<span class="n mono">{fmt(a.n)}</span>
								<span>{a.label}</span>
								<Arrow class="go" aria-hidden="true" />
							</a>
						</li>
					{/each}
				</ul>
			{:else}
				<p class="a-empty">Nothing waiting.</p>
			{/if}
		</section>

		<section class="a-panel">
			<header>
				<h2>Latest comments</h2>
				<a href="/admin/battles?comment=1">All with a comment →</a>
			</header>
			{#if o.comments.length}
				<ul class="comments">
					{#each o.comments as c (c.battle)}
						<li>
							<a href={adminBattleHref(c.battle)}>
								<span class="meta muted"><strong>{c.user}</strong>{#if c.kind !== 'person'} · {KIND_LABEL[c.kind]}{/if} · <span class="mono">{c.brief}</span> · {ago(c.at)} ago</span>
								<span class="text">{c.comment}</span>
							</a>
						</li>
					{/each}
				</ul>
			{:else}
				<p class="a-empty">No comments yet.</p>
			{/if}
		</section>

		<section class="a-panel wide">
			<header><h2>Experiments</h2><a href="/admin/planner">Planner →</a></header>
			<div class="table-wrap flat">
				<table class="a-table">
					<thead>
						<tr><th>Experiment</th><th>Task</th><th class="num">Takes</th><th class="num">Votes</th><th class="num">Last 7 days</th><th class="num">Judges</th><th></th></tr>
					</thead>
					<tbody>
						{#each o.experiments as e (e.experiment)}
							<tr>
								<td class="mono">{e.experiment}</td>
								<td>{e.task}</td>
								<td class="num mono">{fmt(e.takes)}</td>
								<td class="num mono">{fmt(e.votes)}</td>
								<td class="num mono">{e.votes7d ? fmt(e.votes7d) : '–'}</td>
								<td class="num mono">{e.voters || '–'}</td>
								<td class="nowrap">
									<span class="links">
										<a href="/admin/battles?experiment={e.experiment}">Battles</a>
										<a href="/admin/takes?experiment={e.experiment}">Takes</a>
										<a href="/admin/planner?experiment={e.experiment}">Plan</a>
									</span>
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</section>
	</div>
</div>

<style>
	.stats {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
		gap: 10px;
	}
	.grid {
		display: grid;
		grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
		gap: 14px;
	}
	.wide {
		grid-column: 1 / -1;
	}
	.chart-panel {
		grid-row: span 1;
	}
	.judges,
	.attention,
	.comments {
		list-style: none;
		margin: 0;
		padding: 0 8px 10px;
	}
	.judges li {
		display: grid;
		grid-template-columns: 22px minmax(0, 1fr) auto auto auto;
		align-items: center;
		gap: 8px;
		padding: 6px 10px;
		border-radius: 8px;
		font-size: 0.9rem;
	}
	.judges li:hover {
		background: var(--surface-2);
	}
	.rank {
		color: var(--muted);
	}
	.who {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.judges .kind {
		margin: 0;
	}
	.judges .n {
		font-variant-numeric: tabular-nums;
	}
	.when {
		font-size: 0.78rem;
		min-width: 3.5em;
		text-align: right;
	}
	.attention a {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 9px 10px;
		border-radius: 8px;
		color: var(--ink-2);
		text-decoration: none;
		font-size: 0.9rem;
	}
	.attention a:hover {
		background: var(--surface-2);
		color: var(--ink);
	}
	.attention :global(.warn) {
		width: 16px;
		height: 16px;
		color: var(--signal);
		flex: none;
	}
	.attention .n {
		font-weight: 600;
		color: var(--ink);
	}
	.attention :global(.go) {
		margin-left: auto;
		width: 14px;
		height: 14px;
		color: var(--muted);
		flex: none;
	}
	.comments a {
		display: flex;
		flex-direction: column;
		gap: 3px;
		padding: 9px 10px;
		border-radius: 8px;
		color: var(--ink);
		text-decoration: none;
	}
	.comments a:hover {
		background: var(--surface-2);
	}
	.comments .meta {
		font-size: 0.78rem;
	}
	.comments .text {
		font-size: 0.9rem;
		display: -webkit-box;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
	.flat {
		border: 0;
		border-top: 1px solid var(--line);
		border-radius: 0 0 var(--radius) var(--radius);
	}
	.links {
		display: flex;
		gap: 12px;
		justify-content: end;
		font-size: 0.84rem;
	}
	@media (max-width: 1000px) {
		.grid {
			grid-template-columns: minmax(0, 1fr);
		}
	}
</style>
