<script lang="ts">
	// Judges: the people (and, apart, the AI judges) ranked by the XP they earned
	// judging blind battles, this week, this month or all time.
	import Seo, { DISCORD_URL } from '#lib/components/Seo.svelte';
	import Avatar from '#lib/components/Avatar.svelte';
	import { PUBLIC_SPEC_URL } from '$app/env/public';
	import type { JudgeRow } from '#lib/api.ts';

	let { data } = $props();
	const board = $derived(data.board);
	const me = $derived(data.me);

	const periods = [
		{ id: 'week', label: 'This week', in: 'this week' },
		{ id: 'month', label: 'This month', in: 'this month' },
		{ id: 'all', label: 'All time', in: 'so far' }
	] as const;
	const period = $derived(periods.find((p) => p.id === board.period) ?? periods[0]);
	const fmt = (n: number) => n.toLocaleString('en');
	const member = $derived(!!me && me.kind === 'person');
	const mine = $derived(me ? board.people.find((j) => j.username === me.username) : undefined);
	const podium = $derived(board.people.slice(0, 3));
	const rest = $derived(board.people.slice(3));
	const top = $derived(board.people[0]?.xp ?? 0);

	// Section numbers, as on the other pages (AI judges only when there are some).
	const sec = $derived.by(() => {
		const ids = ['board', ...(board.ai.length ? ['ai'] : []), 'xp', 'join'];
		return Object.fromEntries(ids.map((id, i) => [id, String(i + 1).padStart(2, '0')]));
	});
</script>

<Seo
	title="Judges"
	description="The listeners who judge music AI on Music Intelligence, ranked by the XP they earn from careful blind listening: this week, this month and all time."
/>

