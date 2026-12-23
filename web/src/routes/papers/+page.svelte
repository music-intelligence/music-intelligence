<script lang="ts">
	// Research on music and audio AI, by title and authors, or in detail. The topic, order and view live in the address.
	import Seo, { GITHUB_URL } from '#lib/components/Seo.svelte';
	import DirectoryHead from '#lib/components/DirectoryHead.svelte';
	import PaperRows from '#lib/components/PaperRows.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import FilterBar from '#lib/components/FilterBar.svelte';
	import KindRow from '#lib/components/KindRow.svelte';
	import ViewSwitch from '#lib/components/ViewSwitch.svelte';
	import { ask, asked, finds, pick } from '#lib/listFilters.ts';
	import { TOPIC_ICON } from '#lib/kindIcons.ts';
	import { PUBLIC_SPEC_URL } from '$app/env/public';
	import { PAPERS_PUBLIC, TOPIC, hasCode, type Paper, type PaperTopic } from '#lib/papers.ts';

	let { data } = $props();
	const all = $derived(data.papers);

	let query = $state(asked('q') ?? '');
	const clear = () => {
		query = '';
		ask({ q: null });
	};
	const matches = (p: Paper) =>
		finds(query, [p.name, p.meta.short, ...p.meta.authors, ...(p.meta.labs ?? []), p.meta.summary, p.meta.finding]);
	const topic = $derived((asked('topic') ?? '') in TOPIC ? (asked('topic') as PaperTopic) : null);
	const heading = $derived(topic ? TOPIC[topic].label : 'All papers');
	/** The topics some paper has, each with how many. */
	const topics = $derived((Object.keys(TOPIC) as PaperTopic[]).map((id) => ({ id, n: all.filter((p) => p.meta.topics.includes(id)).length })).filter((x) => x.n));
	const ORDER = { newest: 'Newest', oldest: 'Oldest', name: 'Name', code: 'Code or weights first' };
	const order = $derived((Object.keys(ORDER) as (keyof typeof ORDER)[]).find((k) => k === asked('sort')) ?? 'newest');
	const detailed = $derived(asked('view') === 'detail');
	const newer = (a: Paper, b: Paper) => b.meta.published.localeCompare(a.meta.published) || a.name.localeCompare(b.name);
	const COMPARE: Record<keyof typeof ORDER, (a: Paper, b: Paper) => number> = {
		newest: newer,
		oldest: (a, b) => a.meta.published.localeCompare(b.meta.published) || newer(a, b),
		name: (a, b) => a.name.localeCompare(b.name),
		code: (a, b) => Number(hasCode(b)) - Number(hasCode(a)) || newer(a, b)
	};
	const shown = $derived(all.filter((p) => (!topic || p.meta.topics.includes(topic)) && matches(p)).sort(COMPARE[order]));
</script>

<Seo
	title={topic ? `${heading} · Music AI papers` : 'Music AI papers'}
	description="Research on music and audio AI in plain words: what each paper does, what its authors found, and the models and makers it is about."
	path="/papers"
	noindex={!PAPERS_PUBLIC}
/>

<div class="wrap d-page" class:admin-only={!PAPERS_PUBLIC}>
	<DirectoryHead
		on="papers"
		title="Papers"
		stats={[
			{ value: all.length, label: all.length === 1 ? 'paper' : 'papers' },
			{ value: all.filter(hasCode).length, label: 'with code or weights' }
		]}
	>
		{#snippet lede()}Research on music AI, old and new, in plain words (<a href="{PUBLIC_SPEC_URL}/directory#papers">what gets in</a>).{/snippet}
	</DirectoryHead>

	<section class="d-sec" id="all">
		<header class="d-head">
			<p class="n">01</p>
			<h2>{heading}</h2>
			<p class="aside"><b>{shown.length}</b> of {all.length}</p>
		</header>

		<KindRow
			label="Topic"
			all={{ title: 'All papers', count: all.length }}
			kinds={topics.map((x) => ({ id: x.id, title: TOPIC[x.id].label, count: x.n, icon: TOPIC_ICON[x.id], text: TOPIC[x.id].tip }))}
			value={topic}
			onchange={(v) => pick({ topic: v })}
		/>
		<FilterBar bind:query placeholder="Search papers and authors" filtered={false} onclear={clear}>
			{#snippet selects()}<Select label="Order" value={order} options={Object.entries(ORDER).map(([value, label]) => ({ value, label }))} onchange={(v) => ask({ sort: v === 'newest' ? null : v })} />{/snippet}
			{#snippet extra()}<ViewSwitch value={detailed ? 'detail' : 'list'} onchange={(v) => ask({ view: v === 'list' ? null : v })} />{/snippet}
		</FilterBar>

		{#if !all.length}
			<p class="d-nothing">No papers are listed yet.</p>
		{:else if !shown.length}
			<p class="d-nothing">No paper matches. <button type="button" class="d-clear" onclick={clear}>Clear filters</button></p>
		{:else}
			<div class="list"><PaperRows papers={shown} {detailed} /></div>
		{/if}
	</section>

	<p class="d-correct">
		Know a paper that belongs here?
		<a href="{GITHUB_URL}/issues/new?title={encodeURIComponent('Missing paper: ')}" rel="external noopener">Tell us on GitHub</a>, with its link.
	</p>
</div>

<style>
	.list {
		margin-top: 28px;
	}
</style>
