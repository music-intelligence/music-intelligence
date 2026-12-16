<script lang="ts">
	// The community rules, numbered; fetched once unless given.
	import { PUBLIC_SPEC_URL } from '$app/env/public';
	import { api, type Rules } from '#lib/api.ts';

	let { rules = $bindable(null) }: { rules?: Rules | null } = $props();

	$effect(() => {
		if (!rules) api<Rules>('/rules').then((r) => (rules = r));
	});
</script>

{#if rules}
	<ol class="rules">
		{#each rules.rules as r (r.title)}
			<li><strong>{r.title}.</strong>{' '}<span>{r.text}</span></li>
		{/each}
	</ol>
	<p class="note">{rules.note}</p>
	<div class="data">
		<strong>{rules.data.title}.</strong>{' '}<span>{rules.data.text}</span>
		<a href="{PUBLIC_SPEC_URL}/governance#open-data" rel="external" target="_blank">More about open data ↗</a>
	</div>
{:else}
	<p class="note">Loading the rules…</p>
{/if}

<style>
	.rules {
		margin: 0;
		padding-left: 1.3em;
		display: grid;
		gap: 8px;
	}
	.rules li::marker {
		color: var(--signal);
		font-weight: 600;
	}
	.rules span {
		color: var(--ink-2);
	}
	.data {
		margin-top: 16px;
		padding: 12px 0;
		border-radius: 0;
		border-top: 1px solid var(--line);
		background: color-mix(in srgb, var(--ink) 4%, transparent);
		font-size: 0.92rem;
	}
	.data span {
		color: var(--ink-2);
	}
	.data a {
		display: inline-block;
		margin-top: 6px;
		font-size: 0.85rem;
	}
	.note {
		margin: 12px 0 0;
		font-size: 0.85rem;
		color: var(--muted);
	}
</style>
