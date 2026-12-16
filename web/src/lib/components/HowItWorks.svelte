<script lang="ts">
	// How a battle works, in three steps. trial: for someone only trying it, whose votes don't count.
	let { trial = false }: { trial?: boolean } = $props();
</script>

<ol class="how">
	<li>
		<span class="n mono">1</span>
		<span><strong>Listen to both songs.</strong> Two systems got the same request; you don't know which made which.</span>
	</li>
	<li>
		<span class="n mono">2</span>
		<span><strong>Pick the one you prefer.</strong> Or say they're about the same, or both bad.</span>
	</li>
	<li>
		<span class="n mono">3</span>
		{#if trial}
			<span><strong>See who made them.</strong> Then the next pair. Can you tell the best AI by ear?</span>
		{:else}
			<span><strong>See who made them.</strong> Every vote counts towards the public leaderboards and earns you XP.</span>
		{/if}
	</li>
</ol>

<style>
	.how {
		list-style: none;
		padding: 0;
		margin: 0;
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		border-top: 1px solid var(--rule);
	}
	.how li {
		display: grid;
		align-content: start;
		gap: 4px;
		padding: 14px 22px 4px 0;
		font-size: 0.92rem;
		color: var(--ink-2);
	}
	.how li + li {
		padding-left: 22px;
		border-left: 1px solid var(--line);
	}
	.how strong {
		display: block;
		color: var(--ink);
		font-size: 1rem;
		font-weight: 650;
		letter-spacing: -0.015em;
	}
	.n {
		font-size: 0.7rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--signal);
	}
	.n::before {
		content: 'Step ';
	}
	@media (max-width: 720px) {
		.how {
			grid-template-columns: 1fr;
		}
		.how li,
		.how li + li {
			padding: 12px 0;
			border-left: 0;
		}
		.how li + li {
			border-top: 1px solid var(--line);
		}
	}
</style>
