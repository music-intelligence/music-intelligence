<script lang="ts">
	// Research on music and audio AI, by title and authors, or in detail. The topic, order and view live in the address.
	import Seo, { GITHUB_URL } from '#lib/components/Seo.svelte';
	import DirectoryHead from '#lib/components/DirectoryHead.svelte';
	import PaperRows from '#lib/components/PaperRows.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import TopicIcon from '#lib/components/TopicIcon.svelte';
	import { ToggleGroup } from '@ark-ui/svelte/toggle-group';
	import SearchIcon from '~icons/iconoir/search';
	import { PUBLIC_SPEC_URL } from '$app/env/public';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { fold } from '#lib/search.ts';
	import { PAPERS_PUBLIC, TOPIC, hasCode, type Paper, type PaperTopic } from '#lib/papers.ts';

	let { data } = $props();
	const all = $derived(data.papers);

	const asked = (key: string) => page.url.searchParams.get(key);
	function set(key: string, value: string | null) {
		const u = new URL(page.url.href);
		if (value) u.searchParams.set(key, value);
		else u.searchParams.delete(key);
		goto(u, { replace: true, reset: false });
	}
	let query = $state('');
	const matches = (p: Paper) => {
		const hay = fold([p.name, p.meta.short, ...p.meta.authors, ...(p.meta.labs ?? []), p.meta.summary, p.meta.finding ?? ''].join(' '));
		return fold(query).split(' ').every((w) => hay.includes(w));
	};
	const topic = $derived(asked('topic'));
	/** The topics some paper has, each with how many. */
	const topics = $derived((Object.keys(TOPIC) as PaperTopic[]).map((id) => ({ id, n: all.filter((p) => p.meta.topics.includes(id)).length })).filter((x) => x.n));
	const ORDER = { newest: 'Newest first', oldest: 'Oldest first', name: 'A to Z', code: 'Code or weights first' };
	const order = $derived((Object.keys(ORDER) as (keyof typeof ORDER)[]).find((k) => k === asked('sort')) ?? 'newest');
	const detailed = $derived(asked('view') === 'detail');
	const newer = (a: Paper, b: Paper) => b.meta.published.localeCompare(a.meta.published) || a.name.localeCompare(b.name);
	const COMPARE: Record<keyof typeof ORDER, (a: Paper, b: Paper) => number> = {
		newest: newer,
		oldest: (a, b) => a.meta.published.localeCompare(b.meta.published) || newer(a, b),
		name: (a, b) => a.name.localeCompare(b.name),
		code: (a, b) => Number(hasCode(b)) - Number(hasCode(a)) || newer(a, b)
	};
	const shown = $derived(all.filter((p) => (!topic || p.meta.topics.includes(topic as PaperTopic)) && matches(p)).sort(COMPARE[order]));
</script>

<Seo
	title="Music AI papers"
	description="Research on music and audio AI in plain words: what each paper does, what its authors found, and the models, datasets and makers it is about."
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
		{#snippet lede()}New research on music AI, in plain words (<a href="{PUBLIC_SPEC_URL}/directory#papers">what gets in</a>).{/snippet}
	</DirectoryHead>

	<section class="d-sec" id="all">
		<header class="d-head">
			<p class="n">01</p>
			<h2>{topic && topic in TOPIC ? TOPIC[topic as PaperTopic].label : 'All papers'}</h2>
			<p class="aside"><b>{shown.length}</b> of {all.length}</p>
		</header>

		<div class="narrow">
			<label class="search">
				<SearchIcon aria-hidden="true" />
				<input type="text" role="searchbox" placeholder="Search papers and authors" bind:value={query} aria-label="Search papers and authors" />
			</label>
			<div class="d-quiet"><Select label="Order" value={order} options={Object.entries(ORDER).map(([value, label]) => ({ value, label }))} onchange={(v) => set('sort', v === 'newest' ? null : v)} /></div>
			<ToggleGroup.Root class="d-filter" value={[detailed ? 'detail' : 'list']} onValueChange={(d) => d.value[0] && set('view', d.value[0] === 'list' ? null : d.value[0])} aria-label="View">
				<ToggleGroup.Item value="detail">Detailed</ToggleGroup.Item>
				<ToggleGroup.Item value="list">List</ToggleGroup.Item>
			</ToggleGroup.Root>
			<ToggleGroup.Root class="d-filter topics" value={[topic ?? 'all']} onValueChange={(d) => d.value[0] && set('topic', d.value[0] === 'all' ? null : d.value[0])} aria-label="Topic">
				<ToggleGroup.Item value="all">All</ToggleGroup.Item>
				{#each topics as x (x.id)}<ToggleGroup.Item value={x.id}><TopicIcon topic={x.id} size={22} />{TOPIC[x.id].label}</ToggleGroup.Item>{/each}
			</ToggleGroup.Root>
		</div>

		{#if !all.length}
			<p class="nothing">No papers are listed yet.</p>
		{:else if !shown.length}
			<p class="nothing">No paper matches.</p>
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
	.narrow {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 12px 20px;
	}
	.search {
		display: flex;
		align-items: center;
		gap: 8px;
		flex: 1 1 260px;
		min-width: 220px;
		margin: 0;
		padding-bottom: 6px;
		border-bottom: 1px solid var(--line-strong);
		color: var(--muted);
	}
	.search:focus-within {
		border-bottom-color: var(--signal);
	}
	.search :global(svg) {
		width: 18px;
		height: 18px;
		flex: none;
	}
	.search input {
		flex: 1;
		min-width: 0;
		height: auto;
		margin: 0;
		padding: 4px 0;
		border: 0;
		border-radius: 0;
		background: none;
		box-shadow: none;
		font-size: 0.95rem;
		outline: none;
	}
	.narrow :global(.topics) {
		align-items: center;
		width: 100%;
	}
	.narrow :global(.topics button) {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		padding-block: 6px;
	}
	.nothing {
		margin-top: 24px;
		padding: 32px 0;
		border-top: 1px solid var(--line);
		color: var(--muted);
	}
	.list {
		margin-top: 28px;
	}
</style>
