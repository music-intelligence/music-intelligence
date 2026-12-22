<script lang="ts" module>
	import { hardwareListed, type DirCounts } from '#lib/api.ts';
	import { DATASETS_PUBLIC, datasetsListed } from '#lib/datasets.ts';
	import { PAPERS_PUBLIC, papersListed } from '#lib/papers.ts';
	// First what you can use, then who and what is behind it.
	export const DIRS = [
		{ id: 'models', label: 'Models', href: '/models' },
		{ id: 'services', label: 'Services', href: '/services' },
		{ id: 'apps', label: 'Apps', href: '/apps' },
		{ id: 'hardware', label: 'Hardware', href: '/hardware' },
		{ id: 'makers', label: 'Makers', href: '/vendors' },
		{ id: 'papers', label: 'Papers', href: '/papers' },
		{ id: 'datasets', label: 'Datasets', href: '/datasets' }
	] as const;
	type Dir = (typeof DIRS)[number]['id'];
	/** Only admins see it for now. */
	export const hidden = (id: Dir) => (id === 'datasets' && !DATASETS_PUBLIC) || (id === 'papers' && !PAPERS_PUBLIC);
	/** The directories with enough entries for the menus: Hardware, Datasets and Papers join once they have them. */
	export const dirsListed = (c: DirCounts | null | undefined) =>
		DIRS.filter((d) => (d.id !== 'hardware' || hardwareListed(c?.hardware)) && (d.id !== 'datasets' || datasetsListed(c?.datasets)) && (d.id !== 'papers' || papersListed(c?.papers)));
</script>

<script lang="ts">
	// The top of a directory page (DIRS): the directories as
	// one line of links, the title, a short lede with the numbers as one line of text
	// beneath it, and the directory's illustration beside them, as on a benchmark's page.
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';
	let {
		on,
		title,
		lede,
		stats,
		actions
	}: { on: Dir; title: string; lede: Snippet; stats: { value: number | string; label: string }[]; actions?: Snippet } = $props();
	const listed = $derived(dirsListed(page.data.counts));
	// The page itself is always in the line, listed or not.
	const dirs = $derived(DIRS.filter((d) => d.id === on || listed.includes(d)));
</script>

<header class="dir">
	<div>
		<nav class="dirs" aria-label="Directory">
			<a href="/directory">Directory</a>
			{#each dirs as d (d.id)}<a href={d.href} class:admin-only={hidden(d.id)} class:on={on === d.id} aria-current={on === d.id ? 'page' : undefined}>{d.label}</a>{/each}
		</nav>
		{#if hidden(on)}<p class="only"><span class="admin-tag">Admins only</span></p>{/if}
		<h1>{title}</h1>
		<p class="lede">{@render lede()}</p>
		<p class="facts">{#each stats as st, i (st.label)}{#if i}<span class="dot" aria-hidden="true">·</span>{/if}<span><b>{st.value}</b> {st.label}</span>{/each}</p>
		{#if actions}<div class="d-actions">{@render actions()}</div>{/if}
	</div>
	<img class="art" src="/illustrations/directory/{on}.{on === 'datasets' ? 'svg' : 'webp'}" width="768" height="512" alt="" />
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
	.dirs a.admin-only {
		color: var(--admin);
	}
	.only {
		margin: 0 0 12px;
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
