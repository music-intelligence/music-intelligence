<script lang="ts">
	// A maker's logo: an app icon (PNG) as it is, a vector mark on a light tile
	// (most are drawn for light backgrounds), or its initial when Music Intelligence has no logo.
	let { logo, name, size = 22 }: { logo?: string | null; name: string; size?: number } = $props();
	let broken = $state(false);
	// App icons (PNG) fill the tile; vector marks get a margin.
	const full = $derived(!!logo && !logo.endsWith('.svg'));
	const initial = $derived((name.match(/[A-Za-z0-9]/)?.[0] ?? '?').toUpperCase());
</script>

<span class="logo" class:img={logo && !broken} class:full style:--s="{size}px" aria-hidden="true">
	{#if logo && !broken}
		<img class:full src="/logos/{logo}" alt="" loading="lazy" onerror={() => (broken = true)} />
	{:else}
		{initial}
	{/if}
</span>

<style>
	.logo {
		display: inline-grid;
		place-items: center;
		flex-shrink: 0;
		width: var(--s);
		height: var(--s);
		border-radius: calc(var(--s) * 0.26);
		background: color-mix(in srgb, var(--ink) 9%, transparent);
		color: var(--ink-2);
		font-size: calc(var(--s) * 0.5);
		font-weight: 600;
		line-height: 1;
		vertical-align: middle;
		overflow: hidden;
	}
	.logo.img {
		background: #fff;
		box-shadow: inset 0 0 0 1px rgb(0 0 0 / 0.08);
	}
	/* App icons bring their own shape and colours (Suno's is a circle), so no tile behind them. */
	.logo.img.full {
		background: none;
		box-shadow: none;
	}
	img {
		width: 78%;
		height: 78%;
		object-fit: contain;
	}
	img.full {
		width: 100%;
		height: 100%;
	}
</style>