{#snippet who(j: JudgeRow, size: number)}
	<Avatar username={j.username} url={j.avatarUrl} {size} />
	<span class="names">
		<strong>{j.name || j.username}</strong>
		<span>@{j.username}</span>
	</span>
{/snippet}

{#snippet rows(list: JudgeRow[], ai: boolean)}
	<ol class="lb" class:ai>
		{#each list as j (j.username)}
			<li class:me={me?.username === j.username}>
				<span class="rk mono">{j.rank}</span>
				<a class="d-row-link who" href="/u/{j.username}">{@render who(j, 30)}</a>
				<span class="lv">{#if ai}<span class="note">{j.note || 'AI judge'}</span>{:else}<span class="mono">{j.level.level}</span> {j.level.title}{/if}</span>
				<span class="bt mono">{fmt(j.battles)}</span>
				<span class="xp">
					<span class="mono">{fmt(j.xp)}</span>
					{#if !ai && top}<i class="bar" aria-hidden="true"><b style:width="{Math.max(2, Math.round((j.xp / top) * 100))}%"></b></i>{/if}
				</span>
			</li>
		{/each}
	</ol>
{/snippet}

<div class="wrap d-page">
	<header class="d-hero">
		<div>
			<p class="d-kicker"><span>Community</span><span>{period.label}</span></p>
			<div class="d-titled"><h1>Judges</h1></div>
			<p class="d-desc">
				Everyone who votes in a blind battle is a judge. They're ranked by XP from careful listening, which never changes how much a vote counts.
			</p>
			<p class="totals">
				<span><b class="mono">{fmt(board.totals.judges)}</b> {board.totals.judges === 1 ? 'judge' : 'judges'}</span>
				<span><b class="mono">{fmt(board.totals.battles)}</b> {board.totals.battles === 1 ? 'battle' : 'battles'} judged {period.in}</span>
			</p>
		</div>
		{#if mine}
			<a class="d-verdict" href="/xp" title="Your XP and achievements">
				<span class="d-v-k">Your place {period.in}</span>
				<span class="d-v-n">#{mine.rank}</span>
				<span class="d-v-place"><b>{fmt(mine.xp)} XP</b> from {fmt(mine.battles)} {mine.battles === 1 ? 'battle' : 'battles'}</span>
				<span class="d-v-sub">Level {mine.level.level} · {mine.level.title}</span>
			</a>
		{:else if member}
			<a class="d-verdict quiet" href="/battle">
				<span class="d-v-k">Your place {period.in}</span>
				<span class="d-v-none">Not ranked yet</span>
				<span class="d-v-sub">Judge a battle to join the board →</span>
			</a>
		{:else}
			<a class="d-verdict quiet" href={me ? '/signup?next=%2Fjudges' : '/battle'}>
				<span class="d-v-k">Join the board</span>
				<span class="d-v-none">{me ? 'Guests aren’t ranked' : 'Judge a battle'}</span>
				<span class="d-v-sub">{me ? 'Register and your XP comes with you →' : 'No account needed to try →'}</span>
			</a>
		{/if}
	</header>

	<nav class="periods" aria-label="Period">
		{#each periods as p (p.id)}
			<a href="?period={p.id}" class:on={board.period === p.id} aria-current={board.period === p.id ? 'page' : undefined} data-sveltekit-noscroll>{p.label}</a>
		{/each}
	</nav>

	<section class="d-sec first" id="board">
		<header class="d-head">
			<p class="n">{sec.board}</p>
			<h2>Leaderboard</h2>
			<p class="aside">Ranked by XP {period.in}</p>
		</header>

		{#if podium.length}
			<ol class="podium">
				{#each podium as j (j.username)}
					<li class:me={me?.username === j.username} class="p{j.rank}">
						<a class="d-row-link" href="/u/{j.username}" aria-label="#{j.rank} {j.name || j.username}"></a>
						<span class="prk mono">{j.rank === 1 ? '1st' : j.rank === 2 ? '2nd' : '3rd'}</span>
						<Avatar username={j.username} url={j.avatarUrl} size={52} />
						<span class="pn">{j.name || j.username}</span>
						<span class="ph">@{j.username} · level {j.level.level}</span>
						<span class="pxp"><b class="mono">{fmt(j.xp)}</b> XP</span>
						<span class="pbt">{fmt(j.battles)} {j.battles === 1 ? 'battle' : 'battles'}</span>
					</li>
				{/each}
			</ol>
		{:else}
			<p class="empty">Nobody has judged {period.in === 'so far' ? 'yet' : period.in}. <a href="/battle">Be the first →</a></p>
		{/if}

		{#if rest.length}
			<div class="lb-head mono" aria-hidden="true"><span>#</span><span>Judge</span><span>Level</span><span>Battles</span><span>XP</span></div>
			{@render rows(rest, false)}
		{/if}

		{#if me && !mine && board.people.length}
			<p class="d-note">
				{#if member}You're not on the board {period.in}. <a href="/battle">Judge a battle</a> to join it.{:else}Guests aren't listed. <a href="/signup?next=%2Fjudges">Register</a> to join the board: your XP comes with you.{/if}
			</p>
		{/if}
	</section>

	{#if board.ai.length}
		<section class="d-sec" id="ai">
			<header class="d-head">
				<p class="n">{sec.ai}</p>
				<h2>AI judges</h2>
				<p class="aside">Ranked apart from people</p>
			</header>
			<p class="d-note lead">Models judging through their own accounts. Their votes make a separate board and never count in people's rankings.</p>
			<div class="lb-head mono" aria-hidden="true"><span>#</span><span>Judge</span><span>Runs as</span><span>Battles</span><span>XP</span></div>
			{@render rows(board.ai, true)}
		</section>
	{/if}

	<section class="d-sec" id="xp">
		<header class="d-head">
			<p class="n">{sec.xp}</p>
			<h2>How XP works</h2>
			{#if me}<p class="aside"><a href="/xp">Your XP →</a></p>{/if}
		</header>
		<div class="xpcols">
			<ul class="earn">
				<li><b class="mono">10</b><span>for every battle you judge</span></li>
				<li><b class="mono">+10</b><span>at most, for listening: each song counts its first minute of distinct listening, and the song you heard less sets the bonus</span></li>
				<li><b class="mono">25+</b><span>for achievements: your first battle, then 10, 100 and 1,000 battles, and each question of your judge profile</span></li>
				<li><b class="mono">0</b><span>for skipped or put-back battles. XP is the same whichever song you pick, and agreeing with others earns nothing</span></li>
			</ul>
			<ol class="levels">
				{#each board.levels as l (l.level)}
					<li class:reached={!!me?.xp && me.xp.level >= l.level} class:now={me?.xp?.level === l.level}>
						<span class="mono lvn">{l.level}</span>
						<span>{l.title}</span>
						<span class="mono need">{fmt(l.xp)} XP</span>
					</li>
				{/each}
			</ol>
		</div>
	</section>

	<section class="d-sec" id="join">
		<header class="d-head">
			<p class="n">{sec.join}</p>
			<h2>Join in</h2>
		</header>
		<ul class="d-rows join">
			<li>
				<a class="d-row-link" href="/battle">Judge a blind battle</a>
				<span>Two songs from the same request, makers hidden. Pick the one you prefer.</span>
			</li>
			<li>
				<a class="d-row-link" href="/chat">Talk in the chat</a>
				<span>Live with other judges and the editors, linked with the Music Intelligence Discord.</span>
			</li>
			<li>
				<a class="d-row-link" href={DISCORD_URL} rel="external noopener" target="_blank">Join the Discord ↗</a>
				<span>Ask about a result, suggest briefs or models, hear what's next.</span>
			</li>
			{#if member}
				<li>
					<a class="d-row-link" href="/settings#judge">Tell us how you listen</a>
					<span>Five optional questions that help read results fairly; 25 XP for each first answer.</span>
				</li>
			{:else}
				<li>
					<a class="d-row-link" href="/signup?next=%2Fjudges">Make your votes count</a>
					<span>Guests' votes stay in their browser. With an account they count in the rankings.</span>
				</li>
			{/if}
			<li>
				<a class="d-row-link" href="/rules">Community rules</a>
				<span>Keep battles blind: don't share which system made a song you're judging. <a href={PUBLIC_SPEC_URL + '/community#community-rules'} rel="external">Why ↗</a></span>
			</li>
		</ul>
	</section>
</div>

<style>
	.totals {
		display: flex;
		flex-wrap: wrap;
		gap: 6px 22px;
		margin: 18px 0 0;
		font-size: 0.9rem;
		color: var(--muted);
	}
	.totals b {
		color: var(--ink);
		font-weight: 600;
		font-size: 1rem;
	}

	/* The period: three words, the current one underlined in the signal colour. */
	.periods {
		display: flex;
		gap: 26px;
		margin-top: 44px;
		border-bottom: 1px solid var(--line);
	}
	.periods a {
		padding: 0 0 10px;
		margin-bottom: -1px;
		border-bottom: 2px solid transparent;
		color: var(--muted);
		font-size: 0.92rem;
		font-weight: 500;
		text-decoration: none;
	}
	.periods a:hover {
		color: var(--ink);
	}
	.periods a.on {
		color: var(--ink);
		border-bottom-color: var(--signal);
	}
	.d-sec.first {
		margin-top: 40px;
	}

	/* The first three: one ruled row, a column each. */
	.podium {
		list-style: none;
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		margin: 0 0 8px;
		padding: 0;
	}
	.podium li {
		position: relative;
		display: grid;
		justify-items: start;
		gap: 4px;
		padding: 18px 22px 22px;
		border-left: 1px solid var(--line);
		min-width: 0;
	}
	.podium li:first-child {
		border-left: 0;
		padding-left: 0;
	}
	.podium li:hover .pn {
		color: var(--signal-ink);
	}
	.podium li.me .pn::after {
		content: 'You';
		margin-left: 8px;
		font-family: var(--font-mono);
		font-size: 0.64rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--signal-ink);
	}
	.prk {
		margin-bottom: 10px;
		font-size: 0.74rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.p1 .prk {
		color: var(--signal);
	}
	.pn {
		margin-top: 10px;
		max-width: 100%;
		font-size: 1.12rem;
		font-weight: 650;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.ph,
	.pbt {
		font-size: 0.8rem;
		color: var(--muted);
	}
	.pxp {
		margin-top: 10px;
		font-size: 0.86rem;
		color: var(--muted);
	}
	.pxp b {
		font-size: 1.6rem;
		font-weight: 600;
		color: var(--ink);
		letter-spacing: -0.02em;
	}
	.p1 .pxp b {
		color: var(--signal-ink);
	}

	/* The rest: compact ruled rows, the whole row a link. */
	.lb-head,
	.lb li {
		display: grid;
		grid-template-columns: 44px minmax(0, 1fr) minmax(0, 190px) 80px 150px;
		align-items: center;
		gap: 12px;
	}
	.lb-head {
		margin-top: 22px;
		padding: 0 0 8px;
		font-size: 0.66rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.lb-head span:nth-child(n + 4) {
		text-align: right;
	}
	.lb {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.lb li {
		position: relative;
		padding: 7px 0;
		border-top: 1px solid var(--line);
	}
	.lb li:hover {
		background: linear-gradient(to right, transparent, var(--chrome) 6%, var(--chrome) 94%, transparent);
	}
	.lb li.me {
		background: linear-gradient(to right, transparent, var(--signal-soft) 6%, var(--signal-soft) 94%, transparent);
	}
	.rk {
		font-size: 0.86rem;
		color: var(--muted);
	}
	.who {
		display: flex;
		align-items: center;
		gap: 10px;
		min-width: 0;
		color: var(--ink);
		text-decoration: none;
	}
	.names {
		display: grid;
		min-width: 0;
		line-height: 1.25;
	}
	.names strong,
	.names span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.names strong {
		font-size: 0.92rem;
		font-weight: 600;
	}
	.names span {
		font-size: 0.76rem;
		color: var(--muted);
	}
	.lb li:hover .names strong {
		color: var(--signal-ink);
	}
	.lv {
		font-size: 0.84rem;
		color: var(--ink-2);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.lv .mono {
		color: var(--muted);
	}
	.note {
		color: var(--muted);
	}
	.bt {
		text-align: right;
		font-size: 0.86rem;
		color: var(--ink-2);
	}
	.xp {
		display: grid;
		justify-items: end;
		gap: 4px;
		font-size: 0.9rem;
		font-weight: 600;
	}
	.bar {
		display: block;
		width: 100%;
		height: 2px;
		background: var(--line);
	}
	.bar b {
		display: block;
		height: 100%;
		margin-left: auto;
		background: var(--signal);
	}
	.empty {
		margin: 0;
		padding: 18px 0;
		color: var(--muted);
	}

	/* How XP works: what earns it, and the levels. */
	.xpcols {
		display: grid;
		grid-template-columns: minmax(0, 1.3fr) minmax(0, 1fr);
		gap: 48px;
	}
	.earn,
	.levels {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.earn li {
		display: grid;
		grid-template-columns: 64px minmax(0, 1fr);
		gap: 12px;
		padding: 12px 0;
		border-top: 1px solid var(--line);
		font-size: 0.9rem;
		line-height: 1.5;
		color: var(--ink-2);
	}
	.earn li:first-child,
	.levels li:first-child {
		border-top: 0;
		padding-top: 0;
	}
	.earn b {
		font-size: 1.05rem;
		font-weight: 600;
		color: var(--signal-ink);
	}
	.levels li {
		display: grid;
		grid-template-columns: 30px minmax(0, 1fr) auto;
		gap: 10px;
		padding: 8px 0;
		border-top: 1px solid var(--line);
		font-size: 0.88rem;
		color: var(--muted);
	}
	.levels li.reached {
		color: var(--ink);
	}
	.levels li.now .lvn {
		color: var(--signal);
	}
	.levels li.now span:nth-child(2)::after {
		content: ' · you';
		color: var(--signal-ink);
	}
	.need {
		font-size: 0.8rem;
	}

	.join li {
		display: grid;
		grid-template-columns: minmax(0, 260px) minmax(0, 1fr);
		gap: 6px 24px;
		padding: 13px 0;
	}
	.join .d-row-link {
		font-weight: 600;
		color: var(--ink);
		text-decoration: none;
	}
	.join li:hover .d-row-link {
		color: var(--signal-ink);
	}
	.join li > span {
		font-size: 0.88rem;
		color: var(--muted);
	}
	.join li > span a {
		color: var(--signal-ink);
	}

	@media (max-width: 800px) {
		.podium {
			grid-template-columns: minmax(0, 1fr);
		}
		.podium li {
			grid-template-columns: 52px minmax(0, 1fr) auto;
			grid-template-areas: 'av pn pxp' 'av ph pxp';
			align-items: center;
			gap: 0 12px;
			padding: 14px 0;
			border-left: 0;
			border-top: 1px solid var(--line);
		}
		.podium li:first-child {
			border-top: 0;
		}
		.podium li > :global(:nth-child(3)) {
			grid-area: av;
		}
		.prk,
		.pbt {
			display: none;
		}
		.pn {
			grid-area: pn;
			margin: 0;
		}
		.ph {
			grid-area: ph;
		}
		.pxp {
			grid-area: pxp;
			margin: 0;
		}
		.pxp b {
			font-size: 1.2rem;
		}
		.lb-head,
		.lb li {
			grid-template-columns: 30px minmax(0, 1fr) 90px;
		}
		.lb-head span:nth-child(3),
		.lb-head span:nth-child(4),
		.lv,
		.bt {
			display: none;
		}
		.xpcols,
		.join li {
			grid-template-columns: minmax(0, 1fr);
			gap: 24px;
		}
		.join li {
			gap: 4px;
		}
	}
</style>
