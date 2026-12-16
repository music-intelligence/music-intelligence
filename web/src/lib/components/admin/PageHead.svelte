<script lang="ts">
	// An admin page's head: title, a one-line summary, actions on the right,
	// and the long explanation folded away under "How this page works".
	import type { Snippet } from 'svelte';
	import { Collapsible } from '@ark-ui/svelte/collapsible';

	let {
		title,
		summary,
		crumbs,
		actions,
		about
	}: {
		title: string;
		summary?: string;
		crumbs?: { href: string; label: string }[];
		actions?: Snippet;
		about?: Snippet;
	} = $props();
</script>

<header class="head">
	<div class="titles">
		<p class="d-kicker crumbs">
			<a href="/admin">Admin</a>{#each crumbs ?? [] as c (c.href)}<a href={c.href}>{c.label}</a>{/each}
		</p>
		<h1>{title}</h1>
		{#if summary}<p class="summary">{summary}</p>{/if}
	</div>
	{#if actions}<div class="actions">{@render actions()}</div>{/if}
	{#if about}
		<Collapsible.Root class="about">
			<Collapsible.Trigger class="about-trigger">
				How this page works
				<Collapsible.Indicator class="about-ind">
					<svg viewBox="0 0 16 16" width="11" height="11" aria-hidden="true"><path d="M4 6l4 4 4-4" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg>
				</Collapsible.Indicator>
			</Collapsible.Trigger>
			<Collapsible.Content class="about-body">
				{@render about()}
			</Collapsible.Content>
		</Collapsible.Root>
	{/if}
</header>

<style>
	/* Like every other page's head: a kicker, a large title, a short summary; actions as plain links. */
	.head {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		gap: 6px 24px;
		align-items: end;
		padding: 12px 0 20px;
		border-bottom: 1px solid var(--line);
	}
	h1 {
		font-size: clamp(2.2rem, 4vw, 3.2rem);
		margin: 0;
		line-height: 1.02;
	}
	.crumbs {
		margin: 0 0 12px;
	}
	.summary {
		margin: 8px 0 0;
		color: var(--ink-2);
		max-width: 75ch;
	}
	.actions {
		display: flex;
		gap: 8px 18px;
		flex-wrap: wrap;
		justify-content: end;
	}
	.head :global(.about) {
		grid-column: 1 / -1;
	}
	.head :global(.about-trigger) {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		background: none;
		border: 0;
		padding: 2px 0;
		color: var(--muted);
		font: inherit;
		font-size: 0.84rem;
		cursor: pointer;
	}
	.head :global(.about-trigger:hover) {
		color: var(--ink);
	}
	.head :global(.about-ind[data-state='open']) {
		transform: rotate(180deg);
	}
	.head :global(.about-body) {
		color: var(--ink-2);
		font-size: 0.92rem;
		max-width: 80ch;
	}
	.head :global(.about-body p) {
		margin: 8px 0 0;
	}
	@media (max-width: 700px) {
		.head {
			grid-template-columns: minmax(0, 1fr);
		}
		.actions {
			justify-content: start;
		}
	}
</style>
