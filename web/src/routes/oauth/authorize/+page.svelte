<script lang="ts">
	import ChoiceCards from '#lib/components/ui/ChoiceCards.svelte';
	import Seo from '#lib/components/Seo.svelte';
	import { page } from '$app/state';
	import { api, ApiError } from '#lib/api.ts';

	let { data } = $props();

	const accounts = $derived(data.guest ? [] : data.accounts);
	let account = $state('');
	$effect(() => {
		if (!account && accounts.length) account = accounts[0].id;
	});
	const chosen = $derived(accounts.find((a) => a.id === account));
	const appName = $derived((!data.guest && data.client?.name) || 'An app');

	let busy = $state(false);
	let error = $state<string | null>(null);

	async function decide(deny: boolean) {
		busy = true;
		error = null;
		const q = page.url.searchParams;
		const req = Object.fromEntries(
			['client_id', 'redirect_uri', 'response_type', 'state', 'scope', 'code_challenge', 'code_challenge_method', 'resource'].map((k) => [k, q.get(k) ?? ''])
		);
		try {
			const { redirect } = await api<{ redirect: string }>('/oauth/authorize', { method: 'POST', json: { ...req, account, deny } });
			window.location.href = redirect;
		} catch (e) {
			error = e instanceof ApiError ? e.message : 'Something went wrong.';
			busy = false;
		}
	}
</script>

<Seo title="Connect an app" noindex />

<div class="auth-split">
	<div class="auth-copy">
		<p class="d-kicker"><span>Connect an app</span>{#if data.client?.redirectHost}<span>{data.client.redirectHost}</span>{/if}</p>
		{#if data.guest}
			<h1>Sign in first</h1>
			<p class="d-desc">You're voting as a guest. To connect an app, register or sign in with your own account.</p>
		{:else if data.problem}
			<h1>This request can't be used</h1>
		{:else}
			<h1>{appName} wants to judge battles</h1>
			<p class="d-desc">
				It will be able to deal you blind battles, get both songs, and vote with a written reason, as the account you choose. Nothing else: not your profile,
				settings or passkeys. After you approve, you go back to <strong>{data.client?.redirectHost}</strong>.
			</p>
		{/if}
	</div>
	<div class="auth-form">
		{#if data.guest}
			<div class="row">
				<a class="btn btn-primary" href="/signup?next={encodeURIComponent(page.url.pathname + page.url.search)}">Register</a>
				<a class="btn" href="/signin?next={encodeURIComponent(page.url.pathname + page.url.search)}">Sign in</a>
			</div>
		{:else if data.problem}
			<p class="error" role="alert">{data.problem}</p>
		{:else}

			<fieldset>
				<legend>Vote as</legend>
				<ChoiceCards
					label="Vote as"
					name="account"
					value={account}
					options={accounts.map((a) => ({
						value: a.id,
						label: `@${a.username}`,
						hint: a.kind === 'service' ? `AI judge${a.note ? ` · ${a.note}` : ''}` : 'you'
					}))}
					onchange={(v) => (account = v)}
				/>
			</fieldset>

			{#if chosen?.kind === 'service'}
				<p class="hint">Votes go on the separate AI-judges board, never pooled with people's. Pick the judge named after the model the app runs.</p>
			{:else if chosen}
				<p class="hint">The app's model listens and votes for you. The votes are yours and count like your own, marked as cast through an app.</p>
			{/if}

			<div class="row">
				<button class="btn btn-primary" onclick={() => decide(false)} disabled={busy || !account}>{busy ? 'Connecting…' : 'Approve'}</button>
				<button class="btn btn-ghost" onclick={() => decide(true)} disabled={busy}>Cancel</button>
			</div>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<p class="hint">You can disconnect it any time in <a href="/settings">Settings</a>.</p>
		{/if}
	</div>
</div>

<style>
	fieldset {
		border: 0;
		padding: 0;
		margin: 0;
		display: grid;
		gap: 8px;
	}
	legend {
		margin-bottom: 10px;
		font-family: var(--font-mono);
		font-size: 0.66rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.hint {
		color: var(--muted);
		font-size: 0.88rem;
	}
	.row {
		display: flex;
		gap: 10px;
	}
	/* The account choice as a ruled list, not boxes. */
	.auth-form :global(.choice-card) {
		padding: 12px 0;
		border: 0;
		border-top: 1px solid var(--line);
		border-radius: 0;
		background: none;
	}
	.auth-form :global(.choice-card[data-state='checked']) {
		background: none;
	}
	.auth-form :global(.choice-cards) {
		gap: 0;
	}
</style>
