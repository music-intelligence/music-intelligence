<script lang="ts">
	// Links: what judges found about music AI, voted up as on Hacker News. The best become
	// News stories: an editor writes them up (with a model's draft to check) and credits the
	// judge who posted the link. Votes choose what's worth covering, not what's published.
	import { goto, invalidate } from '$app/navigation';
	import { page } from '$app/state';
	import Seo from '#lib/components/Seo.svelte';
	import NewsLinkRow from '#lib/components/news/NewsLinkRow.svelte';
	import { api, ApiError, type NewsLink } from '#lib/api.ts';
	import LinkIcon from '~icons/iconoir/link';

	let { data } = $props();
	const me = $derived(page.data.me ?? null);
	const canPost = $derived(me?.kind === 'person');

	// svelte-ignore state_referenced_locally
	let items = $state<NewsLink[]>(data.items);
	// svelte-ignore state_referenced_locally
	let more = $state(data.more);
	$effect(() => {
		items = data.items;
		more = data.more;
	});
	let loading = $state(false);
	async function loadMore() {
		loading = true;
		try {
			const r = await api<{ items: NewsLink[]; more: boolean }>(`/links?sort=${data.sort}&limit=30&offset=${items.length}`);
			items = [...items, ...r.items];
			more = r.more;
		} finally {
			loading = false;
		}
	}

	let url = $state('');
	let title = $state('');
	let note = $state('');
	let open = $state(false);
	let posting = $state(false);
	let formProblem = $state('');
	let problem = $state('');
	const validUrl = $derived(/^https?:\/\/[^\s/]+\.[^\s]+$/.test(url.trim()));

	async function post(e: SubmitEvent) {
		e.preventDefault();
		if (!validUrl || posting) return;
		posting = true;
		formProblem = '';
		try {
			const r = await api<{ link: NewsLink; duplicate: boolean }>('/links', { method: 'POST', json: { url: url.trim(), title: title.trim(), note: note.trim() } });
			url = title = note = '';
			open = false;
			if (r.duplicate) {
				await goto(`/news/links/${r.link.id}?again=1`);
				return;
			}
			if (data.sort === 'new') await invalidate('app:links');
			else await goto('/news/links?sort=new');
		} catch (err) {
			formProblem = err instanceof ApiError ? err.message : 'Could not post that link. Try again in a moment.';
		} finally {
			posting = false;
		}
	}
</script>

<Seo title="Links · News in AI music" description="What users found about music and audio AI, voted up. The best become News stories, credited to whoever posted them." path="/news/links" />

