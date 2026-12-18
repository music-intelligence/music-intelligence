<script lang="ts">
	// One published ranking from another benchmark, as bars: its order, its numbers,
	// its references (human, random, oracle, baseline) as dashed rows without a rank,
	// and the makers' own system marked. Rows link to our catalogue where they match.
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import { ranked, type ResultBoard } from '#lib/elsewhere.ts';

	let {
		board,
		logos = {},
		highlight = null,
		limit = 10
	}: { board: ResultBoard; logos?: Record<string, string | null | undefined>; highlight?: string | null; limit?: number } = $props();

	let open = $state(false);
	const list = $derived(ranked(board));
	const shown = $derived(open ? list : list.slice(0, limit));
	// Bars start a little below the lowest score, so differences are visible but nothing reads as zero.
	const lo = $derived(Math.min(...board.rows.map((r) => r.score)));
	const hi = $derived(Math.max(...board.rows.map((r) => r.score)));
	const floor = $derived(lo - (hi - lo) * 0.35 - 1e-9);
	const width = (s: number) => {
		const w = ((s - floor) / (hi - floor)) * 100;
		return board.lowerIsBetter ? 108 - w : w;
	};
	// Every score with as many decimals as the most precise one, as the source prints them.
	const places = $derived(Math.max(board.unit === '%' ? 1 : 0, ...board.rows.map((r) => (String(r.score).split('.')[1] ?? '').length)));
	const fmt = (s: number) => s.toFixed(places);
</script>

<ol class="bars">
	{#each shown as { row, rank } (row.name)}
		<li class:ref={!!row.ref} class:own={row.own} class:hl={highlight != null && row.model === highlight}>
			<span class="rk mono">{rank ?? ''}</span>
			<span class="nm">
				{#if row.model}
					<a href="/models/{row.model}"><MakerLogo logo={logos[row.model]} name={row.name} size={18} /><span>{row.name}</span></a>
				{:else}
					<span class="plain">{row.name}</span>
				{/if}
				{#if row.own}<span class="tag mono" title="Made by this benchmark’s own team">own</span>{/if}
				{#if row.ref}<span class="tag mono">{row.ref}</span>{/if}
			</span>
			<span class="track" aria-hidden="true"><i style:width="{Math.max(2, Math.min(100, width(row.score)))}%"></i></span>
			<span class="sc mono">{fmt(row.score)}</span>
		</li>
	{/each}
</ol>
{#if list.length > limit}
	<button class="more" onclick={() => (open = !open)}>{open ? 'Show fewer' : `Show all ${list.length}`}</button>
{/if}

<style>
	.bars {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	li {
		display: grid;
		grid-template-columns: 22px minmax(0, 15rem) minmax(60px, 1fr) 4.2rem;
		align-items: center;
		gap: 12px;
		padding: 5px 0;
		font-size: 0.88rem;
	}
	.rk {
		font-size: 0.72rem;
		color: var(--muted);
		text-align: right;
	}
	.nm {
		display: flex;
		align-items: center;
		gap: 8px;
		min-width: 0;
	}
	.nm a,
	.plain {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		min-width: 0;
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
		color: var(--ink);
		text-decoration: none;
	}
	.nm a span {
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.nm a:hover {
		color: var(--signal-ink);
	}
	.plain {
		color: var(--ink-2);
	}
	.tag {
		flex: none;
		padding: 0 5px;
		border: 1px solid currentColor;
		border-radius: 4px;
		font-size: 0.6rem;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.own .tag {
		color: var(--create);
	}
	.track {
		height: 8px;
		border-radius: 4px;
		background: var(--line);
		overflow: hidden;
	}
	.track i {
		display: block;
		height: 100%;
		border-radius: 4px;
		background: var(--ink-2);
		opacity: 0.55;
	}
	li:first-child:not(.ref) .track i {
		background: var(--signal);
		opacity: 1;
	}
	.own .track i {
		background: var(--create);
		opacity: 0.8;
	}
	.hl {
		margin-inline: -8px;
		padding-inline: 8px;
		border-radius: 6px;
		background: var(--signal-soft);
	}
	.hl .track i {
		background: var(--signal);
		opacity: 1;
	}
	.ref .track {
		background: none;
		border: 1px dashed var(--line-strong);
	}
	.ref .track i {
		display: none;
	}
	.ref .plain {
		font-style: italic;
		color: var(--muted);
	}
	.sc {
		font-size: 0.82rem;
		text-align: right;
		color: var(--ink);
		font-variant-numeric: tabular-nums;
	}
	.ref .sc {
		color: var(--muted);
	}
	.more {
		margin-top: 6px;
		padding: 0;
		border: 0;
		background: none;
		color: var(--signal-ink);
		font: inherit;
		font-size: 0.84rem;
		cursor: pointer;
	}
	@media (max-width: 560px) {
		li {
			grid-template-columns: 18px minmax(0, 1fr) 3.6rem;
		}
		.track {
			display: none;
		}
	}
</style>
