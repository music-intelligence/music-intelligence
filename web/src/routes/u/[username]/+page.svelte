<script lang="ts">
	import Seo from '#lib/components/Seo.svelte';
	import Avatar from '#lib/components/Avatar.svelte';
	import Logo from '#lib/components/Logo.svelte';
	import Taste from '#lib/components/Taste.svelte';
	import { describeLink } from '#lib/links.ts';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import Ago from '#lib/components/Ago.svelte';
	import { battleHref } from '#lib/api.ts';
	import { indexable, judgeKind, judgeSummary, listened } from '#lib/judge.ts';
	import { page } from '$app/state';
	let { data } = $props();
	const u = $derived(data.user);
	const mine = $derived(data.me?.username === u.username);
	const xp = $derived(u.xp);
	const share = $derived(xp.next === null ? 1 : (xp.total - xp.from) / (xp.next - xp.from));
	const has = (code: string) => u.achievements.some((a) => a.code === code);
	/** Progressive profiling: the steps that make a judge, for the judge's own eyes. */
	const steps = $derived([
		{ code: 'profile.music', label: 'Say how you relate to music', href: '/settings' },
		{ code: 'profile.creating', label: 'Say whether you make music', href: '/settings' },
		{ code: 'profile.genres', label: 'Pick the genres you enjoy', href: '/settings' },
		{ code: 'profile.ai', label: 'Say how familiar AI music is to you', href: '/settings' },
		{ code: 'profile.languages', label: 'Say which languages you understand', href: '/settings' },
		{ code: 'votes.1', label: 'Judge your first battle', href: '/battle' }
	]);
	const doneSteps = $derived(steps.filter((s) => has(s.code)).length);
	const vis = $derived(u.tasteVisibility);
	const showSteps = $derived(mine && u.kind === 'person' && doneSteps < steps.length);
	const fmt = (n: number) => n.toLocaleString('en');
	const day = (s: string) => new Date(s).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' });
	const joined = $derived(new Date(u.createdAt).toLocaleDateString('en-GB', { month: 'long', year: 'numeric' }));
	const sections = $derived(
		(
			[
				['complete', showSteps],
				['achievements', u.achievements.length > 0],
				['taste', true],
				['battles', !!data.battles]
			] as [string, boolean][]
		)
			.filter((x) => x[1])
			.map((x) => x[0])
	);
	const num = (id: string) => String(sections.indexOf(id) + 1).padStart(2, '0');
	const VERDICT: Record<string, string> = { a: 'A better', b: 'B better', tie: 'About the same', both_bad: 'Both bad' };
	const older = $derived(page.url.searchParams.has('before'));
	const kind = $derived(judgeKind(u));
	/** Structured data: a person's profile page; an AI judge is software, not a person. */
	const ld = $derived.by(() => {
		const url = `${page.url.origin}/u/${u.username}`;
		const image = u.avatarUrl ? { image: new URL(u.avatarUrl, page.url.origin).href } : {};
		const about = { '@id': `${url}#judge`, name: `@${u.username}`, alternateName: u.username, url, ...image, ...(u.bio ? { description: u.bio } : {}) };
		const base = { '@context': 'https://schema.org', url, name: u.name || `@${u.username}`, dateCreated: u.createdAt };
		if (u.kind === 'service')
			return { ...base, '@type': 'WebPage', mainEntity: { '@type': 'SoftwareApplication', applicationCategory: 'AI judge', ...about, ...(u.note ? { alternateName: u.note } : {}) } };
		return {
			...base,
			'@type': 'ProfilePage',
			mainEntity: {
				'@type': 'Person',
				...about,
				identifier: u.username,
				...(u.links.length ? { sameAs: u.links } : {}),
				agentInteractionStatistic: { '@type': 'InteractionCounter', interactionType: 'https://schema.org/VoteAction', userInteractionCount: u.votes }
			}
		};
	});
</script>

