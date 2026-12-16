<script lang="ts">
	// Ideas: what people would like Music Intelligence to build next. Post one, upvote others;
	// the Music Intelligence team marks what is planned, in progress or done (ideas.go).
	import { invalidate } from '$app/navigation';
	import { page } from '$app/state';
	import Seo from '#lib/components/Seo.svelte';
	import Ago from '#lib/components/Ago.svelte';
	import Avatar from '#lib/components/Avatar.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import { api, ApiError, IDEA_AREAS, IDEA_STATUS, type Idea, type IdeaArea, type IdeaStatus } from '#lib/api.ts';
	import UpIcon from '~icons/iconoir/nav-arrow-up';
	import SearchIcon from '~icons/iconoir/search';
	import BulbIcon from '~icons/iconoir/light-bulb';

	let { data } = $props();
	// svelte-ignore state_referenced_locally
	let ideas = $state<Idea[]>(data.ideas);
	$effect(() => {
		ideas = data.ideas;
	});
	const me = $derived(page.data.me as { username: string; admin?: boolean; kind?: string } | null | undefined);
	const admin = $derived(!!me?.admin);

	const AREAS = Object.keys(IDEA_AREAS) as IdeaArea[];
	const STATUSES = Object.keys(IDEA_STATUS) as IdeaStatus[];

	// ── The list: sort, filters, search ───────────────────────────
	type Sort = 'top' | 'new';
	let sort = $state<Sort>('top');
	let status = $state<IdeaStatus | 'all' | 'active'>('active');
	let area = $state<IdeaArea | 'all'>('all');
	let q = $state('');

	const words = (s: string) => s.toLowerCase().normalize('NFKD').replace(/[̀-ͯ]/g, '').match(/[a-z0-9]+/g) ?? [];
	const matches = (i: Idea, query: string) => {
		const want = words(query);
		if (!want.length) return true;
		const have = words(`${i.title} ${i.body} ${IDEA_AREAS[i.area]}`).join(' ');
		return want.every((w) => have.includes(w));
	};
	const inStatus = (i: Idea, s: typeof status) => s === 'all' || (s === 'active' ? i.status !== 'done' && i.status !== 'declined' : i.status === s);
	const statusCount = (s: typeof status) => ideas.filter((i) => inStatus(i, s) && (area === 'all' || i.area === area)).length;

	const shown = $derived(
		ideas
			.filter((i) => inStatus(i, status) && (area === 'all' || i.area === area) && matches(i, q))
			.sort((a, b) => (sort === 'top' ? b.votes - a.votes || +new Date(b.createdAt) - +new Date(a.createdAt) : +new Date(b.createdAt) - +new Date(a.createdAt)))
	);
	const planned = $derived(ideas.filter((i) => i.status === 'planned' || i.status === 'building').length);
	const done = $derived(ideas.filter((i) => i.status === 'done').length);
	const top = $derived([...ideas].filter((i) => i.status !== 'done' && i.status !== 'declined').sort((a, b) => b.votes - a.votes)[0]);

	// ── Signing in on the way: a first idea or vote starts a guest account, as a first battle does ──
	async function ensureUser() {
		if (me) return;
		await api('/guest', { method: 'POST' });
		await invalidate('app:me');
	}

	// ── Voting (optimistic) ──────────────────────────────────────
	let problem = $state('');
	let busy = $state<Set<number>>(new Set());
	async function vote(i: Idea) {
		if (busy.has(i.id)) return;
		problem = '';
		busy = new Set([...busy, i.id]);
		const want = !i.voted;
		const before = { voted: i.voted, votes: i.votes };
		i.voted = want;
		i.votes += want ? 1 : -1;
		try {
			await ensureUser();
			const fresh = await api<Idea>(`/ideas/${i.id}/vote`, { method: 'POST', json: { vote: want } });
			Object.assign(i, fresh);
		} catch (e) {
			Object.assign(i, before);
			problem = e instanceof ApiError ? e.message : 'Could not count that vote. Try again in a moment.';
		} finally {
			busy = new Set([...busy].filter((x) => x !== i.id));
		}
	}

	// ── Posting ──────────────────────────────────────────────────
	let title = $state('');
	let body = $state('');
	let newArea = $state<IdeaArea | ''>('');
	let posting = $state(false);
	let formProblem = $state('');
	let open = $state(false);
	let highlight = $state<number | null>(null);
	const titleLen = $derived([...title.trim()].length);
	const ready = $derived(titleLen >= 4 && titleLen <= 100 && newArea !== '' && [...body].length <= 2000);
	// Ideas like the one being written, so a vote can go there instead of a second copy.
	const similar = $derived(
		words(title).filter((w) => w.length > 3).length
			? ideas
					.map((i) => {
						const t = new Set(words(i.title));
						const hits = words(title).filter((w) => w.length > 3 && t.has(w)).length;
						return { i, hits };
					})
					.filter((x) => x.hits > 0)
					.sort((a, b) => b.hits - a.hits || b.i.votes - a.i.votes)
					.slice(0, 3)
					.map((x) => x.i)
			: []
	);

	function show(id: number) {
		sort = 'new';
		status = 'all';
		area = 'all';
		q = '';
		highlight = id;
		requestAnimationFrame(() => document.getElementById(`idea-${id}`)?.scrollIntoView({ behavior: 'smooth', block: 'center' }));
		setTimeout(() => (highlight = highlight === id ? null : highlight), 2600);
	}

	async function post(e: SubmitEvent) {
		e.preventDefault();
		if (!ready || posting) return;
		posting = true;
		formProblem = '';
		try {
			await ensureUser();
			const made = await api<Idea>('/ideas', { method: 'POST', json: { title, body, area: newArea } });
			ideas = [made, ...ideas];
			title = body = '';
			newArea = '';
			open = false;
			show(made.id);
		} catch (err) {
			if (err instanceof ApiError && err.code === 'duplicate') {
				formProblem = err.message;
				const dup = ideas.find((i) => i.title.toLowerCase() === title.trim().toLowerCase());
				if (dup) show(dup.id);
			} else formProblem = err instanceof ApiError ? err.message : 'Could not post the idea. Try again in a moment.';
		} finally {
			posting = false;
		}
	}

	// ── Your own idea, and the team's tools ───────────────────────
	let expanded = $state<Set<number>>(new Set());
	const long = (i: Idea) => i.body.length > 280 || i.body.split('\n').length > 4;
	const toggle = (id: number) => (expanded = expanded.has(id) ? new Set([...expanded].filter((x) => x !== id)) : new Set([...expanded, id]));

	async function setStatus(i: Idea, s: string) {
		try {
			Object.assign(i, await api<Idea>(`/ideas/${i.id}`, { method: 'PATCH', json: { status: s } }));
		} catch (e) {
			problem = e instanceof ApiError ? e.message : 'Could not change the status.';
		}
	}
	let noting = $state<number | null>(null);
	let noteText = $state('');
	async function saveNote(i: Idea) {
		try {
			Object.assign(i, await api<Idea>(`/ideas/${i.id}`, { method: 'PATCH', json: { note: noteText } }));
			noting = null;
		} catch (e) {
			problem = e instanceof ApiError ? e.message : 'Could not save the note.';
		}
	}
	let confirmDel = $state<number | null>(null);
	async function remove(i: Idea) {
		try {
			await api(`/ideas/${i.id}`, { method: 'DELETE' });
			ideas = ideas.filter((x) => x.id !== i.id);
		} catch (e) {
			problem = e instanceof ApiError ? e.message : 'Could not remove it.';
		}
		confirmDel = null;
	}
	const mayRemove = (i: Idea) => admin || (i.mine && i.votes <= 1);
	const focus = (el: HTMLElement) => el.focus();
