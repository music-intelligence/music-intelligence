<script lang="ts">
	// The first screen for someone without an account: a welcome and straight
	// into battles, nothing to agree to. They're only trying it: their votes
	// don't count. The rules come when they join to judge for real.
	import { page } from '$app/state';
	import HowItWorks from '#lib/components/HowItWorks.svelte';

	let { onstart, busy = false, error = null }: { onstart: () => void; busy?: boolean; error?: string | null } = $props();
	const next = $derived(encodeURIComponent(page.url.pathname));
</script>

<section class="welcome" aria-labelledby="welcome-title">
	<p class="eyebrow">Welcome to Music Intelligence</p>
	<h1 id="welcome-title">Which song is better? <em>You decide.</em></h1>
	<p class="lede">Two AIs got the same request and made a song each. Listen blind, pick your favourite, then find out who made what.</p>
	<HowItWorks trial />
	<div class="actions">
		<button class="btn btn-signal big" disabled={busy} onclick={onstart}>{busy ? 'One moment…' : 'Start listening →'}</button>
		<span class="muted small">No account, nothing to agree to.</span>
	</div>
	<p class="note">
		<strong>Just for fun for now:</strong> your votes don't count towards the leaderboards.
		<a href="/signup?next={next}">Join</a> to judge for real (you can count these votes too), or
		<a href="/signin?next={next}">sign in</a>.
	</p>
	{#if error}<p class="error">{error}</p>{/if}
</section>

<style>
	.welcome {
		max-width: 860px;
		padding-top: 24px;
	}
	h1 {
		margin: 0 0 16px;
		font-size: clamp(2.4rem, 5vw, 3.8rem);
		line-height: 1;
		letter-spacing: -0.045em;
	}
	h1 em {
		display: block;
		color: var(--signal);
	}
	.lede {
		max-width: 46ch;
	}
	.lede {
		margin-bottom: 36px;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 16px;
		align-items: center;
		margin-top: 26px;
	}
	.big {
		font-size: 1.02rem;
		font-weight: 600;
		padding: 14px 24px;
	}
	.note {
		margin: 22px 0 0;
		padding-top: 16px;
		border-top: 1px solid var(--line);
		color: var(--muted);
		font-size: 0.9rem;
	}
	.muted {
		color: var(--muted);
	}
	.small {
		font-size: 0.85rem;
	}

</style>
