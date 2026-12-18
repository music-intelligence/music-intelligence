<script lang="ts">
	import type { Snippet } from 'svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import type { LeaderboardRow, System } from '#lib/api.ts';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import WeightsBadge from '#lib/components/WeightsBadge.svelte';
	import { FIXED_LENGTH, familyWeights, isNew, newTip, seriesHref, systemHref, systemLabel, systemName } from '#lib/api.ts';
	import { SegmentGroup } from '@ark-ui/svelte/segment-group';
	import { boardView, restoreBoardView, setBoardView, type BoardView } from '#lib/boardView.svelte.ts';
	import { groupRows, hasGroups } from '#lib/boardGroups.ts';

	/**
	 * The site's one ranking: each system on a row, its rating drawn as a dot and its
	 * 95% interval as a line, all on one scale, so where the order is not settled shows.
	 * Systems without a rating yet fold away under one line at the end.
	 */
	let {
		rows,
		systems,
		views = true,
		winRate = true,
		label = 'Ranking',
		head
	}: {
		rows: LeaderboardRow[];
		systems: Record<string, System>;
		/** Offer the All variants / Models / Families switch; without it, one row per model. */
		views?: boolean;
		winRate?: boolean;
		label?: string;
		/** The section's title and line, set beside the view switch so they share one row. */
		head?: Snippet;
	} = $props();

	// Three views (boardView): every variant on its own row; one row per model, shown by
	// its best-rated variant (the default); one row per model family, shown by its best
	// model. A group's rating, interval and battles are its best member's own: never pooled.
	type Row = { r: LeaderboardRow; group?: { kind: 'model' | 'family'; name: string; members: number; rated: number; best: string }; place: number | null };
	const hasVariants = $derived(hasGroups(rows, systems, 'model'));
	const hasFamilies = $derived(hasGroups(rows, systems, 'family'));
	const options = $derived([
		...(hasVariants ? [{ value: 'variants', label: 'All variants' }] : []),
		{ value: 'models', label: 'Models' },
		...(hasFamilies ? [{ value: 'families', label: 'Families' }] : [])
	]);
	const mode = $derived<BoardView>(views && options.some((o) => o.value === boardView.value) ? boardView.value : 'models');
	const families = $derived(mode === 'families');
	const grouped = $derived(mode !== 'variants' && (mode === 'families' || hasVariants));
	const view = $derived.by((): Row[] => {
		if (!grouped) return rows.map((r) => ({ r, place: r.rank }));
		const by = families ? 'family' : 'model';
		return groupRows(rows, systems, by).map((g) => {
			const s = systems[g.best.system];
			const named = by === 'family' ? !!s?.series : !!s?.model;
			return {
				r: g.best,
				place: g.place,
				group:
					named && g.members.length > 1
						? { kind: by, name: g.key, members: g.members.length, rated: g.members.filter((m) => m.rating != null).length, best: by === 'family' ? systemLabel(s, g.best.system) : (s?.variant ?? '') }
						: undefined
			};
		});
	});
	const rated = $derived(view.filter((it) => it.r.rating != null));
	const waiting = $derived(view.filter((it) => it.r.rating == null));
	let opened = $state<boolean | null>(null);
	/** Folded under one line, unless nothing is rated yet: then the list is all there is. */
	const showWaiting = $derived(opened ?? rated.length === 0);
	$effect(restoreBoardView);

	// The scale: round steps that leave a little room either side of the widest interval.
	const lowOf = (r: LeaderboardRow) => r.ci_low ?? r.rating!;
	const highOf = (r: LeaderboardRow) => r.ci_high ?? r.rating!;
	const step = $derived.by(() => {
		const span = Math.max(...rated.map((it) => highOf(it.r))) - Math.min(...rated.map((it) => lowOf(it.r)));
		return span > 900 ? 200 : span > 400 ? 100 : 50;
	});
	const lo = $derived(Math.floor((Math.min(...rated.map((it) => lowOf(it.r))) - 10) / step) * step);
	const hi = $derived(Math.ceil((Math.max(...rated.map((it) => highOf(it.r))) + 10) / step) * step);
	const x = (v: number) => ((v - lo) / (hi - lo || 1)) * 100;
	const ticks = $derived.by(() => {
		const out: number[] = [];
		for (let t = lo; t <= hi; t += step) out.push(t);
		return out;
	});
	const fmt = (n: number) => n.toLocaleString('en');
