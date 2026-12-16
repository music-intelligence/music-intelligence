<script lang="ts">
	import type { Family } from '#lib/api.ts';

	/** A benchmark family as a chip in its area's colour, with its code, linked to the catalog (href null: not a link, for use inside one). */
	let { family, href = `/models?type=${family.slug}` }: { family: Family; href?: string | null } = $props();
</script>

<svelte:element this={href == null ? 'span' : 'a'} class="fam-chip tone-{family.area}" {href}><span class="code">{family.code}</span>{family.title}</svelte:element>

<style>
	/* A benchmark by name, its code in the area's colour: text, not a pill. */
	.fam-chip {
		display: inline-flex;
		align-items: baseline;
		gap: 6px;
		color: var(--ink);
		font-size: 0.9rem;
		text-decoration: none;
		white-space: nowrap;
	}
	a.fam-chip:hover {
		color: var(--c);
	}
	.code {
		font-size: 0.7rem;
	}
</style>