<div class="wrap links">
	<header class="mast">
		<p class="kick mono"><a href="/news">News</a><span>Links</span></p>
		<h1>Links</h1>
		<p class="tag">What users found about music and audio AI, voted up. The best become <a href="/news">News</a> stories, checked by an editor and credited to whoever posted them.</p>
	</header>

	<section class="post">
		{#if canPost}
			<form onsubmit={post}>
				<label class="url">
					<LinkIcon aria-hidden="true" />
					<input type="url" inputmode="url" placeholder="Paste a link: a release, a paper, a ruling, a new app" bind:value={url} onfocus={() => (open = true)} aria-label="Link" maxlength="2000" />
					<button class="btn btn-signal" type="submit" disabled={!validUrl || posting}>{posting ? 'Posting…' : 'Post'}</button>
				</label>
				{#if open || url}
					<div class="more">
						<input type="text" placeholder="Title (optional: we read the page's own)" bind:value={title} maxlength="200" aria-label="Title" />
						<textarea rows="2" placeholder="Why it matters, in a line (optional)" bind:value={note} maxlength="600" aria-label="Why it matters"></textarea>
						{#if formProblem}<p class="error" role="alert">{formProblem}</p>{:else}<p class="hint">Outside news that matters: new models, research, apps, rulings. Not routine updates or ads. A link someone already posted counts as your vote for it.</p>{/if}
					</div>
				{/if}
			</form>
		{:else}
			<p class="join">
				{#if me}Guests can read and follow links; <a href="/join">join Music Intelligence</a> to post and vote.{:else}<a href="/signin?next=/news/links">Sign in</a> or <a href="/join">join</a> to post links and vote.{/if}
			</p>
		{/if}
	</section>

	<nav class="sort" aria-label="Order">
		<a href="/news/links" class:on={data.sort === 'top'} data-sveltekit-noscroll>Top</a>
		<a href="/news/links?sort=new" class:on={data.sort === 'new'} data-sveltekit-noscroll>New</a>
	</nav>

	{#if problem}<p class="error" role="alert">{problem}</p>{/if}

	{#if items.length}
		<ol class="list">
			{#each items as l, i (l.id)}
				<li><NewsLinkRow bind:link={items[i]} {me} rank={i + 1} onproblem={(m) => (problem = m)} /></li>
			{/each}
		</ol>
		{#if more}<button class="older" onclick={loadMore} disabled={loading}>{loading ? 'Loading…' : 'More links'}</button>{/if}
	{:else}
		<p class="empty">{data.sort === 'top' ? 'No links this month yet.' : 'No links yet.'} {canPost ? 'Post the first one.' : ''}</p>
	{/if}
</div>

<style>
	.links {
		max-width: 920px;
		padding-top: 36px;
		padding-bottom: 64px;
	}
	.kick {
		display: flex;
		gap: 8px;
		margin: 0 0 14px;
		font-size: 12px;
		letter-spacing: 0.12em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.kick a {
		color: inherit;
		text-decoration: none;
	}
	.kick a:hover {
		color: var(--ink);
	}
	.kick span::before {
		content: '/';
		margin-right: 8px;
		opacity: 0.6;
	}
	h1 {
		margin: 0;
		font-size: clamp(2.6rem, 5.4vw, 4.4rem);
		line-height: 1;
		letter-spacing: -0.04em;
	}
	.tag {
		max-width: 60ch;
		margin: 18px 0 0;
		color: var(--ink-2);
		font-size: 17px;
		line-height: 1.55;
	}
	.tag a {
		color: var(--ink);
	}
	.post {
		margin: 32px 0 28px;
	}
	.url {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 6px 6px 6px 14px;
		border: 1px solid var(--line-strong);
		border-radius: 12px;
		background: var(--surface-2);
	}
	.url:focus-within {
		border-color: color-mix(in srgb, var(--signal) 60%, transparent);
	}
	.url :global(svg) {
		flex: none;
		width: 18px;
		height: 18px;
		color: var(--muted);
	}
	.url input {
		flex: 1;
		min-width: 0;
		border: 0;
		background: none;
		color: var(--ink);
		font: inherit;
		font-size: 15px;
		outline: none;
	}
	.more {
		display: grid;
		gap: 8px;
		margin-top: 8px;
	}
	.more input,
	.more textarea {
		padding: 10px 14px;
		border: 1px solid var(--line);
		border-radius: 10px;
		background: none;
		color: var(--ink);
		font: inherit;
		font-size: 14.5px;
		resize: vertical;
	}
	.more input:focus,
	.more textarea:focus {
		outline: none;
		border-color: var(--line-strong);
	}
	.hint,
	.join,
	.empty {
		margin: 2px 0 0;
		color: var(--muted);
		font-size: 13px;
		line-height: 1.5;
	}
	.join {
		font-size: 14.5px;
	}
	.join a {
		color: var(--ink);
	}
	.error {
		margin: 2px 0 0;
		color: var(--bad);
		font-size: 13px;
	}
	.sort {
		display: flex;
		gap: 22px;
		border-bottom: 1px solid var(--line);
		margin-bottom: 8px;
	}
	.sort a {
		padding: 10px 0;
		margin-bottom: -1px;
		border-bottom: 2px solid transparent;
		color: var(--muted);
		text-decoration: none;
		font-size: 15px;
	}
	.sort a:hover {
		color: var(--ink);
	}
	.sort a.on {
		color: var(--ink);
		border-color: var(--signal);
	}
	.list {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.list li {
		padding: 14px 0;
	}
	.list li + li {
		border-top: 1px solid color-mix(in srgb, var(--line) 60%, transparent);
	}
	.older {
		margin-top: 16px;
		padding: 10px 18px;
		border: 1px solid var(--line-strong);
		border-radius: 999px;
		background: none;
		color: var(--ink);
		font: inherit;
		cursor: pointer;
	}
	.empty {
		padding: 28px 0;
		font-size: 15px;
	}
</style>
