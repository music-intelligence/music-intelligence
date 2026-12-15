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
		gap: 12px;
	}
	.how li {
		display: flex;
		gap: 10px;
		align-items: flex-start;
		padding: 14px;
		border: 1px solid var(--line);
		border-radius: 14px;
		font-size: 0.92rem;
		color: var(--ink-2);
	}
	.how strong {
		color: var(--ink);
	}
	.n {
		display: grid;
		place-items: center;
		flex-shrink: 0;
		width: 26px;
		height: 26px;
		border-radius: 50%;
		background: color-mix(in srgb, var(--signal) 16%, transparent);
		color: var(--signal);
		font-weight: 700;
		font-size: 0.85rem;
	}
	@media (max-width: 720px) {
		.how {
			grid-template-columns: 1fr;
		}
	}
</style>
