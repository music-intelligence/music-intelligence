<script lang="ts">
	// Admin › Catalog: every vendor, model, service, dataset and registry, newest change first; open one
	// to edit it, or start a new one. Every save is checked and kept in the public history.
	import PageHead from '#lib/components/admin/PageHead.svelte';
	import SearchBox from '#lib/components/admin/SearchBox.svelte';
	import Ago from '#lib/components/Ago.svelte';
	import { CATALOG_KINDS, type CatalogEntryKind } from '#lib/api.ts';

	let { data } = $props();

	let kind = $state<CatalogEntryKind | 'all'>('all');
	let q = $state('');
	const count = (k: CatalogEntryKind | 'all') => (k === 'all' ? data.items.length : data.items.filter((i) => i.kind === k).length);
	const shown = $derived.by(() => {
		const words = q.toLowerCase().split(/\s+/).filter(Boolean);
		return data.items
			.filter((i) => kind === 'all' || i.kind === kind)
			.filter((i) => words.every((w) => (i.id + ' ' + i.name).toLowerCase().includes(w)))
			.slice(0, 300);
	});
	const who = (r: (typeof data.recent)[number]) => r.byName || r.by || (r.action === 'import' ? 'git' : 'someone');
	const ACTION = { create: 'added', update: 'changed', delete: 'deleted', import: 'imported' };
</script>

<svelte:head><title>Catalog · Admin</title></svelte:head>

<div class="a-page">
	<PageHead title="Catalog" summary="Vendors, models, services, datasets, papers, and the capability and licence registries. Each save is checked against the schemas and the rest of the catalog, then kept in its public history.">
		{#snippet actions()}
			<a class="btn btn-sm" href="/api/data/catalog.json">Download JSON</a>
			<a class="btn btn-sm" href="/admin/catalog/vendor">New vendor</a>
			<a class="btn btn-sm" href="/admin/catalog/service">New service</a>
			<a class="btn btn-sm" href="/admin/catalog/dataset">New dataset</a>
			<a class="btn btn-sm" href="/admin/catalog/paper">New paper</a>
			<a class="btn btn-sm btn-signal" href="/admin/catalog/model">New model</a>
		{/snippet}
		{#snippet about()}
			<p>The catalog lives in the database since v0.154; its YAML in git is history. Edit an entry as YAML in the shape of its schema (<code>packages/schemas</code>), with the source of what you changed. The same checks run for <code>mib catalog put</code>, which the news desk uses with its own key.</p>
			<p>An entry other records still use (a model with systems, a vendor with models) cannot be deleted. Logos and screenshots are uploaded here and named in the entry.</p>
		{/snippet}
	</PageHead>

	<div class="frame"><div class="grid">
		<section>
			<div class="a-toolbar">
				<div class="a-chips" role="radiogroup" aria-label="Kind">
					{#each ['all', 'model', 'vendor', 'service', 'dataset', 'paper', 'registry'] as const as k (k)}
						<button class="a-chip" class:on={kind === k} role="radio" aria-checked={kind === k} onclick={() => (kind = k)}>
							{k === 'all' ? 'All' : CATALOG_KINDS[k] + 's'} <span class="n">{count(k)}</span>
						</button>
					{/each}
				</div>
				<div class="grow"></div>
				<SearchBox bind:value={q} placeholder="Name or id" label="Search the catalog" />
			</div>
			<table class="list">
				<thead><tr><th>Name</th><th>Id</th><th>Kind</th><th class="r">Changed</th></tr></thead>
				<tbody>
					{#each shown as i (i.kind + i.id)}
						<tr>
							<td class="t"><a href="/admin/catalog/{i.kind}/{i.id}">{i.name}</a></td>
							<td class="mono muted id">{i.id}</td>
							<td class="muted">{CATALOG_KINDS[i.kind]}</td>
							<td class="r muted nowrap"><Ago at={i.updatedAt} /></td>
						</tr>
					{:else}
						<tr><td colspan="4" class="muted empty">Nothing matches.</td></tr>
					{/each}
				</tbody>
			</table>
		</section>

		<aside>
			<h2>Recent changes</h2>
			<ol class="recent">
				{#each data.recent as r (r.id)}
					<li>
						<a href="/admin/catalog/{r.kind}/{r.itemId}">{r.itemId}</a>
						<span class="muted">{ACTION[r.action]} by {who(r)}{#if r.changed.length && r.action === 'update'}: {r.changed.slice(0, 4).join(', ')}{r.changed.length > 4 ? '…' : ''}{/if}</span>
						<span class="mono muted when"><Ago at={r.at} /></span>
					</li>
				{/each}
			</ol>
		</aside>
	</div></div>
</div>

<style>
	.grid {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 300px;
		gap: 40px;
	}
	.frame {
		container: cat / inline-size;
	}
	@container cat (max-width: 900px) {
		.grid {
			grid-template-columns: 1fr;
		}
	}
	.list {
		width: 100%;
		margin-top: 10px;
		border-collapse: collapse;
		font-size: 0.88rem;
	}
	th {
		padding: 8px 10px 8px 0;
		border-bottom: 1px solid var(--line-strong);
		font: 500 0.66rem/1 var(--font-mono);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
		text-align: left;
	}
	td {
		padding: 6px 10px 6px 0;
		border-bottom: 1px solid var(--line);
	}
	.r {
		text-align: right;
	}
	.id {
		font-size: 0.74rem;
		overflow-wrap: anywhere;
	}
	.t a {
		color: var(--ink);
		font-weight: 560;
		text-decoration: none;
	}
	.t a:hover {
		text-decoration: underline;
	}
	.empty {
		padding: 24px 0;
	}
	aside h2 {
		margin: 6px 0 10px;
		font-size: 1rem;
	}
	.recent {
		margin: 0;
		padding: 0;
		list-style: none;
		font-size: 0.82rem;
	}
	.recent li {
		display: grid;
		grid-template-columns: 1fr auto;
		gap: 0 10px;
		padding: 7px 0;
		border-top: 1px solid var(--line);
	}
	.recent a {
		color: var(--ink);
		font-weight: 550;
		text-decoration: none;
		overflow-wrap: anywhere;
	}
	.recent span:not(.when) {
		grid-column: 1;
	}
	.when {
		grid-row: 1;
		grid-column: 2;
		font-size: 0.7rem;
	}
</style>
