<script lang="ts">
	// The numbered bar of a detail page's sections: sticky under the top bar, the
	// section in view underlined, scrolled sideways on narrow screens to keep it in sight.
	let { sections }: { sections: [id: string, title: string, ...rest: unknown[]][] } = $props();

	let active = $state('');
	let bar = $state<HTMLElement>();
	$effect(() => {
		const ids = sections.map(([id]) => id);
		const onScroll = () => {
			let cur = ids[0] ?? '';
			for (const id of ids) {
				const el = document.getElementById(id);
				if (el && el.getBoundingClientRect().top < 160) cur = id;
			}
			if (innerHeight + scrollY >= document.body.scrollHeight - 4) cur = ids.at(-1) ?? cur;
			active = cur;
		};
		onScroll();
		addEventListener('scroll', onScroll, { passive: true });
		return () => removeEventListener('scroll', onScroll);
	});
	$effect(() => {
		const el = active && bar?.querySelector<HTMLElement>(`a[href="#${active}"]`);
		if (el && bar && bar.scrollWidth > bar.clientWidth) bar.scrollTo({ left: el.offsetLeft - 16, behavior: 'smooth' });
	});
</script>

{#if sections.length > 1}
	<nav class="bar" aria-label="On this page" bind:this={bar}>
		{#each sections as [id, title], i (id)}<a href="#{id}" class:on={active === id}><span class="mono">{String(i + 1).padStart(2, '0')}</span>{title}</a>{/each}
	</nav>
{/if}

<style>
	.bar {
		position: sticky;
		top: 60px;
		z-index: 4;
		display: flex;
		gap: 26px;
		overflow-x: auto;
		scrollbar-width: none;
		margin-top: 28px;
		border-bottom: 1px solid var(--line);
		background: var(--bg);
		font-size: 0.9rem;
	}
	a {
		display: flex;
		gap: 7px;
		align-items: baseline;
		flex: none;
		padding: 12px 0 11px;
		color: var(--muted);
		text-decoration: none;
		box-shadow: inset 0 -2px 0 transparent;
		transition: color 0.12s, box-shadow 0.15s;
	}
	a .mono {
		font-size: 0.66rem;
	}
	a:hover {
		color: var(--ink);
	}
	a.on {
		color: var(--ink);
		font-weight: 600;
		box-shadow: inset 0 -2px 0 var(--signal);
	}
	a.on .mono {
		color: var(--signal);
	}
</style>