<Seo
	title="@{u.username}, {u.kind === 'service' ? 'AI judge' : u.kind === 'guest' ? 'guest judge' : 'judge of music AI'}"
	type="profile"
	username={u.username}
	path="/u/{u.username}"
	description={judgeSummary(u)}
	image="/og/u/{u.username}.png"
	imageAlt="@{u.username}, {kind} on Music Intelligence: level {u.xp.level}, {u.votes} battle{u.votes === 1 ? '' : 's'} judged"
	noindex={!indexable(u)}
	jsonld={indexable(u) ? ld : undefined}
/>

<div class="wrap d-page">
	<header class="d-hero">
		<div>
			<p class="d-kicker">{#if u.team}<span class="k-team">Music Intelligence team</span>{/if}<a href="/judges">{kind}</a><span>Joined {joined}</span></p>
			<div class="d-titled">
				<Avatar username={u.username} url={u.avatarUrl} size={72} />
				{#if u.name}<div class="pname"><h1>{u.name}</h1><p class="handle mono">@{u.username}</p></div>{:else}<h1>@{u.username}</h1>{/if}
				{#if u.team}<span class="team-badge" title="On the Music Intelligence team: runs the benchmark and moderates the community"><Logo />Team</span>{/if}
			</div>
			{#if u.kind === 'service'}
				<p class="d-desc">A model that judges battles through an agent{u.note ? `: ${u.note}` : ''}. Its votes rank systems on a separate AI-judges board, never on people's leaderboards.</p>
			{:else if u.kind === 'guest'}
				<p class="d-desc">Trying battles without an account. {mine ? 'Your' : 'Its'} votes are kept, but they don't count in the leaderboards{mine ? ' until you register' : ''}.</p>
			{:else if u.bio}
				<p class="d-desc">{u.bio}</p>
			{:else if mine}
				<p class="d-desc quiet">You haven't written a description yet. <a href="/settings#profile">Add one</a>.</p>
			{/if}
			{#if u.links.length}
				<ul class="plinks">
					{#each u.links as l (l)}
						{@const d = describeLink(l)}
						<li><a href={l} rel="nofollow ugc noopener noreferrer" target="_blank">{d.site}{#if d.rest}<span class="muted">{d.rest}</span>{/if} <span aria-hidden="true">↗</span></a></li>
					{/each}
				</ul>
			{/if}
			{#if mine}
				<div class="d-actions">
					{#if u.kind === 'guest'}<a class="btn btn-primary" href="/signup?next=%2Fbattles">Register to keep these votes</a>
					{:else}<a class="btn" href="/settings">Edit profile</a>{/if}
					<a class="d-link" href="/battles">Your votes →</a>
				</div>
			{/if}
		</div>
		<a class="d-verdict" href={mine ? '/xp' : '/judges#xp'} title={mine ? 'Your XP and achievements' : 'How XP works'}>
			<span class="d-v-k">Level</span>
			<span class="d-v-n lvn">{xp.level}</span>
			<span class="d-v-place"><b>{xp.title}</b></span>
			<span class="xpbar" aria-hidden="true"><i style:width="{Math.round(share * 100)}%"></i></span>
			<span class="d-v-sub">{fmt(xp.total)} XP{xp.next !== null ? ` · ${fmt(xp.next - xp.total)} to level ${xp.level + 1}` : ' · the top level'}</span>
		</a>
	</header>

	<dl class="d-sheet">
		<div><dt>Battles judged</dt><dd>{fmt(u.votes)}</dd></div>
		<div><dt>Listening</dt><dd>{u.listenedS >= 60 ? listened(u.listenedS) : '–'}</dd></div>
		<div><dt>Achievements</dt><dd>{u.achievements.length}</dd></div>
		<div><dt>Joined</dt><dd>{joined}</dd></div>
		{#each u.about ?? [] as a (a.question)}
			<div class="wide"><dt>{a.question}</dt><dd>{a.answers.join(', ')}</dd></div>
		{/each}
	</dl>

	{#if showSteps}
		<section class="d-sec" id="complete">
			<header class="d-head">
				<p class="n">{num('complete')}</p>
				<h2>Complete your judge profile</h2>
				<p class="aside"><b>{doneSteps}</b> of {steps.length}</p>
			</header>
			<ul class="d-rows steps">
				{#each steps as s (s.code)}
					<li class:done={has(s.code)}>
						<span class="tick" aria-hidden="true">{has(s.code) ? '✓' : '○'}</span>
						{#if has(s.code)}<span>{s.label}</span>{:else}<a class="d-row-link" href={s.href}>{s.label}</a>{/if}
						<span class="amt mono">+25 XP</span>
					</li>
				{/each}
			</ul>
			<p class="d-note">Answers are private unless you choose to show them on your profile.</p>
		</section>
	{/if}

	{#if u.achievements.length}
		<section class="d-sec" id="achievements">
			<header class="d-head">
				<p class="n">{num('achievements')}</p>
				<h2>Achievements</h2>
				<p class="aside"><b>{u.achievements.length}</b> earned{#if mine}{' · '}<a href="/xp#achievements">All of them →</a>{/if}</p>
			</header>
			<ul class="d-rows ach">
				{#each u.achievements as a (a.code)}
					<li>
						<span class="star" aria-hidden="true">★</span>
						<span class="at"><b>{a.title}</b><span class="muted">{a.description}</span></span>
						<span class="when">{day(a.earnedAt)}</span>
						<span class="amt mono">{a.xp ? `+${a.xp}` : ''}</span>
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	<section class="d-sec" id="taste">
		<header class="d-head">
			<p class="n">{num('taste')}</p>
			<h2>Favourite models</h2>
			{#if mine && vis !== 'full'}<p class="aside">Only you see this · <a href="/settings#privacy">Change</a></p>{/if}
		</header>
		{#if !mine && vis === 'hidden'}
			<p class="d-note lead">@{u.username} keeps their favourite models private.</p>
		{:else}
			<p class="d-note lead">
				{#if !mine && vis === 'aggregate'}
					From @{u.username}'s own votes, per benchmark, shown only as totals by kind of system: the share of those systems' battles they won. One judge's taste, not a rating.
				{:else}
					From {mine ? 'your' : `@${u.username}'s`} own votes, per benchmark: the share of each system's battles {mine ? 'you' : 'they'} gave it. {u.kind === 'service' ? 'An AI judge' : 'One judge'}'s taste, not a rating.
				{/if}
				{#if mine && vis !== 'full'}Others see {vis === 'aggregate' ? 'only totals for open-weights and closed systems' : 'nothing'}.{/if}
			</p>
			<Taste boards={data.taste} who={mine ? 'you' : `@${u.username}`} />
		{/if}
	</section>

	{#if data.battles}
		<section class="d-sec" id="battles">
			<header class="d-head">
				<p class="n">{num('battles')}</p>
				<h2>Latest battles</h2>
			</header>
			<p class="d-note lead">An AI judge's votes are public: both systems, what made the difference and its reasoning, newest first.</p>
			{#if data.battles.battles.length === 0}
				<p class="muted">No votes yet.</p>
			{:else}
				<ul class="d-rows votes">
					{#each data.battles.battles as b (b.id)}
						<li>
							<div class="vote-head">
								<a class="d-row-link when mono" href={battleHref(b.id)}><Ago at={b.votedAt} /></a>
								<span class="muted task">{b.task} · {b.briefTitle}</span>
								<span class="verdict">{VERDICT[b.choice] ?? b.choice}</span>
							</div>
							<div class="pair">
								{#each [['A', b.a, 'a'], ['B', b.b, 'b']] as const as [label, s, side] (side)}
									<span class="side" class:win={b.choice === side}>
										<span class="mono muted">{label}</span>
										<MakerLogo logo={s.logo} name={s.name} size={16} />{s.name}
									</span>
								{/each}
							</div>
							{#if b.reasons.length}<p class="reasons">{b.reasons.join(' · ')}</p>{/if}
							{#if b.comment}<p class="excerpt">{b.comment}</p>{/if}
						</li>
					{/each}
				</ul>
				<div class="pager">
					{#if older}<a class="d-link" href="/u/{u.username}#battles">← Newest</a>{/if}
					{#if data.battles.next}<a class="d-link" href="/u/{u.username}?before={encodeURIComponent(data.battles.next)}#battles">Older battles →</a>{/if}
				</div>
			{/if}
		</section>
	{/if}
</div>

<style>
	/* On the Music Intelligence team: a quiet signal pill beside the name, and first in the kicker. */
	.team-badge {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		align-self: center;
		padding: 5px 11px 5px 8px;
		border: 1px solid color-mix(in srgb, var(--signal) 40%, transparent);
		border-radius: 999px;
		background: var(--signal-soft);
		color: var(--signal);
		font: 600 0.74rem/1 var(--font-mono);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		white-space: nowrap;
	}
	.team-badge :global(.logo) {
		width: 16px;
		height: 16px;
		color: var(--ink);
	}
	.k-team {
		color: var(--signal);
	}
	.d-desc.quiet {
		color: var(--muted);
	}
	.plinks {
		display: flex;
		flex-wrap: wrap;
		gap: 6px 20px;
		margin: 16px 0 0;
		padding: 0;
		list-style: none;
		font-size: 0.92rem;
	}
	.plinks a {
		color: var(--ink);
		text-decoration: none;
		border-bottom: 1px solid var(--line-strong);
	}
	.plinks a:hover {
		border-bottom-color: var(--signal);
	}
	.plinks .muted {
		margin-left: 4px;
		color: var(--muted);
	}
	.lvn {
		color: var(--signal);
	}
	.xpbar {
		display: block;
		width: min(260px, 100%);
		height: 3px;
		margin-top: 4px;
		border-radius: 2px;
		background: var(--line);
		overflow: hidden;
	}
	.xpbar i {
		display: block;
		height: 100%;
		background: var(--signal);
	}
	.muted {
		color: var(--muted);
	}
	.amt {
		font-size: 0.8rem;
		color: var(--muted);
		text-align: right;
		white-space: nowrap;
	}

	/* ── Steps to a full judge profile ── */
	.steps > li {
		display: grid;
		grid-template-columns: 28px 1fr auto;
		align-items: center;
		gap: 12px;
		padding: 11px 0;
	}
	.steps a {
		color: var(--ink);
		text-decoration: none;
		font-weight: 600;
	}
	.steps > li:hover a {
		color: var(--signal-ink);
	}
	.steps > li.done {
		color: var(--muted);
	}
	.tick {
		color: var(--muted);
		text-align: center;
	}
	.done .tick {
		color: var(--ok);
	}

	/* ── Achievements ── */
	.ach > li {
		display: grid;
		grid-template-columns: 28px minmax(0, 1fr) 120px 60px;
		align-items: center;
		gap: 12px;
		padding: 11px 0;
	}
	.star {
		color: var(--signal);
		text-align: center;
	}
	.at {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.at .muted {
		font-size: 0.84rem;
	}
	.when {
		font-size: 0.82rem;
		color: var(--muted);
		text-align: right;
	}

	/* ── An AI judge's battles ── */
	.votes > li {
		display: grid;
		gap: 5px;
		padding: 12px 0;
	}
	.vote-head {
		display: flex;
		align-items: baseline;
		gap: 12px;
		min-width: 0;
	}
	.vote-head .when {
		font-size: 0.85rem;
		white-space: nowrap;
		color: var(--ink);
		text-decoration: none;
	}
	.vote-head .task {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 0.9rem;
	}
	.verdict {
		font-family: var(--font-mono);
		font-size: 0.7rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--signal-ink);
		white-space: nowrap;
	}
	.pair {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 18px;
		font-size: 0.92rem;
	}
	.side {
		display: inline-flex;
		align-items: center;
		gap: 6px;
	}
	.side.win {
		font-weight: 600;
	}
	.reasons {
		margin: 0;
		font-size: 0.84rem;
		color: var(--muted);
	}
	.excerpt {
		margin: 0;
		color: var(--ink-2);
		font-size: 0.9rem;
		line-height: 1.5;
		display: -webkit-box;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
	.pager {
		display: flex;
		gap: 24px;
		margin-top: 14px;
	}

	@media (max-width: 640px) {
		.ach > li {
			grid-template-columns: 24px minmax(0, 1fr) auto;
		}
		.when {
			display: none;
		}
	}
	.pname {
		display: grid;
		gap: 2px;
		min-width: 0;
	}
	.handle {
		margin: 0;
		font-size: 0.86rem;
		color: var(--muted);
	}
</style>