</script>

<Seo title="Ideas" description="What should Music Intelligence build next? Share an idea, upvote the ones you want, and see what is planned, in progress and done." />

<div class="wrap d-page">
	<header class="d-hero">
		<div>
			<p class="d-kicker"><a href="/judges">Community</a><span>Ideas</span></p>
			<h1 class="ih1">What should we build next?</h1>
			<p class="d-desc">Vote for what you'd use, and share an idea if it isn't here yet. The most wanted rise to the top, and the Music Intelligence team marks what is planned, in progress and done.</p>
		</div>
		<div class="d-verdict">
			<span class="d-v-k">Most wanted</span>
			{#if top}
				<button type="button" class="d-v-place topidea" onclick={() => show(top.id)}><b>{top.title}</b></button>
				<span class="d-v-sub">{top.votes} {top.votes === 1 ? 'vote' : 'votes'} · {ideas.length} {ideas.length === 1 ? 'idea' : 'ideas'}, {planned} planned, {done} done</span>
			{:else}
				<span class="d-v-place"><b>Nothing yet</b></span>
				<span class="d-v-sub">Yours can be the first.</span>
			{/if}
		</div>
	</header>

	<section class="d-sec" id="share">
		<header class="d-head"><p class="n">01</p><h2>Share an idea</h2><p class="aside">{me ? `As @${me.username}` : 'No account needed to start'}</p></header>
		<form class="compose" onsubmit={post}>
			<label class="title-field">
				<BulbIcon aria-hidden="true" />
				<input
					type="text"
					placeholder="One line: what would you like Music Intelligence to do?"
					bind:value={title}
					onfocus={() => (open = true)}
					maxlength="120"
					aria-label="Idea title"
				/>
				{#if titleLen > 80}<span class="count mono" class:bad={titleLen > 100}>{100 - titleLen}</span>{/if}
			</label>

			{#if similar.length && open}
				<div class="similar">
					<span class="lab mono">Already here?</span>
					{#each similar as s (s.id)}
						<button type="button" onclick={() => show(s.id)}><span class="sv mono">{s.votes}</span>{s.title}</button>
					{/each}
				</div>
			{/if}

			{#if open || title}
				<div class="more">
					<div class="d-filter" role="radiogroup" aria-label="What it's about">
						<span class="lab">About</span>
						{#each AREAS as a (a)}
							<button type="button" role="radio" aria-checked={newArea === a} data-state={newArea === a ? 'on' : 'off'} onclick={() => (newArea = a)}>{IDEA_AREAS[a]}</button>
						{/each}
					</div>
					<textarea rows="4" placeholder="Why would it help, and how would you use it? (optional)" bind:value={body} maxlength="2100" aria-label="Description"></textarea>
					<div class="send">
						{#if formProblem}<p class="error">{formProblem}</p>{:else}<p class="hint">{me ? 'Your idea starts with your vote.' : 'Posting starts a guest account on this device, as a first battle does.'}</p>{/if}
						<button type="button" class="d-link quiet" onclick={() => ((open = false), (title = body = ''), (newArea = ''), (formProblem = ''))}>Cancel</button>
						<button class="btn btn-signal" type="submit" disabled={!ready || posting}>{posting ? 'Posting…' : 'Post idea'}</button>
					</div>
				</div>
			{/if}
		</form>
	</section>

	<section class="d-sec" id="all">
		<header class="d-head"><p class="n">02</p><h2>All ideas</h2><p class="aside"><b>{shown.length}</b> of {ideas.length}</p></header>

		<div class="controls">
			<div class="d-filter" role="group" aria-label="Order">
				<button type="button" aria-pressed={sort === 'top'} onclick={() => (sort = 'top')}>Most votes</button>
				<button type="button" aria-pressed={sort === 'new'} onclick={() => (sort = 'new')}>Newest</button>
			</div>
			<label class="search">
				<SearchIcon aria-hidden="true" />
				<input type="text" role="searchbox" placeholder="Search ideas" bind:value={q} aria-label="Search ideas" />
			</label>
			<div class="d-quiet">
				<Select label="About" value={area} options={[{ value: 'all', label: 'Everything' }, ...AREAS.map((a) => ({ value: a, label: IDEA_AREAS[a] }))]} onchange={(v) => (area = v as typeof area)} />
			</div>
		</div>
		<div class="d-filter statuses" role="group" aria-label="Status">
			<button type="button" aria-pressed={status === 'active'} onclick={() => (status = 'active')}>Open & planned<span class="n">{statusCount('active')}</span></button>
			{#each STATUSES as s (s)}
				<button type="button" aria-pressed={status === s} disabled={!statusCount(s)} onclick={() => (status = s)}>{IDEA_STATUS[s]}<span class="n">{statusCount(s)}</span></button>
			{/each}
			<button type="button" aria-pressed={status === 'all'} onclick={() => (status = 'all')}>All<span class="n">{statusCount('all')}</span></button>
		</div>

		{#if problem}<p class="error top-problem" role="alert">{problem}</p>{/if}

		{#if shown.length}
			<ol class="ideas">
				{#each shown as i (i.id)}
					<li class="idea" id="idea-{i.id}" class:hl={highlight === i.id} class:closed={i.status === 'done' || i.status === 'declined'}>
						<button
							type="button"
							class="vote"
							class:on={i.voted}
							onclick={() => vote(i)}
							aria-pressed={i.voted}
							aria-label="{i.voted ? 'Take back your vote for' : 'Vote for'} {i.title}, {i.votes} {i.votes === 1 ? 'vote' : 'votes'}"
							title={i.voted ? 'Take back your vote' : 'Vote for this'}
						>
							<UpIcon aria-hidden="true" /><span class="vn mono">{i.votes}</span>
						</button>
						<div class="what">
							<h3>{i.title}</h3>
							{#if i.body}
								<p class="body" class:clamp={long(i) && !expanded.has(i.id)}>{i.body}</p>
								{#if long(i)}<button type="button" class="more-t" onclick={() => toggle(i.id)}>{expanded.has(i.id) ? 'Less' : 'More'}</button>{/if}
							{/if}
							{#if i.note}
								<p class="note"><span class="nk mono" title="A note from the Music Intelligence team">Team</span>{i.note}</p>
							{/if}
							<p class="meta">
								<span class="st st-{i.status}">{IDEA_STATUS[i.status]}</span>
								<span class="dot">·</span>
								<button type="button" class="area-l" onclick={() => (area = i.area)}>{IDEA_AREAS[i.area]}</button>
								<span class="dot">·</span>
								<a class="who" href="/u/{encodeURIComponent(i.author.username)}"
									><Avatar username={i.author.username} url={i.author.avatarUrl} size={18} />{i.author.name || '@' + i.author.username}</a
								>
								<span class="dot">·</span>
								<Ago at={i.createdAt} />
								{#if i.mine}<span class="mine mono">Yours</span>{/if}
								{#if mayRemove(i)}
									{#if confirmDel === i.id}
										<button type="button" class="act danger" onclick={() => remove(i)}>Remove it?</button>
										<button type="button" class="act" onclick={() => (confirmDel = null)}>Keep</button>
									{:else}
										<button type="button" class="act" onclick={() => (confirmDel = i.id)}>Remove</button>
									{/if}
								{/if}
							</p>
							{#if admin}
								<div class="team">
									<span class="lab mono">Team</span>
									<select value={i.status} onchange={(e) => setStatus(i, e.currentTarget.value)} aria-label="Status of {i.title}">
										{#each STATUSES as s (s)}<option value={s}>{IDEA_STATUS[s]}</option>{/each}
									</select>
									{#if noting === i.id}
										<input type="text" bind:value={noteText} placeholder="A short note shown under the idea" aria-label="Team note" use:focus onkeydown={(e) => e.key === 'Enter' && saveNote(i)} />
										<button type="button" class="act" onclick={() => saveNote(i)}>Save</button>
										<button type="button" class="act" onclick={() => (noting = null)}>Cancel</button>
									{:else}
										<button type="button" class="act" onclick={() => ((noting = i.id), (noteText = i.note ?? ''))}>{i.note ? 'Edit note' : 'Add note'}</button>
									{/if}
								</div>
							{/if}
						</div>
					</li>
				{/each}
			</ol>
		{:else}
			<p class="empty">
				{#if ideas.length}No ideas match. <button type="button" class="d-link" onclick={() => ((q = ''), (area = 'all'), (status = 'all'))}>Show every idea</button>
				{:else}No ideas yet. Be the first to share one above.{/if}
			</p>
		{/if}
	</section>
</div>

<style>
	.ih1 {
		margin: 0;
		font-size: clamp(2.4rem, 5vw, 3.9rem);
		letter-spacing: -0.03em;
	}
	.topidea {
		padding: 0;
		border: 0;
		background: none;
		color: inherit;
		font: inherit;
		text-align: left;
		cursor: pointer;
	}
	.topidea:hover b {
		color: var(--signal-ink);
	}

	/* ── Share an idea: an open form on hairlines ── */
	.compose {
		display: grid;
		gap: 16px;
		max-width: 860px;
	}
	.title-field {
		display: flex;
		align-items: center;
		gap: 12px;
		margin: 0;
		padding-bottom: 8px;
		border-bottom: 1px solid var(--line-strong);
		color: var(--muted);
		font-weight: 400;
		transition: border-color var(--dur-2) ease;
	}
	.title-field:focus-within {
		border-bottom-color: var(--signal);
		color: var(--signal-ink);
	}
	.title-field :global(svg) {
		width: 22px;
		height: 22px;
		flex: none;
	}
	.title-field input {
		flex: 1;
		min-width: 0;
		padding: 6px 0;
		border: 0;
		border-radius: 0;
		background: none;
		box-shadow: none;
		font-size: 1.2rem;
		font-weight: 500;
		color: var(--ink);
	}
	.title-field input:focus {
		box-shadow: none;
	}
	.count {
		font-size: 0.75rem;
		color: var(--muted);
	}
	.count.bad {
		color: var(--bad);
	}
	.similar {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 4px 16px;
		animation: rise-in var(--dur-2) var(--ease-out);
	}
	.similar .lab,
	.team .lab {
		font-size: 0.66rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.similar button {
		display: inline-flex;
		align-items: baseline;
		gap: 6px;
		padding: 2px 0;
		border: 0;
		background: none;
		color: var(--ink-2);
		font: inherit;
		font-size: 0.9rem;
		cursor: pointer;
		text-decoration: underline;
		text-decoration-color: var(--line-strong);
		text-underline-offset: 3px;
	}
	.similar button:hover {
		color: var(--ink);
		text-decoration-color: var(--signal);
	}
	.sv {
		font-size: 0.72rem;
		color: var(--signal-ink);
	}
	.more {
		display: grid;
		gap: 16px;
		animation: rise-in var(--dur-3) var(--ease-out);
	}
	.more textarea {
		min-height: 110px;
		resize: vertical;
		background: transparent;
	}
	.send {
		display: flex;
		align-items: center;
		gap: 18px;
	}
	.send p {
		margin: 0 auto 0 0;
	}

	/* ── All ideas ── */
	.controls {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 16px 32px;
		margin-bottom: 18px;
	}
	.search {
		display: flex;
		align-items: center;
		gap: 8px;
		flex: 1 1 240px;
		min-width: 200px;
		margin: 0;
		padding-bottom: 6px;
		border-bottom: 1px solid var(--line-strong);
		color: var(--muted);
		font-weight: 400;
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
		padding: 4px 0;
		border: 0;
		border-radius: 0;
		background: none;
		box-shadow: none;
		font-size: 0.95rem;
	}
	.statuses {
		margin-bottom: 8px;
	}
	.top-problem {
		margin: 12px 0;
	}

	.ideas {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.idea {
		display: grid;
		grid-template-columns: 56px minmax(0, 1fr);
		gap: 20px;
		padding: 22px 0 20px;
		border-top: 1px solid var(--line);
		scroll-margin-top: 90px;
		transition: background var(--dur-3) ease;
	}
	.idea.hl {
		background: linear-gradient(to right, transparent, var(--signal-soft) 8%, var(--signal-soft) 92%, transparent);
	}
	.idea.closed h3 {
		color: var(--ink-2);
	}

	/* The vote: an arrow over the count, tinted once it's yours. */
	.vote {
		display: grid;
		justify-items: center;
		align-content: center;
		gap: 0;
		width: 56px;
		height: 64px;
		padding: 0;
		border: 1px solid var(--line-strong);
		border-radius: 12px;
		background: none;
		color: var(--ink-2);
		cursor: pointer;
		transition:
			border-color var(--dur-1) ease,
			background var(--dur-1) ease,
			color var(--dur-1) ease,
			transform 0.08s ease;
	}
	.vote :global(svg) {
		width: 20px;
		height: 20px;
		transition: translate var(--dur-2) var(--ease-out);
	}
	.vote:hover {
		border-color: var(--signal);
		color: var(--ink);
	}
	.vote:hover :global(svg) {
		translate: 0 -2px;
	}
	.vote:active {
		transform: scale(0.95);
	}
	.vote.on {
		border-color: var(--signal);
		background: var(--signal-soft);
		color: var(--signal-ink);
	}
	.vn {
		font-size: 1.05rem;
		font-weight: 600;
		color: var(--ink);
		font-variant-numeric: tabular-nums;
	}
	.vote.on .vn {
		color: var(--signal-ink);
	}

	.what h3 {
		margin: 2px 0 0;
		font-size: 1.12rem;
		font-weight: 650;
		letter-spacing: -0.01em;
	}
	.body {
		margin: 6px 0 0;
		max-width: 76ch;
		color: var(--ink-2);
		line-height: 1.55;
		white-space: pre-line;
		overflow-wrap: anywhere;
	}
	.body.clamp {
		display: -webkit-box;
		-webkit-line-clamp: 3;
		line-clamp: 3;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
	.more-t {
		margin-top: 2px;
		padding: 0;
		border: 0;
		background: none;
		color: var(--signal-ink);
		font: inherit;
		font-size: 0.88rem;
		cursor: pointer;
	}
	.note {
		margin: 12px 0 0;
		max-width: 76ch;
		padding: 2px 0 2px 14px;
		border-left: 2px solid var(--signal);
		color: var(--ink);
		white-space: pre-line;
	}
	.nk {
		display: block;
		margin-bottom: 2px;
		font-size: 0.64rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--signal-ink);
	}
	.meta {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 4px 8px;
		margin: 12px 0 0;
		font-size: 0.84rem;
		color: var(--muted);
	}
	.dot {
		opacity: 0.6;
	}
	/* Status as a plain word in its colour. */
	.st {
		font-weight: 600;
	}
	.st-open {
		color: var(--ink-2);
	}
	.st-planned {
		color: var(--signal-ink);
	}
	.st-building {
		color: var(--create);
	}
	.st-done {
		color: var(--ok);
	}
	.st-declined {
		color: var(--muted);
		font-weight: 500;
	}
	.area-l,
	.act {
		padding: 0;
		border: 0;
		background: none;
		color: inherit;
		font: inherit;
		cursor: pointer;
	}
	.area-l:hover,
	.act:hover {
		color: var(--ink);
	}
	.act {
		margin-left: 4px;
		text-decoration: underline;
		text-decoration-color: var(--line-strong);
		text-underline-offset: 3px;
	}
	.act.danger {
		color: var(--bad);
	}
	.who {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		color: var(--ink-2);
		text-decoration: none;
	}
	.who:hover {
		color: var(--ink);
	}
	.mine {
		margin-left: 4px;
		font-size: 0.64rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--signal-ink);
	}
	.team {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px 12px;
		margin-top: 12px;
		padding-top: 10px;
		border-top: 1px dashed var(--line);
		font-size: 0.84rem;
	}
	.team select,
	.team input {
		width: auto;
		min-width: 0;
		padding: 4px 8px;
		border: 1px solid var(--line-strong);
		border-radius: 7px;
		background: var(--bg);
		color: var(--ink);
		font: inherit;
		font-size: 0.84rem;
	}
	.team input {
		flex: 1 1 240px;
	}
	.empty {
		padding: 28px 0;
		border-top: 1px solid var(--line);
		color: var(--muted);
	}

	@media (max-width: 700px) {
		.idea {
			grid-template-columns: 46px minmax(0, 1fr);
			gap: 14px;
		}
		.vote {
			width: 46px;
			height: 56px;
		}
		.send {
			flex-wrap: wrap;
		}
		.send p {
			flex-basis: 100%;
		}
	}
</style>
