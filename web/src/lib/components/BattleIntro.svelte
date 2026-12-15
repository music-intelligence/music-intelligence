<script lang="ts">
	// Before the first counted battle: how it works and the community rules, on
	// one screen. Agreeing is the only way on; the rules stay readable at /rules.
	// A judge who tried battles as a guest first may also count those votes:
	// only by ticking the box, never by default.
	import { page } from '$app/state';
	import type { Rules } from '#lib/api.ts';
	import HowItWorks from '#lib/components/HowItWorks.svelte';
	import RulesList from '#lib/components/RulesList.svelte';
	import Checkbox from '#lib/components/ui/Checkbox.svelte';

	let {
		onagree,
		busy = false,
		error = null
	}: { onagree: (version: number, countTrial: boolean) => void; busy?: boolean; error?: string | null } = $props();
	let rules = $state<Rules | null>(null);
	const trialVotes = $derived(page.data.me?.trialVotes ?? 0);
	let countTrial = $state(false);
	/** Agreed to an earlier version: the rules changed since. */
	const changed = $derived((page.data.me?.rulesAgreed ?? 0) > 0);
</script>

<section class="intro card" aria-labelledby="intro-title">
	{#if changed}
		<p class="eyebrow">Before your next battle</p>
		<h1 id="intro-title">The rules have changed</h1>
		{#if rules}<p class="changes">{rules.changes}</p>{/if}
	{:else}
		<p class="eyebrow">Before your first battle</p>
		<h1 id="intro-title">How battles work</h1>
		<HowItWorks />
	{/if}
	<h2>A few rules</h2>
	<RulesList bind:rules />
	{#if trialVotes}
		<div class="trial">
			<Checkbox
				card
				bind:checked={countTrial}
				label="Also count my {trialVotes} vote{trialVotes === 1 ? '' : 's'} from trying it out"
				hint="They were made before you agreed to these rules, so they don't count unless you choose to. Tick only if you judged them as the rules ask."
			/>
		</div>
	{/if}
	<div class="actions">
		<button class="btn btn-signal" disabled={!rules || busy} onclick={() => rules && onagree(rules.version, countTrial)}>
			{busy ? 'One moment…' : changed ? 'I agree, back to judging →' : 'I agree, start judging →'}
		</button>
		<a class="muted small" href="/rules" target="_blank">Read them later at /rules</a>
	</div>
	{#if error}<p class="error">{error}</p>{/if}
</section>

<style>
	.intro {
		max-width: 860px;
		margin: 8px auto 0;
		padding: 32px;
	}
	h1 {
		margin: 0 0 20px;
	}
	.changes {
		margin: 0;
		padding: 10px 14px;
		border-left: 3px solid var(--signal);
		background: color-mix(in srgb, var(--signal) 8%, transparent);
		border-radius: 0 10px 10px 0;
	}
	h2 {
		font-size: 1.15rem;
		margin: 26px 0 12px;
	}
	.trial {
		margin-top: 20px;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 16px;
		align-items: center;
		margin-top: 24px;
	}
	.muted {
		color: var(--muted);
	}
	.small {
		font-size: 0.85rem;
	}
</style>
