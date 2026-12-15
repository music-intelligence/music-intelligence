<script lang="ts">
	// The two halves of "where to use the models": online providers and apps you run yourself.
	let { on, providers, apps }: { on: 'providers' | 'apps'; providers: number; apps: number } = $props();
</script>

<nav class="tabs" aria-label="Where to use the models">
	<a href="/providers" aria-current={on === 'providers' ? 'page' : undefined}>Providers <span class="n mono">{providers}</span><span class="sub">online services and APIs</span></a>
	<a href="/apps" aria-current={on === 'apps' ? 'page' : undefined}>Apps <span class="n mono">{apps}</span><span class="sub">run models on your own machine</span></a>
</nav>

<style>
	.tabs {
		display: flex;
		gap: 4px;
		border-bottom: 1px solid var(--line);
		margin-bottom: 28px;
	}
	a {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 2px 8px;
		padding: 8px 16px 10px 0;
		margin-right: 20px;
		margin-bottom: -1px;
		border-bottom: 2px solid transparent;
		color: var(--ink-2);
		text-decoration: none;
		font-weight: 500;
	}
	a:hover {
		color: var(--ink);
	}
	a[aria-current='page'] {
		color: var(--ink);
		border-bottom-color: var(--ink);
	}
	.n {
		font-size: 0.75rem;
		color: var(--muted);
		font-weight: 400;
	}
	.sub {
		flex-basis: 100%;
		font-size: 0.78rem;
		font-weight: 400;
		color: var(--muted);
	}
</style>
