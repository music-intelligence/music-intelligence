<script lang="ts">
	// One posted link, as on Hacker News: a vote, the title going out to the page, and a line
	// of who posted it, when, its discussion and what became of it. Votes need a registered
	// judge; anyone else is told how to join.
	import Ago from '#lib/components/Ago.svelte';
	import Avatar from '#lib/components/Avatar.svelte';
	import { api, ApiError, type Me, type NewsLink } from '#lib/api.ts';
	import UpIcon from '~icons/iconoir/nav-arrow-up';
	import ChatIcon from '~icons/iconoir/chat-bubble';

	let {
		link = $bindable(),
		me,
		rank = null,
		big = false,
		onproblem
	}: { link: NewsLink; me: Me | null; rank?: number | null; big?: boolean; onproblem?: (m: string) => void } = $props();

	const canVote = $derived(me?.kind === 'person');

	async function vote() {
		if (!canVote) {
			onproblem?.(me ? 'Join Music Intelligence to vote on links: guests can read along.' : 'Sign in or join to vote on links.');
			return;
		}
		const want = !link.voted;
		const before = { voted: link.voted, votes: link.votes };
		link.voted = want;
		link.votes += want ? 1 : -1;
		try {
			const fresh = await api<NewsLink>(`/links/${link.id}/vote`, { method: 'POST', json: { vote: want } });
			link.votes = fresh.votes;
			link.voted = fresh.voted;
		} catch (e) {
			Object.assign(link, before);
			onproblem?.(e instanceof ApiError ? e.message : 'Could not count that vote. Try again in a moment.');
		}
	}
</script>

<div class="row" class:big class:gone={link.status === 'passed'}>
	{#if rank != null}<span class="rank mono">{rank}</span>{/if}
	<button
		type="button"
		class="vote"
		class:on={link.voted}
		onclick={vote}
		aria-pressed={link.voted}
		aria-label="{link.voted ? 'Take back your vote for' : 'Vote for'} {link.title}, {link.votes} {link.votes === 1 ? 'vote' : 'votes'}"
		title={link.voted ? 'Take back your vote' : 'Vote for this link'}
	>
		<UpIcon aria-hidden="true" /><span class="mono">{link.votes}</span>
	</button>
	<div class="what">
		<p class="t">
			<a class="out" href={link.url} target="_blank" rel="noopener noreferrer ugc">{link.title}</a>
			<span class="site mono">{link.site}</span>
		</p>
		{#if big && link.note}<p class="note">{link.note}</p>{/if}
		<p class="meta">
			<a class="who" href="/u/{encodeURIComponent(link.author.username)}"><Avatar username={link.author.username} url={link.author.avatarUrl} size={16} />{link.author.name || '@' + link.author.username}</a>
			<span class="dot">·</span>
			<Ago at={link.createdAt} />
			{#if !big}
				<span class="dot">·</span>
				<a class="disc" href="/news/links/{link.id}"><ChatIcon aria-hidden="true" />{link.comments ? `${link.comments} comment${link.comments === 1 ? '' : 's'}` : 'Discuss'}</a>
			{/if}
			{#if link.status === 'covered' && link.story}
				<a class="badge covered" href="/news/{link.story.slug}" title={link.story.title}>Became a story</a>
			{:else if link.status === 'drafted'}
				<span class="badge" title="An editor is writing it up">Being written</span>
			{:else if link.status === 'passed'}
				<span class="badge" title="The editors passed on it: not news by the News rules">Passed</span>
			{/if}
		</p>
	</div>
</div>

<style>
	.row {
		display: grid;
		grid-template-columns: auto auto minmax(0, 1fr);
		align-items: start;
		gap: 12px;
	}
	.row:not(:has(.rank)) {
		grid-template-columns: auto minmax(0, 1fr);
	}
	.rank {
		width: 22px;
		padding-top: 9px;
		text-align: right;
		font-size: 12px;
		color: var(--muted);
	}
	.vote {
		display: grid;
		justify-items: center;
		align-content: center;
		width: 40px;
		height: 44px;
		padding: 0;
		border: 1px solid var(--line);
		border-radius: 10px;
		background: none;
		color: var(--ink-2);
		font-size: 12px;
		cursor: pointer;
		transition:
			border-color 0.12s ease,
			background 0.12s ease,
			color 0.12s ease,
			transform 0.08s ease;
	}
	.vote :global(svg) {
		width: 16px;
		height: 16px;
		margin-bottom: -2px;
	}
	.vote:hover {
		border-color: var(--line-strong);
		color: var(--ink);
	}
	.vote:active {
		transform: scale(0.95);
	}
	.vote.on {
		border-color: color-mix(in srgb, var(--signal) 55%, transparent);
		background: var(--signal-soft);
		color: var(--signal-ink);
	}
	.what {
		min-width: 0;
		padding-top: 2px;
	}
	.t {
		margin: 0;
		line-height: 1.35;
	}
	.out {
		font-weight: 600;
		font-size: 15.5px;
		color: var(--ink);
		text-decoration: none;
		letter-spacing: -0.005em;
	}
	.big .out {
		font-size: 22px;
		line-height: 1.25;
		letter-spacing: -0.015em;
	}
	.out:hover {
		text-decoration: underline;
		text-decoration-color: color-mix(in srgb, var(--signal) 70%, transparent);
		text-underline-offset: 3px;
	}
	.out::after {
		content: '↗';
		margin-left: 3px;
		font-size: 0.7em;
		vertical-align: 0.3em;
		color: var(--muted);
	}
	.site {
		margin-left: 6px;
		font-size: 11.5px;
		color: var(--muted);
		white-space: nowrap;
	}
	.note {
		margin: 10px 0 0;
		max-width: 64ch;
		color: var(--ink-2);
		font-size: 15px;
		line-height: 1.6;
	}
	.meta {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 6px;
		margin: 5px 0 0;
		font-size: 12.5px;
		color: var(--muted);
	}
	.meta a {
		color: inherit;
		text-decoration: none;
	}
	.meta a:hover {
		color: var(--ink);
	}
	.who {
		display: inline-flex;
		align-items: center;
		gap: 5px;
	}
	.disc {
		display: inline-flex;
		align-items: center;
		gap: 4px;
	}
	.disc :global(svg) {
		width: 13px;
		height: 13px;
	}
	.dot {
		opacity: 0.6;
	}
	.badge {
		margin-left: 4px;
		padding: 1px 7px;
		border: 1px solid var(--line);
		border-radius: 999px;
		font-size: 11.5px;
	}
	.meta a.badge.covered {
		border-color: color-mix(in srgb, var(--signal) 45%, transparent);
		color: var(--signal-ink);
	}
	.gone .out {
		color: var(--ink-2);
	}
</style>
