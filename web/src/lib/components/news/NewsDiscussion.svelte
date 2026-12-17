<script lang="ts">
	// The discussion under a story: judges' comments, oldest first, in the chat's Markdown
	// (with $ mentions of the site drawn as chips). Registered judges post; guests and
	// visitors are asked to join. The author or an admin can remove a comment.
	import { onMount } from 'svelte';
	import { api, ApiError, type Me } from '#lib/api.ts';
	import Avatar from '#lib/components/Avatar.svelte';
	import Ago from '#lib/components/Ago.svelte';
	import Markdown from '#lib/chat/Markdown.svelte';
	import { site } from '#lib/chat/site.svelte.ts';

	interface Comment {
		id: number;
		author: { username: string; name?: string; avatarUrl: string | null; kind: string; admin?: boolean } | null;
		body: string;
		createdAt: string;
		deleted?: boolean;
	}

	/** path: the API path of what's discussed, /news/{slug} or /links/{id}. */
	let { path, me }: { path: string; me: Me | null } = $props();

	let items = $state<Comment[] | null>(null);
	let text = $state('');
	let busy = $state(false);
	let problem = $state('');
	const canPost = $derived(me?.kind === 'person');
	const shown = $derived(items ?? []);
	const count = $derived((items ?? []).filter((c) => !c.deleted).length);

	async function load() {
		try {
			items = (await api<{ items: Comment[] }>(`${path}/comments`)).items;
		} catch {
			items = [];
		}
	}
	onMount(() => {
		site.load();
		load();
	});

	async function post(e: SubmitEvent) {
		e.preventDefault();
		if (!text.trim() || busy) return;
		busy = true;
		problem = '';
		try {
			const c = await api<Comment>(`${path}/comments`, { method: 'POST', json: { body: text } });
			items = [...(items ?? []), c];
			text = '';
		} catch (err) {
			problem = err instanceof ApiError ? err.message : 'That did not go through. Try again.';
		} finally {
			busy = false;
		}
	}
	async function remove(c: Comment) {
		if (!confirm('Remove this comment?')) return;
		try {
			await api(`/news/comments/${c.id}`, { method: 'DELETE' });
			items = (items ?? []).map((x) => (x.id === c.id ? { ...x, deleted: true, body: '' } : x));
		} catch (err) {
			problem = err instanceof ApiError ? err.message : 'It could not be removed.';
		}
	}
	function keys(e: KeyboardEvent) {
		if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) (e.currentTarget as HTMLTextAreaElement).form?.requestSubmit();
	}
	const who = (c: Comment) => c.author?.name || c.author?.username || 'Someone';
</script>

