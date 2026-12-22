<script lang="ts">
	// A kind of entry as an icon on a tile in its colour. The words stand beside it.
	import type { KindIcon } from '#lib/kindIcons.ts';

	let { of, size = 36 }: { of: KindIcon; size?: number } = $props();
	const Icon = $derived(of.icon);
</script>

<span class="tile" style:--s="{size}px" style:--c="var(--{of.tone})" aria-hidden="true"><Icon /></span>

<style>
	.tile {
		display: inline-grid;
		place-items: center;
		flex: none;
		width: var(--s);
		height: var(--s);
		border-radius: calc(var(--s) * 0.26);
		background: color-mix(in srgb, var(--c) 15%, transparent);
		color: var(--c);
	}
	.tile :global(svg) {
		width: 56%;
		height: 56%;
	}
</style>
