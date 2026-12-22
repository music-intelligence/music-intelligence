<script lang="ts">
	// The datasets music AI is trained and tested on, one line each: what is in it, what it is
	// for, where its music comes from and how to get it. The filters live in the address.
	import Seo, { GITHUB_URL } from '#lib/components/Seo.svelte';
	import DirectoryHead from '#lib/components/DirectoryHead.svelte';
	import FilterBar from '#lib/components/FilterBar.svelte';
	import KindRow from '#lib/components/KindRow.svelte';
	import { ask, asked, finds, pick } from '#lib/listFilters.ts';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import { CONTENT_ICON } from '#lib/kindIcons.ts';
	import { PUBLIC_SPEC_URL } from '$app/env/public';
	import { ACCESS, CONTENT, MUSIC_SOURCE, USE, DATASETS_PUBLIC, datasetSize, type Dataset, type DatasetContent } from '#lib/datasets.ts';

	let { data } = $props();
	const all = $derived(data.datasets);

	const UNCHECKED = 'unchecked';
	const FILTERS = [
		{ key: 'contents', label: 'Contents', labels: CONTENT, of: (d: Dataset): string[] => d.meta.contents },
		{ key: 'use', label: 'Used for', labels: USE, of: (d: Dataset): string[] => d.meta.used_for },
		{ key: 'source', label: 'Music source', labels: MUSIC_SOURCE, of: (d: Dataset): string[] => [d.meta.music_source?.value ?? UNCHECKED] },
		{ key: 'access', label: 'Access', labels: ACCESS, of: (d: Dataset): string[] => [d.meta.access ?? UNCHECKED] }
	] as const;
	let query = $state(asked('q') ?? '');
	const matches = (d: Dataset) => finds(query, [d.name, d.meta.publisher, d.vendorName, d.meta.description, ...(d.meta.credits ?? [])]);
	const passes = (d: Dataset, skip?: string) => FILTERS.every((f) => f.key === skip || !asked(f.key) || f.of(d).includes(asked(f.key)!));
	/** Any, then each value some dataset has, with how many it would show. */
	const options = (f: (typeof FILTERS)[number]) => [
		{ value: '', label: 'Any' },
		...[...Object.entries(f.labels as Record<string, { label: string }>).map(([k, v]) => [k, v.label]), [UNCHECKED, 'Not checked yet']]
			.filter(([k]) => all.some((d) => f.of(d).includes(k)))
			.map(([k, label]) => ({ value: k, label: `${label} · ${all.filter((d) => passes(d, f.key) && f.of(d).includes(k)).length}` }))
	];
	const ORDERS = [
		{ value: '', label: 'Name' },
		{ value: 'new', label: 'Newest' },
		{ value: 'models', label: 'Most models trained on it' },
		{ value: 'hours', label: 'Most hours' }
	];
	const order = $derived(asked('sort') ?? '');
	const shown = $derived(
		all
			.filter((d) => passes(d) && matches(d))
			.sort(
				(a, b) =>
					(order === 'new' ? (b.meta.released ?? '').localeCompare(a.meta.released ?? '') : order === 'models' ? b.models - a.models : order === 'hours' ? (b.meta.size?.hours ?? 0) - (a.meta.size?.hours ?? 0) : 0) ||
					a.name.localeCompare(b.name)
			)
	);
	/** What is in them, as a row on top; the other filters are dropdowns. */
	const contents = $derived((Object.keys(CONTENT) as DatasetContent[]).map((id) => ({ id, n: all.filter((d) => d.meta.contents.includes(id)).length })).filter((c) => c.n));
	const content = $derived((asked('contents') ?? '') in CONTENT ? (asked('contents') as DatasetContent) : null);
	const heading = $derived(content ? CONTENT[content].label : 'All datasets');
	const DROPDOWNS = FILTERS.filter((f) => f.key !== 'contents');
	const filtered = $derived(DROPDOWNS.some((f) => asked(f.key)));
	function clear() {
		query = '';
		ask({ q: null, use: null, source: null, access: null });
	}
</script>

<Seo
	title={content ? `${heading} · Music AI datasets` : 'Music AI datasets'}
	description="The datasets music AI models are trained and tested on: what is in each, where its music comes from, its licence, how to get it and which models say they used it."
	path="/datasets"
	noindex={!DATASETS_PUBLIC}
/>

