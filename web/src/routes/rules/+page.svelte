<script lang="ts">
	import Seo from '#lib/components/Seo.svelte';
	import { PUBLIC_SPEC_URL } from '$app/env/public';
	import HowItWorks from '#lib/components/HowItWorks.svelte';
	import RulesList from '#lib/components/RulesList.svelte';

	let { data } = $props();
	// svelte-ignore state_referenced_locally
	let rules = $state(data.rules);
	const me = $derived(data.me);
</script>

<Seo title="Community rules" description="The rules every Music Intelligence judge agrees to: listen honestly, one person one account, no coordinated voting, and open, anonymised vote data." />

<div class="wrap d-page">
	<header class="d-hero">
		<div>
			<p class="d-kicker"><a href="/judges">Judges</a><span>Rules</span></p>
			<h1 class="rh1">How battles work</h1>
			<p class="d-desc">Blind listening battles between music AI systems, judged by people. Every judge agrees to these rules, and to their votes becoming open data, before their first battle.</p>
			<div class="d-actions">
				<a class="btn btn-primary" href="/battle">Start judging</a>
				<a class="d-link" href="{PUBLIC_SPEC_URL}/community#community-rules" rel="external">The rules in the specification ↗</a>
			</div>
		</div>
		<div class="d-verdict quiet">
			<span class="d-v-k">Your agreement</span>
			{#if me?.rulesAccepted}<span class="d-v-place ok"><b>✓ Agreed</b></span><span class="d-v-sub">to the current rules</span>
			{:else if me?.rulesAgreed}<span class="d-v-place"><b>Rules changed</b></span><span class="d-v-sub">You'll be asked to agree again before your next battle.</span>
			{:else}<span class="d-v-place"><b>Not yet</b></span><span class="d-v-sub">You agree before your first battle.</span>{/if}
		</div>
	</header>

	<section class="d-sec" id="how">
		<header class="d-head"><p class="n">01</p><h2>A battle, step by step</h2></header>
		<HowItWorks />
	</section>

	<section class="d-sec" id="rules">
		<header class="d-head"><p class="n">02</p><h2>Community rules</h2><p class="aside">Version {rules.version}</p></header>
		<RulesList bind:rules />
		<p class="d-note">Why the rules matter, and how votes are checked: <a href="{PUBLIC_SPEC_URL}/community#community-rules" rel="external">Community rules in the specification</a>.</p>
	</section>
</div>

<style>
	.rh1 {
		margin: 0;
		font-size: clamp(2.6rem, 5.4vw, 4.2rem);
	}
	.ok b {
		color: var(--ok);
	}
	.d-note {
		margin-top: 20px;
	}
</style>
