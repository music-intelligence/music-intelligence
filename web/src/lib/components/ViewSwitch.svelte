<script lang="ts" module>
	export type ListView = 'cards' | 'table';
</script>

<script lang="ts">
	// A Cards / Table switch for a list page. The choice is remembered on this
	// device under `key`, so the page opens the way it was left.
	import { onMount } from 'svelte';

	let { value = $bindable<ListView>('table'), key, label = 'Show as' }: { value?: ListView; key: string; label?: string } = $props();

	onMount(() => {
		const v = localStorage.getItem(key);
		if (v === 'cards' || v === 'table') value = v;
	});
	const set = (v: ListView) => {
		value = v;
		localStorage.setItem(key, v);
	};
</script>

<div class="seg" role="group" aria-label={label}>
	<button type="button" aria-pressed={value === 'cards'} onclick={() => set('cards')}>Cards</button>
	<button type="button" aria-pressed={value === 'table'} onclick={() => set('table')}>Table</button>
</div>

<style>
	.seg {
		display: inline-flex;
		flex: none;
		border: 1px solid var(--line-strong);
		border-radius: 999px;
		overflow: hidden;
		height: 36px;
	}
	.seg button {
		padding: 0 14px;
		border: 0;
		background: none;
		color: var(--ink-2);
		font: inherit;
		font-size: 0.86rem;
		cursor: pointer;
	}
	.seg button:hover {
		color: var(--ink);
	}
	.seg button[aria-pressed='true'] {
		background: var(--ink);
		color: var(--bg);
	}
</style>
