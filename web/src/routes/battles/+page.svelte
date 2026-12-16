<script lang="ts">
	// Your votes: the systems you have preferred in each benchmark, then every battle you
	// voted in, newest first, with the systems named.
	import Seo from '#lib/components/Seo.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import { page } from '$app/state';
	import { battleHref } from '#lib/api.ts';
	import Taste from '#lib/components/Taste.svelte';
	import Ago from '#lib/components/Ago.svelte';
	import GuestNotice from '#lib/components/GuestNotice.svelte';

	let { data } = $props();
	const older = $derived(page.url.searchParams.has('before'));
	const VERDICT: Record<string, string> = { a: 'A better', b: 'B better', tie: 'About the same', both_bad: 'Both bad' };
	const me = $derived(data.me);
	const fmt = (n: number) => n.toLocaleString('en');
</script>

<Seo title="Your battles" noindex />

<div class="wrap d-page">
	<GuestNotice />
	<header class="d-hero">
		<div>
			<p class="d-kicker">{#if me}<a href="/u/{me.username}">@{me.username}</a>{/if}<span>My votes</span></p>
			<h1 class="vh1">What you voted for</h1>
			<p class="d-desc">Every battle you voted in, newest first, with the systems named, and the systems you have preferred in each benchmark.</p>
			<div class="d-actions">
				<a class="btn btn-primary" href="/battle">{data.history ? 'Judge another battle' : 'Start judging'}</a>
				{#if me}<a class="d-link" href="/xp">XP &amp; achievements →</a>{/if}
			</div>
		</div>
		{#if me}
			<a class="d-verdict" href="/xp">
				<span class="d-v-k">Battles judged</span>
				<span class="d-v-n">{fmt(me.votes)}</span>
				<span class="d-v-sub">Level {me.xp.level}, {me.xp.title}</span>
			</a>
		{/if}
	</header>

	{#if !data.history}
		<p class="d-note lead empty">No battles yet. <a href="/battle">Start judging</a>: you can try it without an account.</p>
	{:else}
		{#if !older}
			<section class="d-sec" id="taste">
				<header class="d-head">
					<p class="n">01</p>
					<h2>Models you like the most</h2>
				</header>
				<p class="d-note lead">The share of each system's battles you gave it: your taste, not a rating.</p>
				<Taste boards={data.taste} />
			</section>
		{/if}

		<section class="d-sec" id="history">
			<header class="d-head">
				<p class="n">{older ? '01' : '02'}</p>
				<h2>History</h2>
				{#if older}<p class="aside"><a href="/battles">← Newest</a></p>{/if}
			</header>
			{#if data.history.battles.length === 0}
				<p class="d-note lead">No votes yet. <a href="/battle">Start judging →</a></p>
			{:else}
				<div class="cols" aria-hidden="true"><span>Voted</span><span>Task · brief</span><span>A</span><span>B</span><span class="r">Your vote</span></div>
				<ul class="d-rows hist">
					{#each data.history.battles as b (b.id)}
						<li>
							<a class="d-row-link when mono" href={battleHref(b.id)}><Ago at={b.votedAt} /></a>
							<span class="task">{b.task}<span class="muted"> · {b.briefTitle}</span></span>
							{#each [b.a, b.b] as s, i (i)}
								<span class="sys" class:win={b.choice === (i ? 'b' : 'a')}><MakerLogo logo={s.logo} name={s.name} size={18} /><span class="sn">{s.name}{#if s.variant}<span class="muted"> {s.variant}</span>{/if}</span></span>
							{/each}
							<span class="r verdict">{VERDICT[b.choice] ?? b.choice}</span>
						</li>
					{/each}
				</ul>
				<div class="pager">
					{#if older}<a class="d-link" href="/battles">← Newest</a>{/if}
					{#if data.history.next}<a class="d-link" href="/battles?before={encodeURIComponent(data.history.next)}">Older battles →</a>{/if}
				</div>
			{/if}
		</section>
	{/if}
</div>

<style>
	.vh1 {
		margin: 0;
		font-size: clamp(2.6rem, 5.4vw, 4.2rem);
	}
	.muted {
		color: var(--muted);
	}
	.empty {
		margin-top: 48px;
	}
	.cols,
	.hist > li {
		display: grid;
		grid-template-columns: 90px minmax(0, 1.2fr) minmax(0, 1fr) minmax(0, 1fr) 110px;
		align-items: center;
		gap: 16px;
	}
	.cols {
		padding-bottom: 8px;
		border-bottom: 1px solid var(--rule);
		font-family: var(--font-mono);
		font-size: 0.64rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.r {
		text-align: right;
	}
	.hist > li {
		padding: 10px 0;
		font-size: 0.9rem;
	}
	.hist > li:first-child {
		border-top: 0;
	}
	.when {
		font-size: 0.82rem;
		color: var(--muted);
		text-decoration: none;
		white-space: nowrap;
	}
	.task,
	.sn {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.sys {
		display: flex;
		align-items: center;
		gap: 8px;
		min-width: 0;
		color: var(--ink-2);
	}
	.sys.win {
		color: var(--ink);
		font-weight: 650;
	}
	.verdict {
		font-family: var(--font-mono);
		font-size: 0.68rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--signal-ink);
		white-space: nowrap;
	}
	.pager {
		display: flex;
		gap: 24px;
		margin-top: 16px;
	}
	@media (max-width: 760px) {
		.cols {
			display: none;
		}
		.hist > li {
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
			gap: 4px 12px;
		}
		.when {
			grid-column: 1;
		}
		.task {
			grid-column: 1 / -1;
			grid-row: 2;
		}
		.verdict {
			grid-column: 2;
			grid-row: 1;
		}
	}
</style>
