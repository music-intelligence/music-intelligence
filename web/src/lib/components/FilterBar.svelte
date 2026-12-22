<script lang="ts">
	// The line under a directory's categories: search, its dropdowns, any switches, and
	// "Clear filters" once something is narrowed. The category itself is cleared by "All …".
	import { onDestroy, type Snippet } from 'svelte';
	import SearchIcon from '~icons/iconoir/search';
	import { ask, asked } from '#lib/listFilters.ts';
	let {
		query = $bindable(),
		placeholder,
		selects,
		extra,
		filtered,
		onclear
	}: { query: string; placeholder: string; selects: Snippet; extra?: Snippet; filtered: boolean; onclear: () => void } = $props();

	// What is typed goes to the address (?q=) after a pause.
	let timer: ReturnType<typeof setTimeout> | undefined;
	const typed = () => {
		clearTimeout(timer);
		timer = setTimeout(() => ask({ q: query.trim() || null }), 500);
	};
	onDestroy(() => clearTimeout(timer));
</script>

<div class="bar" id="filters">
	<label class="search">
		<SearchIcon aria-hidden="true" />
		<input type="text" role="searchbox" bind:value={query} oninput={typed} {placeholder} aria-label={placeholder} />
	</label>
	<div class="selects d-quiet">{@render selects()}</div>
	{@render extra?.()}
	{#if filtered || query.trim() || asked('q')}
		<button
			type="button"
			class="d-clear"
			onclick={() => {
				clearTimeout(timer);
				onclear();
			}}>Clear filters</button
		>
	{/if}
</div>

<style>
	.bar {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 12px 20px;
		margin-top: 22px;
		padding-top: 18px;
		border-top: 1px solid var(--line);
	}
	.search {
		display: flex;
		align-items: center;
		gap: 8px;
		flex: 1 1 260px;
		min-width: 220px;
		margin: 0;
		padding-bottom: 6px;
		border-bottom: 1px solid var(--line-strong);
		color: var(--muted);
	}
	.search:focus-within {
		border-bottom-color: var(--signal);
	}
	.search :global(svg) {
		width: 18px;
		height: 18px;
		flex: none;
	}
	.search input {
		flex: 1;
		min-width: 0;
		height: auto;
		margin: 0;
		padding: 4px 0;
		border: 0;
		border-radius: 0;
		background: none;
		box-shadow: none;
		font-size: 0.95rem;
		outline: none;
	}
	.selects {
		display: flex;
		flex-wrap: wrap;
		gap: 10px 14px;
	}
	.selects :global([data-scope='select'][data-part='root']) {
		width: auto;
		min-width: 120px;
	}
	.d-clear {
		padding-bottom: 8px;
	}
	@media (max-width: 720px) {
		.selects {
			width: 100%;
		}
	}
</style>
