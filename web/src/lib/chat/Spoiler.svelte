<script lang="ts">
	// ||hidden|| text: covered until clicked.
	import type { Snippet } from 'svelte';
	let { children }: { children: Snippet } = $props();
	let open = $state(false);
</script>

<button type="button" class="spoiler" class:open aria-label={open ? undefined : 'Spoiler: show'} aria-expanded={open} onclick={() => (open = true)}
	><span>{@render children()}</span></button
>

<style>
	.spoiler {
		display: inline;
		padding: 0 2px;
		border: 0;
		border-radius: 4px;
		background: var(--ink-2);
		color: transparent;
		font: inherit;
		text-align: inherit;
		cursor: pointer;
	}
	.spoiler span {
		visibility: hidden;
	}
	.spoiler.open {
		background: var(--surface-2);
		color: inherit;
		cursor: text;
	}
	.spoiler.open span {
		visibility: visible;
	}
</style>
