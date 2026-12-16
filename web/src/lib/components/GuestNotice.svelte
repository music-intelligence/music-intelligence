<script lang="ts">
	// Shown to guests where they vote and where they see their votes: plainly
	// saying those votes don't count, with the way to make them count.
	import { page } from '$app/state';

	const me = $derived(page.data.me);
</script>

{#if me?.kind === 'guest'}
	<aside class="guest" aria-label="Guest mode">
		<span class="dot" aria-hidden="true"></span>
		<p>
			<strong>Trying it out.</strong>
			<span class="why">Your votes{me.votes ? ` (${me.votes} so far)` : ''} stay in this browser and don't count in the rankings.</span>
		</p>
		<a href="/signup?next={encodeURIComponent(page.url.pathname)}">Register to count them →</a>
	</aside>
{/if}

<style>
	.guest {
		display: flex;
		align-items: center;
		gap: 12px;
		margin-bottom: 28px;
		padding: 10px 0;
		border-bottom: 1px solid var(--line);
		font-size: 0.9rem;
	}
	.dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: #f59e0b;
		flex-shrink: 0;
	}
	p {
		margin: 0;
		flex: 1;
		min-width: 0;
	}
	.why {
		color: var(--muted);
	}
	a {
		color: var(--signal-ink);
		font-weight: 600;
		text-decoration: none;
		white-space: nowrap;
	}
	a:hover {
		text-decoration: underline;
	}
	@media (max-width: 640px) {
		.why {
			display: none;
		}
	}
</style>