</script>

{#snippet who(it: Row)}
	{@const r = it.r}
	{@const s = systems[r.system]}
	<MakerLogo logo={s?.logo} name={s?.provider ?? r.system} size={24} />
	<span class="who">
		<span class="line">
			{#if it.group?.kind === 'family'}
				<a class="name" href={seriesHref(it.group.name)}>{it.group.name}</a>
			{:else}
				<a class="name" href={systemHref(s, r.system)}>{systemName(s, r.system)}</a>
			{/if}
			{#if s}
				{#if it.group?.kind === 'family' && s.seriesWeights?.length}<WeightsBadge weights={familyWeights(s.seriesWeights)} members={s.seriesWeights} />{:else}<WeightsBadge
						weights={s.weights}
						variant={mode === 'variants' ? s.variant : null}
					/>{/if}
			{/if}
			{#if s?.released && it.group?.kind !== 'family' && isNew(s.released)}<Tip text={newTip(s.released)}><span class="flag new mono">New</span></Tip>{/if}
			{#if s?.meta?.duration === 'requested'}<Tip text={`Fixed length. ${FIXED_LENGTH}`}><span class="flag mono" aria-label="Fixed length">FL</span></Tip>{/if}
		</span>
		{#if it.group?.kind === 'family'}
			<span class="sub">best: <a href={systemHref(s, r.system)}>{it.group.best}</a> · {it.group.members} models</span>
		{:else if it.group}
			<span class="sub">{it.group.rated > 1 ? `best of ${it.group.rated} variants` : `${it.group.rated || 'none'} of ${it.group.members} variants rated`}</span>
		{/if}
	</span>
{/snippet}

{#if head || (views && options.length > 1)}<div class="rhead" class:split={!!head}>
	{#if head}<div class="rh">{@render head()}</div>{/if}
{#if views && options.length > 1}
	<div class="viewbar">
		<SegmentGroup.Root class="viewseg" orientation="horizontal" value={mode} aria-label="Show" onValueChange={(d) => d.value && setBoardView(d.value as BoardView)}>
			{#each options as o (o.value)}
				<SegmentGroup.Item value={o.value}><SegmentGroup.ItemText>{o.label}</SegmentGroup.ItemText><SegmentGroup.ItemHiddenInput /></SegmentGroup.Item>
			{/each}
		</SegmentGroup.Root>
		{#if families}<span class="vnote">Each family by its best model</span>{:else if grouped}<span class="vnote">Each model by its best variant</span>{/if}
	</div>
{/if}
</div>{/if}

<div class="ranking" class:win={winRate} role="table" aria-label={label}>
	{#if rated.length}
		<div class="row axis" role="row">
			<span class="c-rank" role="columnheader">#</span>
			<span class="c-name" role="columnheader">{families ? 'Family' : 'Model'}</span>
			<span class="c-plot" role="columnheader" aria-label="Rating with 95% interval">
				{#each ticks as t (t)}<span class="tick mono" style:left="{x(t)}%">{t}</span>{/each}
			</span>
			<span class="c-rating" role="columnheader">Rating</span>
			{#if winRate}<span class="c-win" role="columnheader">Win</span>{/if}
			<span class="c-battles" role="columnheader">Battles</span>
		</div>
		{#each rated as it, i (it.r.system)}
			{@const r = it.r}
			<div class="row" class:lead={i === 0} role="row" style:--i={Math.min(i, 24)}>
				<span
					class="c-rank mono"
					role="cell"
					title={!grouped && r.rank_low != null && r.rank_low !== r.rank_high ? `Could rank ${r.rank_low}–${r.rank_high}` : undefined}>{String(it.place ?? '–').padStart(2, '0')}</span
				>
				<span class="c-name" role="cell">{@render who(it)}</span>
				<span class="c-plot" role="cell" title={r.ci_low != null ? `95% interval ${Math.round(r.ci_low)}–${Math.round(r.ci_high!)}` : undefined}>
					{#each ticks as t (t)}<i class="grid" style:left="{x(t)}%"></i>{/each}
					{#if r.ci_low != null && r.ci_high != null}
						<i class="range" style:left="{x(r.ci_low)}%" style:width="{x(r.ci_high) - x(r.ci_low)}%"></i>
					{/if}
					<i class="pt" style:left="{x(r.rating!)}%"></i>
				</span>
				<span class="c-rating" role="cell">{Math.round(r.rating!)}</span>
				{#if winRate}<span class="c-win mono" role="cell">{r.win_rate != null ? Math.round(r.win_rate * 100) + '%' : '–'}</span>{/if}
				<span class="c-battles mono" role="cell">{fmt(r.battles)}</span>
			</div>
		{/each}
	{/if}

	{#if waiting.length}
		<button class="more" onclick={() => (opened = !showWaiting)} aria-expanded={showWaiting}>
			<span class="mono plus" aria-hidden="true">{showWaiting ? '−' : '+'}</span>
			{rated.length ? `${waiting.length} more` : waiting.length} {waiting.length === 1 ? (families ? 'family' : 'model') : families ? 'families' : 'models'} collecting votes
			<span class="mono hint">no rating yet</span>
		</button>
		{#if showWaiting}
			{#each waiting as it (it.r.system)}
				<div class="row waiting" role="row">
					<span class="c-rank mono" role="cell">–</span>
					<span class="c-name" role="cell">{@render who(it)}</span>
					<span class="c-plot" role="cell"></span>
					<span class="c-rating" role="cell">–</span>
					{#if winRate}<span class="c-win mono" role="cell">–</span>{/if}
					<span class="c-battles mono" role="cell">{fmt(it.r.battles)}</span>
				</div>
			{/each}
		{/if}
	{/if}
</div>

<style>
	.rhead {
		margin: 0 0 14px;
	}
	/* With a title: title on the left, the switch on the right of the same row. */
	.rhead.split {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		justify-content: space-between;
		gap: 12px 32px;
		margin-bottom: 18px;
	}
	.rh {
		min-width: 0;
		flex: 1 1 320px;
	}
	.viewbar {
		display: flex;
		align-items: center;
		gap: 14px;
	}
	.split .viewbar {
		flex-direction: column;
		align-items: flex-end;
		gap: 6px;
	}
	@media (max-width: 700px) {
		.split .viewbar {
			align-items: flex-start;
		}
	}
	.vnote {
		font-size: 0.82rem;
		color: var(--muted);
	}
	.viewbar :global(.viewseg) {
		display: inline-flex;
		gap: 2px;
		padding: 3px;
		border-radius: 10px;
		background: var(--surface-2);
	}
	.viewbar :global(.viewseg [data-part='item']) {
		font-size: 0.82rem;
		padding: 4px 12px;
		border-radius: 7px;
		color: var(--muted);
		cursor: pointer;
	}
	.viewbar :global(.viewseg [data-part='item'][data-hover]:not([data-state='checked'])) {
		color: var(--ink);
	}
	.viewbar :global(.viewseg [data-part='item'][data-state='checked']) {
		background: var(--bg);
		color: var(--ink);
		font-weight: 600;
		box-shadow: 0 1px 2px rgb(0 0 0 / 0.08);
	}
	.viewbar :global(.viewseg [data-part='item'][data-focus-visible]) {
		outline: 2px solid var(--signal);
		outline-offset: 1px;
	}

	.ranking {
		--cols: 44px minmax(170px, 280px) minmax(0, 1fr) 64px 64px;
		display: grid;
	}
	.ranking.win {
		--cols: 44px minmax(170px, 280px) minmax(0, 1fr) 64px 52px 64px;
	}
	.row {
		position: relative;
		display: grid;
		grid-template-columns: var(--cols);
		align-items: center;
		gap: 12px;
		min-height: 48px;
		border-bottom: 1px solid var(--line);
		transition: background 0.12s;
	}
	.row:not(.axis):hover {
		background: linear-gradient(to right, transparent, var(--chrome) 6%, var(--chrome) 94%, transparent);
	}
	.row.axis {
		position: sticky;
		top: var(--ranking-top, 60px);
		z-index: 2;
		min-height: 34px;
		background: var(--bg);
		border-bottom-color: var(--rule);
		font-size: 0.78rem;
		color: var(--muted);
	}
	.c-rank {
		font-size: 0.82rem;
		color: var(--muted);
	}
	.lead .c-rank {
		color: var(--signal);
		font-weight: 600;
	}
	.c-name {
		display: flex;
		align-items: center;
		gap: 11px;
		min-width: 0;
		padding: 6px 0;
	}
	.who {
		display: grid;
		min-width: 0;
	}
	.line {
		display: flex;
		align-items: center;
		gap: 7px;
		min-width: 0;
	}
	.name {
		overflow: hidden;
		font-weight: 600;
		font-size: 0.95rem;
		color: inherit;
		text-decoration: none;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	/* The whole row opens the model: its name's link stretches over the row,
	   and the few links and tips inside it sit above. */
	.name::after {
		content: '';
		position: absolute;
		inset: 0;
		z-index: 1;
	}
	.row:hover .name {
		color: var(--signal-ink);
	}
	.sub a,
	.line :global(button),
	.line :global([data-scope='tooltip']),
	.line :global(.tip) {
		position: relative;
		z-index: 2;
	}
	.row:not(.axis) {
		cursor: pointer;
	}
	.sub {
		overflow: hidden;
		font-size: 0.76rem;
		color: var(--muted);
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.sub a {
		color: inherit;
	}
	.flag {
		flex-shrink: 0;
		white-space: nowrap;
		font-size: 0.6rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.flag.new {
		color: var(--signal-ink);
	}
	.c-plot {
		position: relative;
		align-self: stretch;
	}
	.axis .c-plot {
		align-self: center;
		height: 16px;
	}
	.tick {
		position: absolute;
		top: 0;
		transform: translateX(-50%);
		font-size: 0.68rem;
	}
	.c-plot i {
		position: absolute;
	}
	.grid {
		top: 0;
		bottom: 0;
		width: 1px;
		background: var(--line);
		opacity: 0.7;
	}
	.range {
		top: 50%;
		height: 2px;
		margin-top: -1px;
		background: color-mix(in srgb, var(--ink) 35%, transparent);
	}
	.range::before,
	.range::after {
		content: '';
		position: absolute;
		top: -4px;
		width: 1px;
		height: 10px;
		background: inherit;
	}
	.range::before {
		left: 0;
	}
	.range::after {
		right: 0;
	}
	.pt {
		top: 50%;
		width: 11px;
		height: 11px;
		margin: -5.5px 0 0 -5.5px;
		border-radius: 50%;
		background: var(--bg);
		border: 2px solid var(--ink);
	}
	/* Drawn in, one row a moment after the other: the interval opens from its middle, then the rating lands. */
	.range {
		animation: grow-x 0.5s calc(var(--i, 0) * 22ms) var(--ease-out) both;
	}
	.pt {
		animation: pop-in 0.3s calc(120ms + var(--i, 0) * 22ms) var(--ease-out) both;
		transition:
			box-shadow var(--dur-2) var(--ease-out),
			border-color var(--dur-2) ease;
	}
	.lead .range {
		background: var(--signal);
	}
	.lead .pt {
		background: var(--signal);
		border-color: var(--signal);
		box-shadow: 0 0 0 4px color-mix(in srgb, var(--signal) 18%, transparent);
	}
	.row:hover .pt {
		border-color: var(--signal);
	}
	.c-rating,
	.c-win,
	.c-battles {
		text-align: right;
		font-variant-numeric: tabular-nums;
	}
	.c-rating {
		font-weight: 650;
	}
	.axis .c-rating {
		font-weight: 400;
	}
	.c-win,
	.c-battles {
		font-size: 0.82rem;
		color: var(--muted);
	}
	.more {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 14px 0;
		border: 0;
		border-bottom: 1px solid var(--line);
		background: none;
		color: var(--ink-2);
		font: inherit;
		font-size: 0.9rem;
		text-align: left;
		cursor: pointer;
	}
	.more:hover {
		color: var(--ink);
	}
	.plus {
		width: 44px;
		color: var(--signal);
		font-weight: 600;
	}
	.hint {
		margin-left: auto;
		font-size: 0.7rem;
		color: var(--muted);
	}
	.waiting .name {
		font-weight: 500;
		color: var(--ink-2);
	}
	.waiting .c-rating {
		color: var(--muted);
		font-weight: 400;
	}
	@media (max-width: 720px) {
		.ranking,
		.ranking.win {
			--cols: 26px minmax(0, 1fr) minmax(0, 0.8fr) 44px;
		}
		.row {
			gap: 8px;
		}
		.c-win,
		.c-battles,
		.sub {
			display: none;
		}
		/* Room for every third label only. */
		.tick:not(:nth-child(3n + 1)),
		.vnote {
			display: none;
		}
		.plus {
			width: 26px;
		}
	}
</style>
