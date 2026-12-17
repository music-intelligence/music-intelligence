<script lang="ts">
	// One posted link: its vote, the poster's note, what became of it, and its discussion.
	import { page } from '$app/state';
	import Seo from '#lib/components/Seo.svelte';
	import NewsLinkRow from '#lib/components/news/NewsLinkRow.svelte';
	import NewsDiscussion from '#lib/components/news/NewsDiscussion.svelte';
	import type { NewsLink } from '#lib/api.ts';

	let { data } = $props();
	const me = $derived(page.data.me ?? null);
	// svelte-ignore state_referenced_locally
	let link = $state<NewsLink>(data.link);
	$effect(() => {
		link = data.link;
	});
	let problem = $state('');
	const again = $derived(page.url.searchParams.has('again'));
</script>

<Seo title="{link.title} · Links" description={link.note || `Posted by @${link.author.username} for News in AI music.`} path="/news/links/{link.id}" />

<div class="wrap one">
	<p class="kick mono"><a href="/news">News</a><a href="/news/links">Links</a></p>
	{#if again}<p class="again">Someone posted this already: it has your vote now.</p>{/if}
	<NewsLinkRow bind:link {me} big onproblem={(m) => (problem = m)} />
	{#if problem}<p class="error" role="alert">{problem}</p>{/if}
	{#if link.story}
		<p class="became">It became a story: <a href="/news/{link.story.slug}">{link.story.title}</a></p>
	{/if}
	<NewsDiscussion path="/links/{link.id}" {me} />
</div>

<style>
	.one {
		max-width: 820px;
		padding-top: 36px;
		padding-bottom: 64px;
	}
	.kick {
		display: flex;
		gap: 8px;
		margin: 0 0 22px;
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
	.kick a + a::before {
		content: '/';
		margin-right: 8px;
		opacity: 0.6;
	}
	.again {
		margin: 0 0 18px;
		padding: 10px 14px;
		border-radius: 10px;
		background: var(--signal-soft);
		color: var(--signal-ink);
		font-size: 14px;
	}
	.became {
		margin: 22px 0 0;
		color: var(--ink-2);
	}
	.became a {
		color: var(--ink);
		font-weight: 600;
	}
	.error {
		color: var(--bad);
		font-size: 13px;
	}
</style>
