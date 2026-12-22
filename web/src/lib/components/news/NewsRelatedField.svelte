<script lang="ts">
	// The editor's picker for what a story covers in the catalogue: search the site's
	// models, families, makers, services, apps and benchmarks, and pick up to eight.
	// Stored as their addresses (/models/google/lyria-4); shown as cards on the story.
	import { onMount } from 'svelte';
	import { Combobox, createListCollection } from '@ark-ui/svelte/combobox';
	import { Portal } from '@ark-ui/svelte/portal';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import { site } from '#lib/chat/site.svelte.ts';
	import type { SearchItem } from '#lib/search.ts';
	import XIcon from '~icons/iconoir/xmark';

	let { value = $bindable() }: { value: string[] } = $props();
	const MAX = 8;
	const KINDS = new Set(['model', 'family', 'maker', 'service', 'app', 'hardware', 'dataset', 'paper', 'benchmark']);

	onMount(() => site.load());
	const byHref = $derived(new Map((site.items ?? []).map((i) => [i.href, i])));
	let query = $state('');
	const matches = $derived(site.find(query).filter((i) => KINDS.has(i.kind) && !value.includes(i.href)));
	const collection = $derived(createListCollection<SearchItem>({ items: matches, itemToValue: (i) => i.href, itemToString: (i) => i.title }));
	const add = (href: string) => value.length < MAX && !value.includes(href) && (value = [...value, href]);
	const remove = (href: string) => (value = value.filter((h) => h !== href));
</script>

<div class="rel">
	{#if value.length}
		<ul class="picked">
			{#each value as href (href)}
				{@const it = byHref.get(href)}
				<li>
					<button type="button" class="chip" onclick={() => remove(href)} title="Remove">
						{#if it}<MakerLogo logo={it.logo} name={it.title} size={18} />{/if}
						<span>{it?.title ?? href}</span>
						{#if it?.sub}<span class="sub">{it.sub}</span>{/if}
						<XIcon aria-hidden="true" />
					</button>
				</li>
			{/each}
		</ul>
	{/if}
	{#if value.length < MAX}
		<Combobox.Root
			{collection}
			bind:inputValue={query}
			value={[]}
			inputBehavior="autohighlight"
			selectionBehavior="clear"
			positioning={{ sameWidth: true }}
			onValueChange={(d) => d.value[0] && add(d.value[0])}
		>
			<Combobox.Label class="visually-hidden">Find a model, maker or app</Combobox.Label>
			<Combobox.Control>
				<Combobox.Input placeholder="Find a model, maker, service or app…" />
			</Combobox.Control>
			<Portal>
				<Combobox.Positioner>
					<Combobox.Content class="search-choice-list">
						{#each matches as it (it.href)}
							<Combobox.Item item={it}>
								<Combobox.ItemText><span class="opt"><MakerLogo logo={it.logo} name={it.title} size={18} /><b>{it.title}</b><span class="sub">{it.sub}</span></span></Combobox.ItemText>
							</Combobox.Item>
						{:else}
							{#if query.trim()}<Combobox.Empty>Nothing in the catalogue matches “{query}”.</Combobox.Empty>{/if}
						{/each}
					</Combobox.Content>
				</Combobox.Positioner>
			</Portal>
		</Combobox.Root>
	{/if}
</div>

<style>
	.rel {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.picked {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.chip {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		padding: 5px 10px 5px 6px;
		border: 1px solid var(--line-strong);
		border-radius: 999px;
		background: none;
		color: var(--ink);
		font: inherit;
		font-size: 0.86rem;
		cursor: pointer;
	}
	.chip:hover {
		border-color: var(--bad);
	}
	.chip :global(svg) {
		width: 13px;
		height: 13px;
		color: var(--muted);
	}
	.sub {
		color: var(--muted);
		font-size: 0.78rem;
	}
	.opt {
		display: inline-flex;
		align-items: center;
		gap: 8px;
	}
	.opt b {
		font-weight: 600;
	}
</style>
