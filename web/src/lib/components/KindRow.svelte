<script lang="ts" generics="T extends string">
	// A directory's categories in one row, each with its icon, and what the chosen one means.
	import { ToggleGroup } from '@ark-ui/svelte/toggle-group';
	import IconTile from '#lib/components/IconTile.svelte';
	import type { KindIcon } from '#lib/kindIcons.ts';
	let {
		label,
		all,
		kinds,
		value,
		onchange
	}: {
		label: string;
		all: { title: string; count: number };
		kinds: { id: T; title: string; count: number; icon?: KindIcon; text?: string }[];
		value: T | null;
		onchange: (v: T | null) => void;
	} = $props();
	const text = $derived(kinds.find((k) => k.id === value)?.text?.replace(/([^.!?])$/, '$1.'));
</script>

<ToggleGroup.Root class="d-filter kinds" deselectable={false} value={[value ?? 'all']} onValueChange={(d) => d.value[0] && onchange(d.value[0] === 'all' ? null : (d.value[0] as T))} aria-label={label}>
	<ToggleGroup.Item value="all">{all.title}<span class="n">{all.count}</span></ToggleGroup.Item>
	{#each kinds as k (k.id)}<ToggleGroup.Item value={k.id}>{#if k.icon}<IconTile of={k.icon} size={22} />{/if}{k.title}<span class="n">{k.count}</span></ToggleGroup.Item>{/each}
</ToggleGroup.Root>
{#if text}<p class="d-note text">{text}</p>{/if}

<style>
	.text {
		margin-top: 14px;
	}
</style>
