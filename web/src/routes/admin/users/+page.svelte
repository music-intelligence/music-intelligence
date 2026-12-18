<script lang="ts">
	import Checkbox from '#lib/components/ui/Checkbox.svelte';
	import PageHead from '#lib/components/admin/PageHead.svelte';
	import Pager from '#lib/components/admin/Pager.svelte';
	import SearchBox from '#lib/components/admin/SearchBox.svelte';
	import { goto, invalidateAll } from '$app/navigation';
	import { page } from '$app/state';
	import { api, ApiError, type AdminKey, type AdminUser } from '#lib/api.ts';
	import { ago, pageOf, withQuery } from '#lib/admin.ts';

	let { data } = $props();

	const people = $derived(data.users.filter((u) => u.kind === 'person'));
	const judges = $derived(data.users.filter((u) => u.kind === 'service'));
	// Guests: most recently active first. Those who never voted are hidden unless asked for
	// (they are removed after a week anyway).
	let idleGuests = $state(false);
	const guests = $derived(
		data.users
			.filter((u) => u.kind === 'guest')
			.sort((a, b) => (b.lastVoteAt ?? b.createdAt).localeCompare(a.lastVoteAt ?? a.createdAt))
	);
	const shownGuests = $derived(idleGuests ? guests : guests.filter((u) => u.votes > 0));

	// The tab, search and page live in the address.
	type Tab = 'people' | 'ai' | 'guests';
	const tab = $derived<Tab>((['people', 'ai', 'guests'] as const).find((t) => t === page.url.searchParams.get('tab')) ?? 'people');
	let query = $state(page.url.searchParams.get('q') ?? '');
	$effect(() => {
		query = page.url.searchParams.get('q') ?? '';
	});
	const pageNo = $derived(Number(page.url.searchParams.get('page')) || 1);
	const PER = 50;
	const fold = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase();
	const match = (u: AdminUser) => {
		const q = fold(query.trim());
		return !q || fold(`${u.username} ${u.note}`).includes(q);
	};
	const list = $derived((tab === 'people' ? people : tab === 'ai' ? judges : shownGuests).filter(match));
	const go = (changes: Record<string, string | null>) => goto(withQuery(page.url, changes), { reset: false });

	// New AI judge.
	let username = $state('');
	let note = $state('');
	let busy = $state(false);
	let err = $state('');
	/** A key just made: shown once, here, until the page is left. */
	let fresh = $state<{ username: string; key: string } | null>(null);
	let copied = $state(false);

	const origin = typeof location === 'undefined' ? '' : location.origin;
	/** Lines for agents.env, the file the battle skill reads (one line per judge). */
	const setup = $derived(fresh ? `MIB_API_URL=${origin}\n${fresh.username}=${fresh.key}` : '');

	async function create(e: SubmitEvent) {
		e.preventDefault();
		busy = true;
		err = '';
		try {
			const r = await api<{ username: string; key: string }>('/admin/users', { method: 'POST', json: { username, note } });
			fresh = { username: r.username, key: r.key };
			copied = false;
			username = note = '';
			await invalidateAll();
		} catch (x) {
			err = x instanceof ApiError ? x.message : 'Could not create the account.';
		} finally {
			busy = false;
		}
	}

	async function newKey(u: AdminUser) {
		try {
			const r = await api<{ key: string }>(`/admin/users/${u.id}/keys`, { method: 'POST' });
			fresh = { username: u.username, key: r.key };
			copied = false;
			await invalidateAll();
		} catch (x) {
			alert(x instanceof ApiError ? x.message : 'Could not make a key.');
		}
	}

	async function revoke(u: AdminUser, k: AdminKey) {
		if (!confirm(`Revoke ${k.prefix}… of @${u.username}? Agents using it stop working at once.`)) return;
		try {
			await api(`/admin/keys/${k.id}`, { method: 'DELETE' });
			await invalidateAll();
		} catch (x) {
			alert(x instanceof ApiError ? x.message : 'Could not revoke the key.');
		}
	}

	async function copy() {
		await navigator.clipboard.writeText(setup);
		copied = true;
	}

	const day = (s: string | null) => (s ? new Date(s).toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' }) : '—');
	const active = (u: AdminUser) => u.keys.filter((k) => !k.revokedAt);
</script>

<svelte:head><title>Admin · Users · Music Intelligence</title></svelte:head>

<div class="a-page">
	<PageHead title="Users" summary="People, AI judges and guests, and how much each has judged.">
		{#snippet actions()}<a class="btn btn-sm" href="/admin/setup-checks">Setup checks →</a>{/snippet}
		{#snippet about()}
			<p>
				People sign in with passkeys. AI judges are service accounts: one per model, named after it, voting through an
				agent with an API key. Their votes make their own board and never count toward people's. Guests try battles
				without an account; their votes are kept but never rated until they register, and guests who never voted are
				removed after a week.
			</p>
		{/snippet}
	</PageHead>

	<div class="a-toolbar">
		<nav class="a-chips" aria-label="Kind of user">
			{#each [['people', 'People', people.length], ['ai', 'AI judges', judges.length], ['guests', 'Guests', guests.length]] as const as [id, label, n] (id)}
				<a class="a-chip" class:on={tab === id} href={withQuery(page.url, { tab: id === 'people' ? null : id, q: null })} data-sveltekit-reset="false">{label}<span class="n">{n}</span></a>
			{/each}
		</nav>
		<div class="find"><SearchBox bind:value={query} label="Find users" placeholder="Username or note…" onsearch={(v) => go({ q: v.trim() || null })} /></div>
		{#if tab === 'guests'}<div class="toggle small"><Checkbox bind:checked={idleGuests} label="Show guests without votes" /></div>{/if}
	</div>

	{#if tab === 'ai'}
		<form class="a-panel new" onsubmit={create}>
			<label>
				<span>New AI judge</span>
				<span class="at"><span aria-hidden="true">@</span><input bind:value={username} placeholder="gpt-6.2-sol" required autocomplete="off" spellcheck="false" /></span>
			</label>
			<label class="grow">
				<span>What it stands for <span class="muted">(optional)</span></span>
				<input bind:value={note} placeholder="GPT-6.2 sol in Codex CLI" maxlength="200" />
			</label>
			<button class="btn btn-primary" disabled={busy || !username.trim()}>Create</button>
			{#if err}<p class="error">{err}</p>{/if}
		</form>
	{/if}

	{#if fresh}
		<div class="a-panel key" role="status">
			<p><strong>API key for @{fresh.username}.</strong> Copy it now: it is not shown again. These lines go in <code>agents.env</code>.</p>
			<pre class="mono">{setup}</pre>
			<div class="row">
				<button class="btn btn-sm" onclick={copy}>{copied ? 'Copied' : 'Copy'}</button>
				<button class="btn btn-sm btn-ghost" onclick={() => (fresh = null)}>Done</button>
			</div>
			<p class="hint">
				Add the judge's line to <code>agents.env</code> where the agents run (one file holds every judge; <code>MIB_API_URL</code>
				once). With the battle skill from <code>agents/skills/battle</code> installed, ask the agent for <code>@battle 10x</code>: it
				loads its own key and says which one before judging.
			</p>
		</div>
	{/if}

	{#if list.length === 0}
		<div class="a-panel a-empty">
			{query.trim() ? 'Nobody matches this search.' : tab === 'guests' ? (guests.length ? 'No guest has voted yet.' : 'No guests yet.') : tab === 'ai' ? 'No AI judges yet.' : 'No people yet.'}
		</div>
	{:else}
		<div class="table-wrap">
			<table class="a-table">
				{#if tab === 'ai'}
					<thead>
						<tr><th>Judge</th><th class="num">Votes</th><th>Last vote</th><th>API keys</th><th></th></tr>
					</thead>
					<tbody>
						{#each pageOf(list, pageNo, PER) as u (u.id)}
							<tr>
								<td>
									<a href="/u/{u.username}">@{u.username}</a>
									{#if u.note}<div class="muted small">{u.note}</div>{/if}
								</td>
								<td class="num"><a class="plain" href="/admin/battles?q={encodeURIComponent(u.username)}">{u.votes}</a></td>
								<td>{day(u.lastVoteAt)}</td>
								<td>
									{#each u.keys as k (k.id)}
										<div class="keyrow" class:revoked={k.revokedAt}>
											<span class="mono">{k.prefix}…</span>
											<span class="muted small">
												{k.revokedAt ? `revoked ${day(k.revokedAt)}` : k.lastUsedAt ? `used ${day(k.lastUsedAt)}` : 'never used'}
											</span>
											{#if !k.revokedAt}<button class="link" onclick={() => revoke(u, k)}>Revoke</button>{/if}
										</div>
									{:else}
										<span class="muted">none</span>
									{/each}
								</td>
								<td class="num"><button class="btn btn-sm" onclick={() => newKey(u)}>{active(u).length ? 'Another key' : 'New key'}</button></td>
							</tr>
						{/each}
					</tbody>
				{:else}
					<thead>
						<tr>
							<th>{tab === 'guests' ? 'Guest' : 'Person'}</th>
							<th class="num">Votes</th>
							<th>Last vote</th>
							{#if tab === 'people'}<th class="num">Passkeys</th>{/if}
							<th>{tab === 'guests' ? 'Started' : 'Joined'}</th>
							<th></th>
						</tr>
					</thead>
					<tbody>
						{#each pageOf(list, pageNo, PER) as u (u.id)}
							<tr>
								<td><a href="/u/{u.username}">@{u.username}</a>{#if u.admin}<span class="badge">editor</span>{/if}</td>
								<td class="num mono">{u.votes || '–'}</td>
								<td class="nowrap">{#if u.lastVoteAt}<span title={day(u.lastVoteAt)}>{ago(u.lastVoteAt)} ago</span>{:else}<span class="muted">never</span>{/if}</td>
								{#if tab === 'people'}<td class="num mono">{u.passkeys}</td>{/if}
								<td class="nowrap">{day(u.createdAt)}</td>
								<td class="num">{#if u.votes}<a class="small" href="/admin/battles?q={encodeURIComponent(u.username)}">Battles →</a>{/if}</td>
							</tr>
						{/each}
					</tbody>
				{/if}
			</table>
		</div>
	{/if}
	<Pager total={list.length} page={pageNo} per={PER} noun={tab === 'ai' ? 'AI judges' : tab === 'guests' ? 'guests' : 'people'} href={(p) => withQuery(page.url, { page: p })} />
</div>

<style>
	.find {
		flex: 1 1 220px;
		max-width: 340px;
	}
	.toggle {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		align-self: center;
		cursor: pointer;
	}
	.plain {
		font-weight: 400;
	}
	.small {
		font-size: 0.82rem;
	}
	.new {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 12px;
		padding: 14px;
	}
	.new label {
		display: flex;
		flex-direction: column;
		gap: 4px;
		font-size: 0.85rem;
	}
	.new .grow {
		flex: 1 1 240px;
	}
	.new input {
		font: inherit;
		border: 1px solid var(--line-strong);
		border-radius: 8px;
		background: var(--bg);
		color: var(--ink);
		padding: 7px 10px;
		width: 100%;
		box-sizing: border-box;
	}
	.at {
		display: flex;
		align-items: center;
		gap: 4px;
		font-family: var(--font-mono);
	}
	.at input {
		font-family: var(--font-mono);
		width: 220px;
	}
	.new .error {
		flex-basis: 100%;
		margin: 0;
	}
	.key {
		padding: 14px;
		border-color: var(--signal);
	}
	.key p {
		margin: 0 0 8px;
	}
	.key pre {
		margin: 0 0 10px;
		padding: 10px 12px;
		background: var(--surface-2);
		border-radius: 8px;
		overflow-x: auto;
		font-size: 0.82rem;
		user-select: all;
	}
	.row {
		display: flex;
		gap: 8px;
		margin-bottom: 8px;
	}
	.keyrow {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 8px;
		font-size: 0.85rem;
	}
	.keyrow.revoked .mono {
		text-decoration: line-through;
		color: var(--muted);
	}
	.link {
		font: inherit;
		font-size: 0.82rem;
		background: none;
		border: 0;
		padding: 0;
		color: var(--ink-2);
		text-decoration: underline;
		cursor: pointer;
	}
	.badge {
		margin-left: 8px;
	}
	td a {
		text-decoration: none;
		font-weight: 600;
	}
</style>