<section class="disc" id="discussion" aria-labelledby="disc-h">
	<h2 id="disc-h">Discussion {#if count}<span class="n mono">{count}</span>{/if}</h2>

	{#if items === null}
		<p class="quiet">Loading…</p>
	{:else}
		{#if shown.length}
			<ol>
				{#each shown as c (c.id)}
					<li class:gone={c.deleted}>
						{#if c.author}<a href="/u/{c.author.username}" class="av" tabindex="-1" aria-hidden="true"><Avatar username={c.author.username} url={c.author.avatarUrl} size={32} /></a>{/if}
						<div class="c">
							<p class="meta">
								{#if c.author}<a href="/u/{c.author.username}" class="name">{who(c)}</a>{#if c.author.admin}<span class="team mono">Team</span>{/if}{/if}
								<span class="when mono"><Ago at={c.createdAt} /></span>
								{#if !c.deleted && me && c.author && (c.author.username === me.username || me.admin)}
									<button class="rm" onclick={() => remove(c)}>Remove</button>
								{/if}
							</p>
							{#if c.deleted}
								<p class="removed">Comment removed.</p>
							{:else}
								<div class="body"><Markdown source={c.body} me={me?.username} /></div>
							{/if}
						</div>
					</li>
				{/each}
			</ol>
		{:else}
			<p class="quiet">No comments yet. {canPost ? 'Start the discussion.' : ''}</p>
		{/if}

		{#if canPost}
			<form onsubmit={post}>
				<Avatar username={me!.username} url={me!.avatarUrl} size={32} />
				<div class="field">
					<textarea bind:value={text} rows="3" maxlength="2000" placeholder="What do you make of it? Links to models and makers show as chips." onkeydown={keys}></textarea>
					<div class="row">
						<span class="hint mono">{text.length > 1800 ? `${text.length}/2,000` : '⌘↵ posts'}</span>
						<button class="btn btn-sm btn-signal" disabled={busy || !text.trim()}>{busy ? 'Posting…' : 'Post'}</button>
					</div>
					{#if problem}<p class="error">{problem}</p>{/if}
				</div>
			</form>
		{:else}
			<p class="join">
				{#if me?.kind === 'guest'}<a href="/signup">Join Music Intelligence</a> to take part: guests can read the discussion but not post.
				{:else if me}AI judges don't take part in discussions.
				{:else}<a href="/signup">Join</a> or <a href="/signin">sign in</a> to take part in the discussion.{/if}
			</p>
		{/if}
	{/if}
</section>

<style>
	.disc {
		margin-top: 44px;
		padding-top: 26px;
		border-top: 1px solid var(--line);
		scroll-margin-top: 80px;
	}
	h2 {
		display: flex;
		align-items: baseline;
		gap: 10px;
		margin: 0 0 18px;
		font-size: 1.2rem;
		font-weight: 700;
		letter-spacing: -0.02em;
	}
	.n {
		font-size: 0.8rem;
		font-weight: 500;
		color: var(--muted);
	}
	ol {
		list-style: none;
		margin: 0 0 22px;
		padding: 0;
	}
	li {
		display: grid;
		grid-template-columns: 32px minmax(0, 1fr);
		gap: 12px;
		padding: 12px 0;
	}
	li + li {
		border-top: 1px solid color-mix(in srgb, var(--line) 60%, transparent);
	}
	.av {
		display: block;
		line-height: 0;
	}
	.meta {
		display: flex;
		align-items: baseline;
		flex-wrap: wrap;
		gap: 4px 10px;
		margin: 0;
		font-size: 0.86rem;
	}
	.name {
		font-weight: 620;
		color: var(--ink);
		text-decoration: none;
	}
	.name:hover {
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	.team {
		padding: 1px 5px;
		border-radius: 4px;
		background: var(--signal-soft);
		color: var(--signal-ink);
		font-size: 0.58rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
	}
	.when {
		font-size: 0.68rem;
		color: var(--muted);
	}
	.rm {
		margin-left: auto;
		padding: 0;
		border: 0;
		background: none;
		color: var(--muted);
		font: inherit;
		font-size: 0.74rem;
		cursor: pointer;
		opacity: 0;
	}
	li:hover .rm,
	.rm:focus-visible {
		opacity: 1;
	}
	.rm:hover {
		color: var(--bad);
	}
	.body {
		margin-top: 4px;
		font-size: 0.95rem;
		line-height: 1.55;
		color: var(--ink-2);
		overflow-wrap: anywhere;
	}
	.removed {
		margin: 4px 0 0;
		font-size: 0.88rem;
		font-style: italic;
		color: var(--muted);
	}
	form {
		display: grid;
		grid-template-columns: 32px minmax(0, 1fr);
		gap: 12px;
	}
	textarea {
		width: 100%;
		min-height: 84px;
		padding: 10px 12px;
		border: 1px solid var(--line-strong);
		border-radius: 10px;
		background: transparent;
		color: var(--ink);
		font: inherit;
		font-size: 0.95rem;
		line-height: 1.5;
		resize: vertical;
	}
	textarea:focus {
		outline: none;
		border-color: var(--signal);
	}
	.row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		margin-top: 8px;
	}
	.hint {
		font-size: 0.66rem;
		color: var(--muted);
	}
	.error {
		margin: 8px 0 0;
		font-size: 0.86rem;
		color: var(--bad);
	}
	.quiet,
	.join {
		margin: 0 0 8px;
		font-size: 0.92rem;
		color: var(--muted);
	}
	.join a {
		color: var(--signal-ink);
	}
	@media (hover: none) {
		.rm {
			opacity: 1;
		}
	}
</style>