<div class="wrap d-page" class:admin-only={!DATASETS_PUBLIC}>
	<DirectoryHead
		on="datasets"
		title="Datasets"
		stats={[
			{ value: all.length, label: all.length === 1 ? 'dataset' : 'datasets' },
			{ value: all.filter((d) => d.meta.access === 'open').length, label: 'open to download' },
			{ value: all.filter((d) => d.models).length, label: 'named by a model here' }
		]}
	>
		{#snippet lede()}What music AI is trained and tested on, and where that music comes from. Being listed is not a recommendation (<a href="{PUBLIC_SPEC_URL}/directory#datasets">what gets in</a>).{/snippet}
	</DirectoryHead>

	<section class="d-sec" id="all">
		<header class="d-head">
			<p class="n">01</p>
			<h2>{heading}</h2>
			<p class="aside"><b>{shown.length}</b> of {all.length}</p>
		</header>

		<KindRow
			label="Contents"
			all={{ title: 'All datasets', count: all.length }}
			kinds={contents.map((c) => ({ id: c.id, title: CONTENT[c.id].label, count: c.n, icon: CONTENT_ICON[c.id], text: CONTENT[c.id].tip }))}
			value={content}
			onchange={(v) => pick({ contents: v })}
		/>
		<FilterBar bind:query placeholder="Search datasets and publishers" {filtered} onclear={clear}>
			{#snippet selects()}
				{#each DROPDOWNS as f (f.key)}
					<Select label={f.label} value={asked(f.key) ?? ''} options={options(f)} onchange={(v) => ask({ [f.key]: v || null })} />
				{/each}
				<Select label="Order" value={order} options={ORDERS} onchange={(v) => ask({ sort: v || null })} />
			{/snippet}
		</FilterBar>

		{#if !all.length}
			<p class="d-nothing">No datasets are listed yet.</p>
		{:else if !shown.length}
			<p class="d-nothing">No dataset matches. <button type="button" class="d-clear" onclick={clear}>Clear filters</button></p>
		{:else}
			<div class="cols" aria-hidden="true"><span>Dataset</span><span>Contents</span><span>Size</span><span>Source of the music</span><span>Access</span><span class="r">Models</span></div>
			<ul class="d-rows rows">
				{#each shown as d (d.id)}
					{@const from = d.meta.music_source}
					<li id={d.id}>
						<span class="who">
							<MakerLogo logo={d.logo} name={d.meta.publisher} size={28} />
							<span class="wt"><a class="d-row-link nm" href="/datasets/{d.id}">{d.name}</a><span class="sub">{d.meta.publisher}{#if d.meta.released}{' · '}{d.meta.released.slice(0, 4)}{/if}</span></span>
						</span>
						<span class="contents">{d.meta.contents.map((c, i) => (i ? CONTENT[c].label.toLowerCase() : CONTENT[c].label)).join(', ')}</span>
						<span class="size" class:none={!datasetSize(d)}>{datasetSize(d) ?? 'Not recorded'}</span>
						<span class="from" class:none={!from}>{#if from}<Tip text={MUSIC_SOURCE[from.value].tip}><span>{MUSIC_SOURCE[from.value].label}</span></Tip>{:else}Not checked yet{/if}</span>
						<span class="access" class:none={!d.meta.access}>{d.meta.access ? ACCESS[d.meta.access].label : 'Not checked yet'}</span>
						<span class="models r" class:none={!d.models}>{d.models || '–'}</span>
					</li>
				{/each}
			</ul>
		{/if}
	</section>

	<p class="d-correct">
		Music Intelligence hosts none of these files. Know a dataset that is missing?
		<a href="{GITHUB_URL}/issues/new?title={encodeURIComponent('Missing dataset: ')}" rel="external noopener">Tell us on GitHub</a>, with a source.
	</p>
</div>

<style>
	.cols,
	.rows > li {
		display: grid;
		grid-template-columns: minmax(0, 1.5fr) minmax(0, 1fr) minmax(0, 1.1fr) minmax(0, 1.1fr) minmax(0, 0.75fr) 56px;
		align-items: center;
		gap: 16px;
	}
	.cols {
		margin-top: 32px;
		padding-bottom: 8px;
		font-family: var(--font-mono);
		font-size: 0.64rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.r {
		text-align: right;
	}
	.rows > li {
		padding: 8px 0;
		font-size: 0.86rem;
		line-height: 1.35;
		color: var(--ink-2);
	}
	.who {
		display: flex;
		align-items: center;
		gap: 12px;
		min-width: 0;
	}
	.wt {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.nm,
	.sub {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.nm {
		font-size: 0.98rem;
		font-weight: 600;
		color: var(--ink);
		text-decoration: none;
	}
	.rows > li:hover .nm {
		color: var(--signal-ink);
	}
	.sub {
		font-size: 0.8rem;
		color: var(--muted);
	}
	.size,
	.models {
		font-variant-numeric: tabular-nums;
	}
	.none {
		color: var(--muted);
	}
	@media (max-width: 1000px) {
		.cols,
		.rows > li {
			grid-template-columns: minmax(0, 1.4fr) minmax(0, 1fr) minmax(0, 1.1fr) minmax(0, 0.8fr);
		}
		.cols > :nth-child(3),
		.cols > :nth-child(6),
		.size,
		.models {
			display: none;
		}
	}
	@media (max-width: 640px) {
		.cols,
		.contents {
			display: none;
		}
		.rows > li {
			grid-template-columns: minmax(0, 1fr) auto;
			gap: 4px 12px;
		}
		.rows {
			margin-top: 24px;
		}
		.who {
			grid-column: 1 / -1;
		}
		.from {
			padding-left: 40px;
		}
	}
</style>
