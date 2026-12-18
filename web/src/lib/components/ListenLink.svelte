<script lang="ts">
	import Headset from '~icons/iconoir/headset';
	import type { ListeningChoice } from '#lib/listening.ts';

	let { choices, label, challenges = [] }: {
		choices: ListeningChoice[];
		label: string;
		challenges?: ListeningChoice[];
	} = $props();
	let selected = $state('');
	const choice = $derived(choices.find((c) => c.href === selected) ?? choices[0]);
	const challenge = $derived(challenges.find((c) => c.task === choice?.task));
</script>

{#if choice}
	<div class="listen">
		{#if choices.length > 1}
			<select aria-label="Choose a blind battle" value={choice.href} onchange={(e) => selected = e.currentTarget.value}>
				{#each choices as c (c.href)}
					<option value={c.href}>{c.label}</option>
				{/each}
			</select>
		{/if}
		<a class="btn btn-signal" href={choice.href} title={choice.label}><Headset aria-hidden="true" />{label}</a>
		{#if challenge}
			<a class="d-link" href={challenge.href} title={challenge.label}>Challenge the leader →</a>
		{/if}
	</div>
{/if}

<style>
	.listen {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 10px;
		max-width: 100%;
	}
	select {
		max-width: 100%;
		min-width: 0;
		background: var(--surface);
		color: var(--ink);
		border: 1px solid var(--line-strong);
		border-radius: 9px;
		padding: 10px 12px;
		font: inherit;
		font-size: 0.92rem;
		text-overflow: ellipsis;
	}
	.btn :global(svg) {
		width: 18px;
		height: 18px;
	}
</style>
