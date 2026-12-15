<script lang="ts">
	// Admin paging (Ark UI pagination): "51–100 of 198", page numbers with
	// ellipses, and the page size. Give href for links (pages kept in the URL)
	// or onpage for buttons (a list paged in the browser).
	import { Pagination } from '@ark-ui/svelte/pagination';
	import Select from '#lib/components/ui/Select.svelte';
	import Prev from '~icons/iconoir/nav-arrow-left';
	import Next from '~icons/iconoir/nav-arrow-right';

	let {
		total,
		page,
		per,
		noun = 'rows',
		href,
		onpage,
		sizes = [25, 50, 100, 200],
		onper
	}: {
		total: number;
		page: number;
		per: number;
		noun?: string;
		href?: (page: number) => string;
		onpage?: (page: number) => void;
		sizes?: number[];
		onper?: (per: number) => void;
	} = $props();

	const from = $derived(total === 0 ? 0 : (page - 1) * per + 1);
	const to = $derived(Math.min(total, page * per));
	const fmt = (n: number) => n.toLocaleString('en-US');
</script>

<div class="pager">
	<p class="range">
		{#if total === 0}No {noun}{:else}<strong>{fmt(from)}–{fmt(to)}</strong> of {fmt(total)} {noun}{/if}
	</p>
	{#if onper}
		<div class="size">
			<Select label="Per page" value={String(per)} options={sizes.map((s) => ({ value: String(s), label: String(s) }))} onchange={(v) => onper(Number(v))} />
		</div>
	{/if}
	{#if total > per}
		<Pagination.Root
			count={total}
			pageSize={per}
			{page}
			siblingCount={1}
			type={href ? 'link' : 'button'}
			getPageUrl={href ? ({ page: p }) => href(p) : undefined}
			onPageChange={(d) => onpage?.(d.page)}
		>
			<Pagination.PrevTrigger aria-label="Previous page"><Prev aria-hidden="true" /></Pagination.PrevTrigger>
			<Pagination.Context>
				{#snippet render(pagination)}
					{#each pagination().pages as p, i (i)}
						{#if p.type === 'page'}
							<Pagination.Item {...p}>{p.value}</Pagination.Item>
						{:else}
							<Pagination.Ellipsis index={i}>…</Pagination.Ellipsis>
						{/if}
					{/each}
				{/snippet}
			</Pagination.Context>
			<Pagination.NextTrigger aria-label="Next page"><Next aria-hidden="true" /></Pagination.NextTrigger>
		</Pagination.Root>
	{/if}
</div>

<style>
	.pager {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: 10px 18px;
	}
	.range {
		margin: 0 auto 8px 0;
		color: var(--muted);
		font-size: 0.88rem;
	}
	.range strong {
		color: var(--ink);
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}
	.size {
		display: flex;
		align-items: center;
	}
	.size :global([data-part='root']) {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.size :global([data-part='label']) {
		margin: 0;
		white-space: nowrap;
	}
	.size :global([data-part='trigger']) {
		min-width: 70px;
	}
	.pager :global([data-scope='pagination'][data-part='root']) {
		display: flex;
		align-items: center;
		gap: 3px;
		padding-bottom: 3px;
	}
	.pager :global([data-scope='pagination'][data-part='item']),
	.pager :global([data-scope='pagination'][data-part='prev-trigger']),
	.pager :global([data-scope='pagination'][data-part='next-trigger']),
	.pager :global([data-scope='pagination'][data-part='ellipsis']) {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-width: 32px;
		height: 32px;
		padding: 0 8px;
		border-radius: 8px;
		border: 1px solid transparent;
		background: none;
		color: var(--ink-2);
		font: inherit;
		font-size: 0.86rem;
		font-variant-numeric: tabular-nums;
		text-decoration: none;
		cursor: pointer;
	}
	.pager :global([data-scope='pagination'][data-part='ellipsis']) {
		cursor: default;
		color: var(--muted);
	}
	.pager :global([data-scope='pagination'][data-part='item']:hover),
	.pager :global([data-scope='pagination'][data-part='prev-trigger']:hover:not([data-disabled])),
	.pager :global([data-scope='pagination'][data-part='next-trigger']:hover:not([data-disabled])) {
		background: var(--surface-2);
		color: var(--ink);
	}
	.pager :global([data-scope='pagination'][data-part='item'][data-selected]) {
		border-color: var(--line-strong);
		background: var(--surface);
		color: var(--ink);
		font-weight: 600;
	}
	.pager :global([data-scope='pagination'][data-disabled]) {
		opacity: 0.35;
		cursor: default;
		pointer-events: none;
	}
	.pager :global([data-scope='pagination'] svg) {
		width: 16px;
		height: 16px;
	}
</style>
