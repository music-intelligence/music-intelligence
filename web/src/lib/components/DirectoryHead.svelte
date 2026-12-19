<script lang="ts" module>
	export const DIRS = [
		{ id: 'models', label: 'Models', href: '/models' },
		{ id: 'makers', label: 'Makers', href: '/vendors' },
		{ id: 'services', label: 'Services', href: '/services' },
		{ id: 'apps', label: 'Apps', href: '/apps' },
		{ id: 'hardware', label: 'Hardware', href: '/hardware' }
	] as const;
	type Dir = (typeof DIRS)[number]['id'];
</script>

<script lang="ts">
	// The top of a directory page (Models, Makers, Services, Apps, Hardware): the directories as
	// one line of links, the title, a short lede with the numbers as one line of text
	// beneath it, and the directory's illustration beside them, as on a benchmark's page.
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';
	import { hardwareListed } from '#lib/api.ts';
	let {
		on,
		title,
		lede,
		stats,
		actions
	}: { on: Dir; title: string; lede: Snippet; stats: { value: number | string; label: string }[]; actions?: Snippet } = $props();
	// Hardware joins the line once it lists enough devices (or when it is the page itself).
	const dirs = $derived(DIRS.filter((d) => d.id !== 'hardware' || on === 'hardware' || hardwareListed(page.data.counts?.hardware)));
</script>

<header class="dir">
	<div>
		<nav class="dirs" aria-label="Directory">
			<a href="/directory">Directory</a>
			{#each dirs as d (d.id)}<a href={d.href} class:on={on === d.id} aria-current={on === d.id ? 'page' : undefined}>{d.label}</a>{/each}
		</nav>
		<h1>{title}</h1>
		<p class="lede">{@render lede()}</p>
		<p class="facts">{#each stats as st, i (st.label)}{#if i}<span class="dot" aria-hidden="true">·</span>{/if}<span><b>{st.value}</b> {st.label}</span>{/each}</p>
		{#if actions}<div class="d-actions">{@render actions()}</div>{/if}
	</div>
	<img class="art" src="/illustrations/directory/{on}.webp" width="768" height="512" alt="" />
</header>

<style>
	.dir {
		display: grid;
		grid-template-columns: minmax(0, 1.35fr) minmax(0, 1fr);
		align-items: center;
		gap: 12px 48px;
	}
	.art {
		width: 100%;
		max-width: 440px;
		height: auto;
		justify-self: center;
	}
	/* On a phone the picture comes first and smaller, as on a benchmark's page. */
	@media (max-width: 900px) {
		.dir {
			grid-template-columns: minmax(0, 1fr);
		}
		.art {
			grid-row: 1;
			width: min(62%, 260px);
		}
	}
	.dirs {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 18px;
		margin: 0 0 18px;
		font-family: var(--font-mono);
		font-size: 0.72rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.dirs a {
		color: var(--muted);
		text-decoration: none;
		box-shadow: inset 0 -1px 0 transparent;
	}
	.dirs a:hover {
		color: var(--ink);
	}
	.dirs a.on {
		color: var(--signal-ink);
		box-shadow: inset 0 -2px 0 var(--signal);
	}
	h1 {
		margin: 0 0 18px;
		font-size: clamp(2.6rem, 5.4vw, 4.4rem);
		line-height: 0.98;
		letter-spacing: -0.045em;
	}
	.lede {
		max-width: 52ch;
		margin: 0;
		font-size: 1.08rem;
		color: var(--ink-2);
	}
	/* The numbers, as one quiet line of text under the lede. */
	.facts {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 10px;
		margin: 18px 0 0;
		font-size: 0.9rem;
		color: var(--muted);
	}
	.facts b {
		color: var(--ink);
		font-weight: 650;
		font-variant-numeric: tabular-nums;
	}
</style>
