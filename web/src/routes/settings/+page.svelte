<script lang="ts">
	import ChoiceCards from '#lib/components/ui/ChoiceCards.svelte';
	import Checkbox from '#lib/components/ui/Checkbox.svelte';
	import Seo from '#lib/components/Seo.svelte';
	import { goto, invalidate, invalidateAll } from '$app/navigation';
	import { page } from '$app/state';
	import { api, ApiError, type JudgeAnswers, type JudgeProfile, type Me, type TasteVisibility } from '#lib/api.ts';
	import { announce } from '#lib/achievements.svelte.ts';
	import { uploadAvatar, AVATAR_TYPES } from '#lib/avatar.ts';
	import LinksField from '#lib/components/LinksField.svelte';
	import JudgeQuestionField from '#lib/components/JudgeQuestionField.svelte';
	import { addPasskey, passkeyError } from '#lib/passkeys.ts';
	import Avatar from '#lib/components/Avatar.svelte';
	import SectionBar from '#lib/components/SectionBar.svelte';
	import { chat } from '#lib/chat/client.svelte.ts';

	let { data } = $props();
	const me = $derived(data.me!);

	let bio = $state('');
	let links = $state<string[]>([]);
	let answers = $state<JudgeAnswers>({});
	let answersPublic = $state(false);
	let bioInit = false;
	$effect(() => {
		if (!bioInit && data.me) {
			bio = data.me.bio;
			links = data.me.links.length ? [...data.me.links] : [''];
			answers = { ...(data.profile?.answers ?? {}) };
			answersPublic = data.profile?.public ?? false;
			name = data.me.name ?? '';
			invisible = data.me.invisible ?? false;
			bioInit = true;
		}
	});

	// ── links ──
	let linksMsg = $state<{ ok: boolean; text: string } | null>(null);
	let savingLinks = $state(false);
	const linksChanged = $derived(JSON.stringify(links.filter((l) => l.trim())) !== JSON.stringify(me.links));
	async function saveLinks(e: SubmitEvent) {
		e.preventDefault();
		savingLinks = true;
		linksMsg = null;
		try {
			const saved = await api<Me>('/me', { method: 'PATCH', json: { links } });
			links = saved.links.length ? [...saved.links] : [''];
			await invalidate('app:me');
			linksMsg = { ok: true, text: 'Saved.' };
		} catch (err) {
			linksMsg = { ok: false, text: err instanceof ApiError ? err.message : 'Could not save.' };
		} finally {
			savingLinks = false;
		}
	}

	// ── name ──
	let name = $state('');
	let savingName = $state(false);
	let nameMsg = $state<{ ok: boolean; text: string } | null>(null);
	async function saveName(e: SubmitEvent) {
		e.preventDefault();
		savingName = true;
		nameMsg = null;
		try {
			const saved = await api<Me>('/me', { method: 'PATCH', json: { name } });
			name = saved.name ?? '';
			await invalidate('app:me');
			nameMsg = { ok: true, text: 'Saved.' };
		} catch (err) {
			nameMsg = { ok: false, text: err instanceof ApiError ? err.message : 'Could not save.' };
		} finally {
			savingName = false;
		}
	}

	// ── online status ──
	let invisible = $state(false);
	let invMsg = $state<string | null>(null);
	async function setInvisible(v: boolean) {
		invMsg = null;
		invisible = v;
		try {
			await api<Me>('/me', { method: 'PATCH', json: { invisible: v } });
			chat.invisible = v;
			await invalidate('app:me');
		} catch (err) {
			invisible = !v;
			invMsg = err instanceof ApiError ? err.message : 'Could not save.';
		}
	}

	// ── favourite models privacy ──
	const visibilities: { id: TasteVisibility; label: string; hint: string }[] = [
		{ id: 'full', label: 'Fully visible', hint: 'Every system, with your wins, ties and losses.' },
		{ id: 'aggregate', label: 'Only aggregated', hint: 'Totals for open-weights and closed systems, no model named.' },
		{ id: 'hidden', label: 'Hidden', hint: 'Nothing on your profile. Your votes still count in the leaderboards.' }
	];
	let visMsg = $state<string | null>(null);
	async function setVisibility(v: TasteVisibility) {
		visMsg = null;
		try {
			await api<Me>('/me', { method: 'PATCH', json: { tasteVisibility: v } });
			await invalidate('app:me');
		} catch (err) {
			visMsg = err instanceof ApiError ? err.message : 'Could not save.';
		}
	}

	// ── judge profile ──
	let profileMsg = $state<{ ok: boolean; text: string } | null>(null);
	let savingProfile = $state(false);
	const clean = (a: JudgeAnswers) => Object.fromEntries(Object.entries(a).filter(([, v]) => v !== undefined));
	const profileChanged = $derived(
		JSON.stringify(clean(answers)) !== JSON.stringify(data.profile?.answers ?? {}) || answersPublic !== (data.profile?.public ?? false)
	);
	async function saveProfile(e: SubmitEvent) {
		e.preventDefault();
		savingProfile = true;
		profileMsg = null;
		try {
			const p = await api<JudgeProfile>('/me/profile', { method: 'PUT', json: { answers: clean(answers), done: true, public: answersPublic } });
			announce(p.earned);
			await Promise.all([invalidate('app:me'), invalidate('app:profile')]);
			profileMsg = { ok: true, text: p.earned?.length ? `Saved: +${p.earned.reduce((n, a) => n + a.xp, 0)} XP.` : 'Saved.' };
		} catch (err) {
			profileMsg = { ok: false, text: err instanceof ApiError ? err.message : 'Could not save.' };
		} finally {
			savingProfile = false;
		}
	}
	const earned = (code: string) => me.achievements.some((a) => a.code === code);

	let savingBio = $state(false);
	let bioMsg = $state<{ ok: boolean; text: string } | null>(null);
	let avatarBusy = $state(false);
	let avatarMsg = $state<string | null>(null);
	let keyMsg = $state<{ ok: boolean; text: string } | null>(null);
	let fileInput: HTMLInputElement | undefined = $state();

	async function saveBio(e: SubmitEvent) {
		e.preventDefault();
		savingBio = true;
		bioMsg = null;
		try {
			await api<Me>('/me', { method: 'PATCH', json: { bio } });
			await invalidate('app:me');
			bioMsg = { ok: true, text: 'Saved.' };
		} catch (err) {
			bioMsg = { ok: false, text: err instanceof ApiError ? err.message : 'Could not save.' };
		} finally {
			savingBio = false;
		}
	}

	async function onFile(e: Event) {
		const file = (e.currentTarget as HTMLInputElement).files?.[0];
		if (!file) return;
		avatarBusy = true;
		avatarMsg = null;
		try {
			await uploadAvatar(file);
			await invalidate('app:me');
		} catch (err) {
			avatarMsg = err instanceof ApiError ? err.message : 'That image could not be used.';
		} finally {
			avatarBusy = false;
			if (fileInput) fileInput.value = '';
		}
	}

	async function removeAvatar() {
		avatarBusy = true;
		try {
			await api<Me>('/me/avatar', { method: 'DELETE' });
			await invalidate('app:me');
		} finally {
			avatarBusy = false;
		}
	}

	async function newPasskey() {
		keyMsg = null;
		try {
			await addPasskey();
			await invalidate('app:passkeys');
			keyMsg = { ok: true, text: 'Passkey added.' };
		} catch (err) {
			keyMsg = { ok: false, text: passkeyError(err) };
		}
	}

	async function removePasskey(id: string) {
		keyMsg = null;
		try {
			await api(`/me/passkeys/${id}`, { method: 'DELETE' });
			await invalidate('app:passkeys');
		} catch (err) {
			keyMsg = { ok: false, text: err instanceof ApiError ? err.message : 'Could not remove the passkey.' };
		}
	}

	/** Ways to sign in: never remove the last one. */
	const signIns = $derived(data.passkeys.length + data.identities.length);
	const linkable = $derived(data.providers.filter((p) => !data.identities.some((i) => i.provider === p.id)));
	/** Back from linking an account at GitHub, Google or Spotify. */
	const LINK_MESSAGES: Record<string, { ok: boolean; text: string }> = {
		linked: { ok: true, text: 'Account linked: you can now sign in with it.' },
		taken: { ok: false, text: 'That account is already linked to another judge.' },
		one: { ok: false, text: 'You already have an account linked there. Unlink it first to link another.' },
		cancelled: { ok: false, text: 'Linking was cancelled.' }
	};
	let idMsg = $state<{ ok: boolean; text: string } | null>(null);
	$effect(() => {
		idMsg = LINK_MESSAGES[page.url.searchParams.get('social') ?? ''] ?? null;
	});
	async function unlink(provider: string) {
		idMsg = null;
		try {
			await api(`/me/identities/${provider}`, { method: 'DELETE' });
			await invalidate('app:identities');
		} catch (err) {
			idMsg = { ok: false, text: err instanceof ApiError ? err.message : 'Could not unlink the account.' };
		}
	}

	let connMsg = $state<string | null>(null);
	async function disconnect(id: string) {
		connMsg = null;
		try {
			await api(`/me/connections/${id}`, { method: 'DELETE' });
			await invalidate('app:connections');
		} catch (err) {
			connMsg = err instanceof ApiError ? err.message : 'Could not disconnect the app.';
		}
	}

	async function signOut() {
		await api('/auth/logout', { method: 'POST' });
		await invalidateAll();
		goto('/');
	}

	const date = (s: string | null) => (s ? new Date(s).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' }) : 'never');

	const sections = $derived(
		(
			[
				['profile', 'Profile', true],
				['privacy', 'Privacy', true],
				['judge', 'Judge profile', !!data.profile],
				['signin', 'Signing in', true],
				['apps', 'Connected apps', true]
			] as [string, string, boolean][]
		).filter((x) => x[2])
	);
	const num = (id: string) => String(sections.findIndex(([x]) => x === id) + 1).padStart(2, '0');
</script>

<Seo title="Settings" noindex />

<div class="wrap d-page set">
	<header class="d-hero one">
		<div>
			<p class="d-kicker"><a href="/u/{me.username}">@{me.username}</a><span>Settings</span></p>
			<div class="d-titled">
				<Avatar username={me.username} url={me.avatarUrl} size={72} />
				<h1>@{me.username}</h1>
			</div>
			<p class="d-desc">Your username is permanent. Everything else here can be changed.</p>
			<div class="d-actions">
				<a class="d-link" href="/u/{me.username}">View your public profile →</a>
				<a class="d-link" href="/xp">XP &amp; achievements →</a>
			</div>
		</div>
	</header>

	<SectionBar {sections} />

	<section class="d-sec" id="profile">
		<header class="d-head"><p class="n">{num('profile')}</p><h2>Profile</h2></header>
		<div class="f">
			<div class="fl"><h3><label for="name">Name</label></h3><p>What people see first, with your @{me.username} under it. Your username stays your handle for links and @mentions.</p></div>
			<form class="fc" onsubmit={saveName}>
				<input id="name" type="text" maxlength="32" autocomplete="name" bind:value={name} placeholder={me.username} />
				<div class="save"><span class="hint">{name.length}/32 · leave empty to show {me.username}</span>{#if nameMsg}<span class={nameMsg.ok ? 'success' : 'error'}>{nameMsg.text}</span>{/if}<button class="btn btn-sm btn-primary" disabled={savingName || name.trim() === (me.name ?? '')}>{savingName ? 'Saving…' : 'Save'}</button></div>
			</form>
		</div>
		<div class="f">
			<div class="fl"><h3>Avatar</h3><p>PNG, JPEG, WebP or GIF, cropped to a square and resized to 256 px in your browser.</p></div>
			<div class="fc">
				<div class="avatar-row">
					<Avatar username={me.username} url={me.avatarUrl} size={64} />
					<button class="btn btn-sm" onclick={() => fileInput?.click()} disabled={avatarBusy}>{avatarBusy ? 'Uploading…' : me.avatarUrl ? 'Change image' : 'Upload image'}</button>
					{#if me.avatarUrl}<button class="txt-btn" onclick={removeAvatar} disabled={avatarBusy}>Remove</button>{/if}
				</div>
				{#if avatarMsg}<p class="error">{avatarMsg}</p>{/if}
				<input bind:this={fileInput} class="visually-hidden" type="file" accept={AVATAR_TYPES} onchange={onFile} />
			</div>
		</div>
		<div class="f">
			<div class="fl"><h3><label for="bio">Description</label></h3><p>A few words on what you listen to or play. Plain text, shown on your profile.</p></div>
			<form class="fc" onsubmit={saveBio}>
				<textarea id="bio" rows="4" maxlength="500" bind:value={bio} placeholder="What do you listen to? What do you play?"></textarea>
				<div class="save"><span class="hint">{bio.length}/500</span>{#if bioMsg}<span class={bioMsg.ok ? 'success' : 'error'}>{bioMsg.text}</span>{/if}<button class="btn btn-sm btn-primary" disabled={savingBio || bio === me.bio}>{savingBio ? 'Saving…' : 'Save'}</button></div>
			</form>
		</div>
		<div class="f">
			<div class="fl"><h3>Links</h3><p>Your website or accounts elsewhere: X, Spotify, RateYourMusic, Bandcamp, SoundCloud…</p></div>
			<form class="fc" onsubmit={saveLinks}>
				<LinksField bind:links />
				<div class="save"><span></span>{#if linksMsg}<span class={linksMsg.ok ? 'success' : 'error'}>{linksMsg.text}</span>{/if}<button class="btn btn-sm btn-primary" disabled={savingLinks || !linksChanged}>{savingLinks ? 'Saving…' : 'Save'}</button></div>
			</form>
		</div>
	</section>

	<section class="d-sec" id="privacy">
		<header class="d-head"><p class="n">{num('privacy')}</p><h2>Privacy</h2></header>
		<div class="f">
			<div class="fl"><h3>Favourite models</h3><p>Who can see which systems you prefer on your profile. You always see all of it yourself.</p></div>
			<div class="fc">
				<ChoiceCards
					label="Favourite models on your profile"
					name="vis"
					value={me.tasteVisibility}
					options={visibilities.map((v) => ({ value: v.id, label: v.label, hint: v.hint }))}
					onchange={(v) => setVisibility(v as TasteVisibility)}
				/>
				{#if visMsg}<p class="error">{visMsg}</p>{/if}
			</div>
		</div>
		<div class="f">
			<div class="fl"><h3>Online status</h3><p>Whether you show in the chat's list of who is here and in the online count. Messages you write still show your name.</p></div>
			<div class="fc">
				<Checkbox
					label="Appear invisible"
					hint="Nobody sees you as online, wherever you are on the site."
					checked={invisible}
					onchange={setInvisible}
				/>
				{#if invMsg}<p class="error">{invMsg}</p>{/if}
			</div>
		</div>
	</section>

	{#if data.profile}
		<section class="d-sec" id="judge">
			<header class="d-head">
				<p class="n">{num('judge')}</p>
				<h2>Judge profile</h2>
				<p class="aside">+25 XP for each first answer</p>
			</header>
			<p class="d-note lead">They help compare how different listeners hear music AI, used for that only in aggregate.</p>
			<form onsubmit={saveProfile}>
				{#each data.profile.questions as q (q.id)}
					<div class="f q">
						<div class="fl"><p class="qstate" class:ok={earned(q.achievement)}>{earned(q.achievement) ? '✓ Answered' : '+25 XP'}</p></div>
						<div class="fc"><JudgeQuestionField question={q} bind:value={answers[q.id]} /></div>
					</div>
				{/each}
				<div class="f">
					<div class="fl"><h3>Show on profile</h3><p>{answersPublic ? 'Anyone can see your answers on your public profile.' : 'Off: only you see them.'}</p></div>
					<div class="fc">
						<Checkbox bind:checked={answersPublic} label="Show my answers on my profile" />
						<div class="save"><span></span>{#if profileMsg}<span class={profileMsg.ok ? 'success' : 'error'}>{profileMsg.text}</span>{/if}<button class="btn btn-sm btn-primary" disabled={savingProfile || !profileChanged}>{savingProfile ? 'Saving…' : 'Save answers'}</button></div>
					</div>
				</div>
			</form>
		</section>
	{/if}

	<section class="d-sec" id="signin">
		<header class="d-head"><p class="n">{num('signin')}</p><h2>Signing in</h2></header>
		{#if page.url.searchParams.has('link')}
			<p class="d-note lead notice-line">You signed in with a one-time link. Add a passkey for this site now: the link works only once.</p>
		{/if}
		<div class="f">
			<div class="fl"><h3>Passkeys</h3><p>Add one on another device so you can still sign in if you lose this one.</p></div>
			<div class="fc">
				<ul class="d-rows keys">
					{#each data.passkeys as k (k.id)}
						<li>
							<span class="kn"><b>{k.name}</b><span class="hint">Added {date(k.createdAt)} · last used {date(k.lastUsedAt)}</span></span>
							{#if signIns > 1}<button class="txt-btn" onclick={() => removePasskey(k.id)}>Remove</button>{/if}
						</li>
					{/each}
				</ul>
				<button class="btn btn-sm" onclick={newPasskey}>Add a passkey</button>
				{#if keyMsg}<p class={keyMsg.ok ? 'success' : 'error'}>{keyMsg.text}</p>{/if}
			</div>
		</div>
		{#if me.kind === 'person' && (data.identities.length || data.providers.length)}
			<div class="f">
				<div class="fl"><h3>Linked accounts</h3><p>Sign in with GitHub, Google or Spotify instead. Music Intelligence keeps only the account's id and name, never your email.</p></div>
				<div class="fc">
					{#if data.identities.length}
						<ul class="d-rows keys">
							{#each data.identities as i (i.provider)}
								<li>
									<span class="kn"><b>{i.name}</b>{#if i.account}<span class="muted"> · {i.account}</span>{/if}<span class="hint">Linked {date(i.createdAt)} · last used {date(i.lastUsedAt)}</span></span>
									{#if signIns > 1}<button class="txt-btn" onclick={() => unlink(i.provider)}>Unlink</button>{/if}
								</li>
							{/each}
						</ul>
					{/if}
					{#if linkable.length}
						<div class="link-row">
							{#each linkable as p (p.id)}<a class="btn btn-sm" href="/api/auth/social/{p.id}/start?link=1" data-sveltekit-reload>Link {p.name}</a>{/each}
						</div>
					{/if}
					{#if idMsg}<p class={idMsg.ok ? 'success' : 'error'}>{idMsg.text}</p>{/if}
				</div>
			</div>
		{/if}
	</section>

	<section class="d-sec" id="apps">
		<header class="d-head"><p class="n">{num('apps')}</p><h2>Connected apps</h2></header>
		<div class="f">
			<div class="fl"><h3>Through MCP</h3><p>Chat apps such as ChatGPT can judge battles once you approve them. Add <code>{page.url.origin}/api/mcp</code> as a custom MCP server with OAuth.</p></div>
			<div class="fc">
				{#if data.connections.length}
					<ul class="d-rows keys">
						{#each data.connections as c (c.id)}
							<li>
								<span class="kn"><b>{c.app}</b> <span class="muted">as @{c.account}{c.kind === 'service' ? ' (AI judge)' : ''}</span><span class="hint">Connected {date(c.createdAt)} · last used {date(c.lastUsedAt)}</span></span>
								<button class="txt-btn" onclick={() => disconnect(c.id)}>Disconnect</button>
							</li>
						{/each}
					</ul>
				{:else}
					<p class="none">No apps connected.</p>
				{/if}
				{#if connMsg}<p class="error">{connMsg}</p>{/if}
			</div>
		</div>
	</section>

	<div class="out"><button class="btn" onclick={signOut}>Sign out</button></div>
</div>

<style>
	.d-hero.one {
		grid-template-columns: minmax(0, 1fr);
	}
	/* One setting per row: what it is on the left, the control on the right, under a hairline. */
	.f {
		display: grid;
		grid-template-columns: minmax(180px, 280px) minmax(0, 1fr);
		gap: 12px 48px;
		padding: 22px 0;
		border-top: 1px solid var(--line);
	}
	.d-head + .f,
	.d-note + form > .f:first-child {
		border-top: 0;
	}
	.fl h3 {
		margin: 0 0 6px;
		font-size: 0.98rem;
		font-weight: 650;
	}
	.fl p {
		margin: 0;
		font-size: 0.86rem;
		line-height: 1.5;
		color: var(--muted);
	}
	.fc {
		display: grid;
		gap: 12px;
		align-content: start;
		max-width: 620px;
		min-width: 0;
	}
	.fc > .btn {
		justify-self: start;
	}
	.avatar-row {
		display: flex;
		align-items: center;
		gap: 16px;
	}
	.save {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
	}
	.save > :nth-child(2):not(button) {
		margin-left: auto;
		font-size: 0.86rem;
	}
	.hint {
		font-size: 0.8rem;
		color: var(--muted);
	}
	.muted,
	.none {
		color: var(--muted);
	}
	.none {
		margin: 0;
	}
	.txt-btn {
		padding: 0;
		border: 0;
		background: none;
		color: var(--signal-ink);
		font: inherit;
		font-size: 0.88rem;
		cursor: pointer;
	}
	.txt-btn:hover {
		text-decoration: underline;
	}
	.qstate {
		font-family: var(--font-mono);
		font-size: 0.72rem !important;
		letter-spacing: 0.06em;
		text-transform: uppercase;
	}
	.qstate.ok {
		color: var(--ok) !important;
	}
	.notice-line {
		color: var(--signal-ink);
	}
	.keys {
		margin: 0;
	}
	.keys > li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		padding: 10px 0;
	}
	.keys > li:first-child {
		border-top: 0;
	}
	.keys > li:hover {
		background: none;
	}
	.kn {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 0 4px;
		min-width: 0;
	}
	.kn .hint {
		flex-basis: 100%;
	}
	.link-row {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	.out {
		margin-top: 56px;
		padding-top: 22px;
		border-top: 1px solid var(--line);
	}

	/* The privacy choice as a ruled list of options, not boxes. */
	.set :global(.choice-cards) {
		display: grid;
		gap: 0;
	}
	.set :global(.choice-card) {
		padding: 12px 0;
		border: 0;
		border-top: 1px solid var(--line);
		border-radius: 0;
		background: none;
	}
	.set :global(.choice-card:first-child) {
		border-top: 0;
		padding-top: 0;
	}
	.set :global(.choice-card[data-state='checked']) {
		background: none;
		box-shadow: none;
	}

	@media (max-width: 760px) {
		.f {
			grid-template-columns: minmax(0, 1fr);
		}
	}
</style>
