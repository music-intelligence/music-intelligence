<script lang="ts">
	// What changed in one catalog entry, newest first; open a change to see the fields before
	// and after. Older changes than the move to the database are in git.
	import YAML from 'yaml';
	import Ago from '#lib/components/Ago.svelte';
	import { api, catalogPage, CATALOG_KINDS, type CatalogRevision } from '#lib/api.ts';
	import { GITHUB_URL } from '#lib/components/Seo.svelte';

	let { data } = $props();

	let open = $state<number | null>(null);
	let detail = $state<CatalogRevision | null>(null);
	async function show(r: CatalogRevision) {
		if (open === r.id) return void (open = null);
		open = r.id;
		detail = null;
		detail = await api<CatalogRevision>(`/catalog/revisions/${r.id}`);
	}
	const field = (v: unknown) => (v === undefined ? '—' : YAML.stringify(v, { lineWidth: 0 }).trim());
	const who = (r: CatalogRevision) => (r.action === 'import' ? 'Music Intelligence' : r.byName || r.by || 'an editor');
	const ACTION = { create: 'Added', update: 'Changed', delete: 'Deleted', import: 'Moved from git' };
	const deleted = $derived(data.items[0]?.action === 'delete');
	const href = $derived(deleted ? null : catalogPage(data.kind, data.id));
</script>

<svelte:head><title>History of {data.name} · Music Intelligence</title><meta name="robots" content="noindex" /></svelte:head>

<div class="wrap d-page">
	<header class="hist-head">
		<p class="d-kicker"><span>{CATALOG_KINDS[data.kind]}</span><span>History</span></p>
		<h1>{#if href}<a href={href}>{data.name}</a>{:else}{data.name}{/if}</h1>
		<p class="d-desc">Every change to this entry, newest first, with who made it and the source it came from. Open a change to see what it was.{#if deleted} It has been deleted.{/if}</p>
		{#if href}<a class="back" href={href}>← Back to {data.name}</a>{/if}
	</header>

	<ol class="hist">
		{#each data.items as r (r.id)}
			<li>
				<button class="rev" onclick={() => show(r)} aria-expanded={open === r.id}>
					<span><b>{ACTION[r.action]}</b> by {who(r)}{#if r.action === 'update' && r.changed.length}<span class="muted">: {r.changed.join(', ')}</span>{/if}</span>
					<span class="mono muted"><Ago at={r.at} /></span>
				</button>
				{#if r.note && r.action !== 'import'}<p class="note">{r.note}</p>{/if}
				{#if r.source && r.action !== 'import'}<p class="src muted">Source: {#if /^https?:\/\//.test(r.source)}<a href={r.source} target="_blank" rel="noopener noreferrer nofollow">{r.source}</a>{:else}{r.source}{/if}</p>{/if}
				{#if r.action === 'import'}<p class="src muted">Its earlier history is in <a href="{GITHUB_URL}/commits/main/{r.source.replace(/^git: /, '')}" rel="external noopener" class="mono">git</a>.</p>{/if}
				{#if open === r.id}
					{#if !detail}<p class="muted">Loading…</p>
					{:else if detail.action === 'update'}
						{#each detail.changed as k (k)}
							<div class="diff"><b class="mono">{k}</b><pre class="was">{field(detail.before?.[k])}</pre><pre class="now">{field(detail.after?.[k])}</pre></div>
						{/each}
					{:else}<pre class="whole">{field(detail.after ?? detail.before)}</pre>{/if}
				{/if}
			</li>
		{/each}
	</ol>
</div>

<style>
	.hist-head {
		margin-bottom: 36px;
	}
	h1 {
		margin: 0;
		font-size: clamp(2.4rem, 5vw, 3.8rem);
	}
	h1 a {
		color: inherit;
		text-decoration: none;
	}
	.back {
		display: inline-block;
		margin-top: 16px;
		font-size: 0.86rem;
		color: var(--muted);
		text-decoration: none;
	}
	.back:hover {
		color: var(--ink);
	}
	.hist {
		max-width: 860px;
		margin: 0;
		padding: 0;
		list-style: none;
		border-bottom: 1px solid var(--line);
	}
	.hist li {
		padding: 14px 0;
		border-top: 1px solid var(--line);
		font-size: 0.9rem;
	}
	.rev {
		display: flex;
		width: 100%;
		justify-content: space-between;
		gap: 16px;
		padding: 0;
		border: 0;
		background: none;
		color: var(--ink);
		font: inherit;
		text-align: left;
		cursor: pointer;
	}
	.rev b {
		font-weight: 600;
	}
	.rev .mono {
		flex-shrink: 0;
		font-size: 0.74rem;
	}
	.note,
	.src {
		margin: 4px 0 0;
		overflow-wrap: anywhere;
	}
	.src {
		font-size: 0.8rem;
	}
	.diff {
		margin-top: 10px;
	}
	pre {
		margin: 4px 0 0;
		padding: 8px 10px;
		border-radius: 6px;
		font: 0.76rem/1.5 var(--font-mono);
		white-space: pre-wrap;
		overflow-wrap: anywhere;
		max-height: 360px;
		overflow: auto;
	}
	.was {
		background: color-mix(in srgb, var(--bad) 9%, transparent);
	}
	.now {
		background: color-mix(in srgb, var(--ok) 10%, transparent);
	}
	.whole {
		background: color-mix(in srgb, var(--ink) 5%, transparent);
	}
</style>
