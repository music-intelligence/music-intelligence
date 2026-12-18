<script lang="ts">
	// One button for blind battles: it starts the first choice (All, when there are
	// several tasks), and its arrow opens the others.
	import { Menu } from '@ark-ui/svelte/menu';
	import { Portal } from '@ark-ui/svelte/portal';
	import { goto } from '$app/navigation';
	import Headset from '~icons/iconoir/headset';
	import Chevron from '~icons/iconoir/nav-arrow-down';
	import type { ListeningChoice } from '#lib/listening.ts';

	let { choices, label }: { choices: ListeningChoice[]; label: string } = $props();
	const main = $derived(choices[0]);
	const more = $derived(choices.slice(1));
</script>

{#if main}
	<div class="listen" class:split={more.length > 0}>
		<a class="btn btn-signal go" href={main.href} title={main.label}><Headset aria-hidden="true" />{label}{#if more.length}<span class="what">{main.label}</span>{/if}</a>
		{#if more.length}
			<Menu.Root positioning={{ placement: 'bottom-end', gutter: 6 }} onSelect={(d) => goto(d.value)}>
				<Menu.Trigger class="btn btn-signal more" aria-label="Choose a blind battle"><Chevron aria-hidden="true" /></Menu.Trigger>
				<Portal>
					<Menu.Positioner>
						<Menu.Content class="listen-menu">
							<p class="listen-menu-h">Choose a blind battle</p>
							{#each choices as c (c.href)}
								<Menu.Item value={c.href} class="listen-menu-item">{c.label}</Menu.Item>
							{/each}
						</Menu.Content>
					</Menu.Positioner>
				</Portal>
			</Menu.Root>
		{/if}
	</div>
{/if}

<style>
	.listen {
		display: inline-flex;
		align-items: stretch;
		max-width: 100%;
	}
	.listen :global(svg) {
		width: 18px;
		height: 18px;
	}
	.what {
		margin-left: 2px;
		padding-left: 9px;
		border-left: 1px solid color-mix(in srgb, currentColor 35%, transparent);
		font-weight: 500;
		opacity: 0.85;
	}
	.split .go {
		border-top-right-radius: 0;
		border-bottom-right-radius: 0;
	}
	.split :global(.more) {
		padding-inline: 10px;
		border-top-left-radius: 0;
		border-bottom-left-radius: 0;
		border-left: 1px solid color-mix(in srgb, var(--signal-ink, #000) 30%, transparent);
	}
	.split :global(.more[data-state='open'] svg) {
		transform: rotate(180deg);
	}
	.split :global(.more svg) {
		transition: transform 0.15s;
	}
	:global(.listen-menu) {
		min-width: 220px;
		padding: 6px;
		border: 1px solid var(--line-strong);
		border-radius: 10px;
		background: var(--surface);
		box-shadow: 0 12px 32px rgb(0 0 0 / 0.28);
		outline: none;
		z-index: 50;
	}
	:global(.listen-menu-h) {
		margin: 4px 8px 6px;
		font-family: var(--mono, monospace);
		font-size: 0.66rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	:global(.listen-menu-item) {
		padding: 8px 10px;
		border-radius: 6px;
		font-size: 0.92rem;
		color: var(--ink);
		cursor: pointer;
	}
	:global(.listen-menu-item[data-highlighted]) {
		background: var(--surface-2);
		color: var(--signal-ink);
	}
</style>
