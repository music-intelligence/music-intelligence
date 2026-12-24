<script lang="ts">
	// The News desk: every story, drafts and scheduled ones first; write a new one.
	import PageHead from '#lib/components/admin/PageHead.svelte';
	import { goto, invalidate } from '$app/navigation';
	import Ago from '#lib/components/Ago.svelte';
	import { api, ApiError, NEWS_SECTIONS, NEWS_TONE, type NewsItem, type NewsLink } from '#lib/api.ts';
	import ArrowIcon from '~icons/iconoir/arrow-up-right';

	let { data } = $props();

	// Links judges posted: the queue, best first. Draft one with the model, write it by hand,
	// or pass on it.
	let drafting = $state<number | null>(null);
	let linkProblem = $state('');
	async function draft(l: NewsLink) {
		drafting = l.id;
		linkProblem = '';
		try {
			const r = await api<{ newsId: number; note: string }>(`/admin/news/links/${l.id}/draft`, { method: 'POST' });
			if (r.newsId) await goto(`/admin/news/${r.newsId}`);
			else await invalidate('app:admin-links');
		} catch (e) {
			linkProblem = e instanceof ApiError ? e.message : 'The draft did not work. Try again.';
		} finally {
			drafting = null;
		}
	}
	async function setLink(l: NewsLink, status: 'open' | 'passed') {
		linkProblem = '';
		try {
			await api(`/admin/news/links/${l.id}`, { method: 'PATCH', json: { status } });
			await invalidate('app:admin-links');
		} catch (e) {
			linkProblem = e instanceof ApiError ? e.message : 'Could not change that link.';
		}
	}
	type Filter = 'all' | 'draft' | 'scheduled' | 'published';
	let filter = $state<Filter>('all');
	let kind = $state<'all' | 'article' | 'brief'>('all');

	const now = Date.now();
	const stateOf = (n: NewsItem): Exclude<Filter, 'all'> =>
		n.status === 'draft' ? 'draft' : n.publishedAt && +new Date(n.publishedAt) > now ? 'scheduled' : 'published';
	const LABEL = { draft: 'Draft', scheduled: 'Scheduled', published: 'Published' } as const;
	const shown = $derived(data.items.filter((n) => (filter === 'all' || stateOf(n) === filter) && (kind === 'all' || n.kind === kind)));
	const count = (f: Filter) => data.items.filter((n) => f === 'all' || stateOf(n) === f).length;
	const when = (n: NewsItem) => {
		const iso = n.publishedAt ?? n.updatedAt;
		return new Date(iso).toLocaleString('en-GB', { day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' });
	};
</script>

<svelte:head><title>Admin · News · Music Intelligence</title></svelte:head>

<div class="a-page">
	<PageHead title="News" summary="Short stories on music AI, each a few lines with its source; long reads now and then. The news desk publishes by itself and leaves a draft here, with the reason, only when it needs you; a date in the future schedules a story.">
		{#snippet actions()}
			<a class="btn btn-sm" href="/news">Open News</a>
			<a class="btn btn-sm" href="/admin/news/new?kind=article">New long read</a>
			<a class="btn btn-sm btn-signal" href="/admin/news/new">New short story</a>
		{/snippet}
	</PageHead>

	<section class="leads">
		<h2>Links from users <span class="mono">{data.links.queue.length}</span></h2>
		<p class="muted lede">
			Posted at <a href="/news/links">/news/links</a> and voted up. Check each against the News rules; when a story covers something the catalogue lacks, add it first.
			{data.links.drafting ? 'The model drafts the most-voted links by itself a few times a day; drafts wait here for you.' : 'Drafting with the model is off: the API has no ANTHROPIC_API_KEY.'}
		</p>
		{#if linkProblem}<p class="problem">{linkProblem}</p>{/if}
		{#if data.links.queue.length}
			<ol class="queue">
				{#each data.links.queue as l (l.id)}
					<li>
						<span class="votes mono" title="Votes">{l.votes}</span>
						<div class="lw">
							<a class="lt" href={l.url} target="_blank" rel="noopener noreferrer">{l.title}</a>
							<p class="lmeta muted">{l.site} · @{l.author.username} · <Ago at={l.createdAt} /> · <a href="/news/links/{l.id}">{l.comments} comments</a></p>
							{#if l.note}<p class="lnote">“{l.note}”</p>{/if}
							{#if l.aiNote}<p class="ai"><span class="mono">Model</span>{l.aiNote}</p>{/if}
						</div>
						<div class="acts">
							{#if l.status === 'drafted' && l.newsId}
								<a class="btn btn-sm btn-signal" href="/admin/news/{l.newsId}">Review draft</a>
							{:else}
								{#if data.links.drafting}
									<button class="btn btn-sm btn-signal" onclick={() => draft(l)} disabled={drafting !== null}>{drafting === l.id ? 'Drafting…' : 'Draft with AI'}</button>
								{/if}
								<a class="btn btn-sm" href="/admin/news/new?lead={l.id}">Write it</a>
							{/if}
							<button class="btn btn-sm" onclick={() => setLink(l, 'passed')}>Pass</button>
						</div>
					</li>
				{/each}
			</ol>
		{:else}
			<p class="muted">No links waiting.</p>
		{/if}
		{#if data.links.done.length}
			<details class="done">
				<summary class="muted">Covered and passed <span class="mono">{data.links.done.length}</span></summary>
				<ul>
					{#each data.links.done as l (l.id)}
						<li>
							<span class="st-l mono">{l.status === 'covered' ? 'Covered' : 'Passed'}</span>
							<a href={l.url} target="_blank" rel="noopener noreferrer">{l.title}</a>
							{#if l.status === 'passed'}<button class="link-btn" onclick={() => setLink(l, 'open')}>Back to the queue</button>{/if}
						</li>
					{/each}
				</ul>
			</details>
		{/if}
	</section>

	<h2 class="stories-h">Stories</h2>
	<div class="bar">
		<div class="seg" role="radiogroup" aria-label="Status">
			{#each ['all', 'draft', 'scheduled', 'published'] as const as f (f)}
				<button role="radio" aria-checked={filter === f} class:on={filter === f} onclick={() => (filter = f)}>{f === 'all' ? 'All' : LABEL[f]} <span class="mono">{count(f)}</span></button>
			{/each}
		</div>
		<div class="seg" role="radiogroup" aria-label="Kind">
			{#each [['all', 'Both'], ['article', 'Articles'], ['brief', 'Briefs']] as const as [k, l] (k)}
				<button role="radio" aria-checked={kind === k} class:on={kind === k} onclick={() => (kind = k)}>{l}</button>
			{/each}
		</div>
	</div>

	{#if shown.length}
		<table class="list">
			<thead><tr><th>Status</th><th>Story</th><th>Section</th><th class="r">Words</th><th>Date</th><th></th></tr></thead>
			<tbody>
				{#each shown as n (n.id)}
					{@const st = stateOf(n)}
					<tr>
						<td><span class="st st-{st}"><i></i>{LABEL[st]}</span></td>
						<td class="t">
							<a href="/admin/news/{n.id}"><span class="k mono">{n.kind === 'article' ? 'Long read' : 'Short'}</span>{n.title}</a>
							{#if n.featured}<span class="feat mono">Lead</span>{/if}
							{#if n.reviewNote}<p class="why">{n.reviewNote}</p>{/if}
						</td>
						<td><span class="sec" style:--tone={NEWS_TONE[n.section]}>{NEWS_SECTIONS[n.section]}</span></td>
						<td class="r mono muted">{n.words || '–'}</td>
						<td class="mono muted">{when(n)}</td>
						<td class="r">{#if st === 'published'}<a class="view" href="/news/{n.slug}" title="Open the published story"><ArrowIcon /></a>{/if}</td>
					</tr>
				{/each}
			</tbody>
		</table>
	{:else}
		<p class="muted empty">{data.items.length ? 'Nothing matches.' : 'No stories yet. Start with an article or a brief.'}</p>
	{/if}
</div>

<style>
	.leads {
		margin: 6px 0 34px;
	}
	.leads h2,
	.stories-h {
		margin: 0 0 6px;
		font-size: 1.05rem;
	}
	.leads h2 .mono {
		margin-left: 4px;
		font-size: 0.75rem;
		color: var(--muted);
	}
	.lede {
		max-width: 80ch;
		margin: 0 0 12px;
		font-size: 0.86rem;
	}
	.problem {
		color: var(--bad);
		font-size: 0.86rem;
	}
	.queue {
		margin: 0;
		padding: 0;
		list-style: none;
		border-top: 1px solid var(--line);
	}
	.queue li {
		display: grid;
		grid-template-columns: 36px minmax(0, 1fr) auto;
		gap: 12px;
		align-items: start;
		padding: 12px 0;
		border-bottom: 1px solid var(--line);
	}
	.votes {
		padding-top: 2px;
		text-align: right;
		font-size: 0.9rem;
		color: var(--ink-2);
	}
	.lt {
		color: var(--ink);
		font-weight: 600;
		text-decoration: none;
	}
	.lt:hover {
		text-decoration: underline;
	}
	.lmeta {
		margin: 3px 0 0;
		font-size: 0.78rem;
	}
	.lmeta a {
		color: inherit;
	}
	.lnote {
		margin: 6px 0 0;
		font-size: 0.85rem;
		color: var(--ink-2);
	}
	.ai {
		margin: 8px 0 0;
		padding: 8px 10px;
		border-radius: 8px;
		background: var(--surface-2);
		font-size: 0.82rem;
		color: var(--ink-2);
	}
	.ai .mono {
		margin-right: 8px;
		font-size: 0.66rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.acts {
		display: flex;
		gap: 6px;
		flex-wrap: wrap;
		justify-content: flex-end;
	}
	.done {
		margin-top: 12px;
		font-size: 0.86rem;
	}
	.done summary {
		cursor: pointer;
	}
	.done ul {
		margin: 8px 0 0;
		padding: 0;
		list-style: none;
		display: grid;
		gap: 6px;
	}
	.done a {
		color: var(--ink-2);
	}
	.st-l {
		display: inline-block;
		width: 64px;
		font-size: 0.7rem;
		color: var(--muted);
	}
	.link-btn {
		margin-left: 8px;
		border: 0;
		background: none;
		color: var(--signal-ink);
		font: inherit;
		font-size: 0.8rem;
		cursor: pointer;
	}
	.bar {
		display: flex;
		flex-wrap: wrap;
		gap: 12px 24px;
		margin: 8px 0 14px;
	}
	.seg {
		display: inline-flex;
		padding: 3px;
		border: 1px solid var(--line);
		border-radius: 9px;
		background: var(--surface-2);
	}
	.seg button {
		padding: 5px 12px;
		border: 0;
		border-radius: 6px;
		background: none;
		color: var(--muted);
		font: inherit;
		font-size: 0.84rem;
		cursor: pointer;
	}
	.seg button.on {
		background: var(--bg);
		color: var(--ink);
		box-shadow: 0 1px 2px rgba(0, 0, 0, 0.08);
	}
	.seg .mono {
		margin-left: 4px;
		font-size: 0.72rem;
		color: var(--muted);
	}
	.list {
		width: 100%;
		border-collapse: collapse;
		font-size: 0.9rem;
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
		padding: 8px 10px 8px 0;
		border-bottom: 1px solid var(--line);
		vertical-align: middle;
	}
	.r {
		text-align: right;
	}
	.muted {
		color: var(--muted);
	}
	td.mono {
		font-size: 0.76rem;
		white-space: nowrap;
	}
	.t a {
		color: var(--ink);
		font-weight: 560;
		text-decoration: none;
	}
	.t a:hover {
		text-decoration: underline;
	}
	.k {
		display: inline-block;
		width: 62px;
		font-size: 0.64rem;
		font-weight: 500;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.why {
		margin: 3px 0 0;
		max-width: 80ch;
		font-size: 0.8rem;
		color: var(--muted);
	}
	.feat {
		margin-left: 8px;
		padding: 2px 6px;
		border-radius: 4px;
		background: var(--signal-soft);
		color: var(--signal-ink);
		font-size: 0.62rem;
		letter-spacing: 0.06em;
		text-transform: uppercase;
	}
	.sec {
		font-size: 0.82rem;
		color: color-mix(in srgb, var(--tone) 85%, var(--ink));
		white-space: nowrap;
	}
	.st {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		font-size: 0.8rem;
		white-space: nowrap;
	}
	.st i {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--muted);
	}
	.st-published i {
		background: var(--ok);
	}
	.st-scheduled i {
		background: var(--signal);
	}
	.st-draft i {
		background: transparent;
		border: 1.5px solid var(--muted);
	}
	.view {
		color: var(--muted);
	}
	.view:hover {
		color: var(--signal-ink);
	}
	.view :global(svg) {
		width: 15px;
		height: 15px;
	}
	.empty {
		padding: 24px 0;
	}
</style>
