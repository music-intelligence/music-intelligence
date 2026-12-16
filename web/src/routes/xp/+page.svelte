<script lang="ts">
	import Seo from '#lib/components/Seo.svelte';
	// Your XP: level and progress, standing, achievements earned and still to
	// earn, and every recent reward. Opened from the XP block in the sidebar.
	import { battleHref } from '#lib/api.ts';

	let { data } = $props();
	const m = $derived(data.mine);
	const xp = $derived(m.xp);
	const share = $derived(xp.next === null ? 1 : (xp.total - xp.from) / (xp.next - xp.from));
	const earned = $derived(m.achievements.filter((a) => a.earnedAt));
	const toEarn = $derived(m.achievements.filter((a) => !a.earnedAt));
	const fmt = (n: number) => n.toLocaleString('en');
	const day = (s: string) => new Date(s).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' });
	const when = (s: string) => new Date(s).toLocaleString('en-GB', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
	/** Where an achievement not yet earned is earned. */
	const how = (code: string) =>
		code.startsWith('setup.') ? '/setup-check' : !code.startsWith('profile.') ? '/battle' : m.kind === 'guest' ? '/signup?next=%2Fxp' : '/settings';
</script>

<Seo title="Your XP" description="Your judging level, the XP each battle earned and what the next level takes." noindex />

<div class="wrap d-page">
	<header class="d-hero">
		<div>
			<p class="d-kicker"><a href="/u/{data.me?.username}">@{data.me?.username}</a><span>XP &amp; achievements</span></p>
			<h1 class="xh1">{xp.title}</h1>
			<p class="d-desc">
				10 XP for each battle you judge, up to 10 more for listening to both takes, and XP for achievements. XP never changes how much a vote counts.
			</p>
			<div class="d-actions">
				<a class="btn btn-primary" href="/battle">Judge a battle</a>
				<a class="d-link" href="/judges">The Judges board →</a>
			</div>
		</div>
		<div class="d-verdict">
			<span class="d-v-k">Level {xp.level} of {m.levels.length}</span>
			<span class="d-v-n">{fmt(xp.total)}<small>XP</small></span>
			<span class="xpbar" aria-hidden="true"><i style:width="{Math.round(share * 100)}%"></i></span>
			<span class="d-v-sub">{#if xp.next !== null}{fmt(xp.next - xp.total)} XP to level {xp.level + 1}, <b>{m.levels[xp.level]?.title}</b>{:else}The top level. Legendary.{/if}</span>
		</div>
	</header>

	<dl class="d-sheet">
		<div><dt>Battles judged</dt><dd>{fmt(m.votes)}</dd></div>
		<div><dt>Last 7 days</dt><dd>+{fmt(m.week)} XP</dd></div>
		<div><dt>Judges board</dt><dd>{#if m.rank}<a href="/judges?period=all">#{fmt(m.rank)} all time</a>{:else}<span class="muted">Guests are not ranked</span>{/if}</dd></div>
		<div><dt>Achievements</dt><dd>{earned.length} of {m.achievements.length}</dd></div>
	</dl>

	<section class="d-sec" id="levels">
		<header class="d-head">
			<p class="n">01</p>
			<h2>Levels</h2>
			<p class="aside"><b>{xp.level}</b> of {m.levels.length}</p>
		</header>
		<!-- The ladder: every level on one line, the ones reached in the signal colour. -->
		<ol class="ladder" style:--n={m.levels.length}>
			{#each m.levels as l (l.level)}
				<li class:reached={xp.level >= l.level} class:here={xp.level === l.level}>
					<span class="step" aria-hidden="true">{#if xp.level === l.level}<i style:width="{Math.round(share * 100)}%"></i>{/if}</span>
					<span class="lv mono">{l.level}</span>
					<span class="lt">{l.title}</span>
					<span class="lx mono">{fmt(l.xp)}</span>
				</li>
			{/each}
		</ol>
	</section>

	<section class="d-sec" id="achievements">
		<header class="d-head">
			<p class="n">02</p>
			<h2>Achievements</h2>
			<p class="aside"><b>{earned.length}</b> of {m.achievements.length}</p>
		</header>
		{#if toEarn.length}
			<h3 class="d-sub-h">Still to earn <span class="cnt">{toEarn.length}</span></h3>
			<ul class="d-rows ach">
				{#each toEarn as a (a.code)}
					<li class="locked">
						<span class="star" aria-hidden="true">☆</span>
						<span class="at"><a class="d-row-link" href={how(a.code)}>{a.title}</a><span class="muted">{a.description}</span></span>
						<span class="prog">
							{#if a.need}
								<span class="pbar" aria-label="{a.have ?? 0} of {a.need}"><i style:width="{Math.min(100, ((a.have ?? 0) / a.need) * 100)}%"></i></span>
								<span class="mono muted">{fmt(a.have ?? 0)} / {fmt(a.need)}</span>
							{/if}
						</span>
						<span class="amt mono">{a.xp ? `+${a.xp}` : ''}</span>
					</li>
				{/each}
			</ul>
		{/if}
		{#if earned.length}
			<h3 class="d-sub-h">Earned <span class="cnt">{earned.length}</span></h3>
			<ul class="d-rows ach">
				{#each earned as a (a.code)}
					<li>
						<span class="star got" aria-hidden="true">★</span>
						<span class="at"><b>{a.title}</b><span class="muted">{a.description}</span></span>
						<span class="prog when">{day(a.earnedAt!)}</span>
						<span class="amt mono">{a.xp ? `+${a.xp}` : ''}</span>
					</li>
				{/each}
			</ul>
		{/if}
	</section>

	<section class="d-sec" id="recent">
		<header class="d-head">
			<p class="n">03</p>
			<h2>Recent XP</h2>
			<p class="aside">+{fmt(m.week)} in the last 7 days</p>
		</header>
		{#if m.entries.length}
			<ol class="d-rows log">
				{#each m.entries as e (e.kind + (e.battle ?? '') + e.at)}
					<li>
						<span class="when">{when(e.at)}</span>
						<span class="what">
							{#if e.kind === 'battle'}
								<a class="d-row-link" href={battleHref(e.battle!)}>Judged a battle</a>{#if e.bonus}<span class="muted"> · +{e.bonus} for listening</span>{/if}
							{:else}
								<span>Achievement: <b>{e.title ?? e.kind}</b></span>
							{/if}
						</span>
						<span class="amt mono">+{e.base + e.bonus}</span>
					</li>
				{/each}
			</ol>
		{:else}
			<p class="d-note lead">No XP yet. <a href="/battle">Judge your first battle</a>.</p>
		{/if}
	</section>
</div>

<style>
	.xh1 {
		margin: 0;
		font-size: clamp(2.6rem, 5.4vw, 4.2rem);
	}
	.d-v-n small {
		margin-left: 8px;
		font-size: 1.2rem;
		font-weight: 500;
		letter-spacing: 0;
		color: var(--muted);
	}
	.xpbar {
		display: block;
		width: min(280px, 100%);
		height: 3px;
		margin-top: 6px;
		border-radius: 2px;
		background: var(--line);
		overflow: hidden;
	}
	.xpbar i,
	.pbar i,
	.step i {
		display: block;
		height: 100%;
		background: var(--signal);
	}
	.muted {
		color: var(--muted);
	}
	.amt {
		font-size: 0.82rem;
		text-align: right;
		white-space: nowrap;
		color: var(--signal-ink);
	}

	/* ── Levels as a ladder ── */
	.ladder {
		display: grid;
		grid-template-columns: repeat(var(--n), minmax(0, 1fr));
		gap: 0;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.ladder li {
		display: grid;
		gap: 3px;
		padding-right: 10px;
		color: var(--muted);
	}
	.step {
		display: block;
		height: 3px;
		margin-bottom: 10px;
		background: var(--line);
		overflow: hidden;
	}
	.reached .step {
		background: var(--signal);
	}
	.here .step {
		background: var(--line);
	}
	.lv {
		font-size: 0.72rem;
	}
	.lt {
		font-size: 0.86rem;
		line-height: 1.25;
	}
	.lx {
		font-size: 0.7rem;
	}
	.reached .lv,
	.reached .lt {
		color: var(--ink);
	}
	.here .lt {
		font-weight: 650;
	}
	.here .lv {
		color: var(--signal-ink);
	}

	/* ── Achievements ── */
	.d-sub-h .cnt {
		margin-left: 6px;
		font-family: var(--font-mono);
		font-size: 0.72rem;
		font-weight: 400;
		color: var(--muted);
	}
	.ach {
		margin-bottom: 28px;
	}
	.ach > li {
		display: grid;
		grid-template-columns: 28px minmax(0, 1fr) 180px 60px;
		align-items: center;
		gap: 14px;
		padding: 11px 0;
	}
	.star {
		text-align: center;
		color: var(--muted);
	}
	.star.got {
		color: var(--signal);
	}
	.at {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.at a {
		color: var(--ink);
		font-weight: 600;
		text-decoration: none;
	}
	.ach > li:hover .at a {
		color: var(--signal-ink);
	}
	.at .muted {
		font-size: 0.84rem;
	}
	.prog {
		display: flex;
		align-items: center;
		gap: 10px;
		font-size: 0.78rem;
	}
	.pbar {
		flex: 1;
		height: 3px;
		border-radius: 2px;
		background: var(--line);
		overflow: hidden;
	}
	.prog.when {
		justify-content: flex-end;
		color: var(--muted);
		font-size: 0.82rem;
	}

	/* ── The XP log ── */
	.log > li {
		display: grid;
		grid-template-columns: 170px minmax(0, 1fr) 60px;
		align-items: center;
		gap: 14px;
		padding: 10px 0;
	}
	.log .when {
		font-size: 0.82rem;
		color: var(--muted);
	}
	.what a {
		color: var(--ink);
		text-decoration: none;
	}
	.log > li:hover .what a {
		color: var(--signal-ink);
	}

	@media (max-width: 860px) {
		.ladder {
			grid-template-columns: repeat(auto-fill, minmax(110px, 1fr));
			row-gap: 18px;
		}
	}
	@media (max-width: 640px) {
		.ach > li {
			grid-template-columns: 24px minmax(0, 1fr) auto;
		}
		.prog {
			grid-column: 2;
			grid-row: 2;
		}
		.log > li {
			grid-template-columns: minmax(0, 1fr) auto;
			gap: 2px 12px;
		}
		.log .when {
			grid-column: 1;
			grid-row: 2;
		}
	}
</style>
