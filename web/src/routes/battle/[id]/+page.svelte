<script lang="ts">
	import MusicText from '#lib/components/MusicText.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import Seo from '#lib/components/Seo.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import { page } from '$app/state';
	import { afterNavigate } from '$app/navigation';
	import { adminBattleHref } from '#lib/api.ts';
	import BattleArena from '#lib/components/BattleArena.svelte';
	import { loadBattleState } from '#lib/battleState.ts';
	import Player from '#lib/components/Player.svelte';

	let { data } = $props();
	const pb = $derived(data.pb);
	const bt = $derived(pb.battle);
	let lyricsOpen = $state(false);

	const VERDICT: Record<string, string> = { a: 'A is better', b: 'B is better', tie: 'About the same', both_bad: 'Both are bad' };
	const STATUS: Record<string, string> = {
		open: 'Not voted yet',
		skipped: 'Skipped: the judge passed on this pair',
		put_back: 'Put back: the judge asked for another battle',
		abandoned: 'Left unanswered'
	};
	const when = (s: string) => new Date(s).toLocaleString('en-GB', { day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' });
	const short = $derived(pb.id.slice(0, 8));
	/**
	 * The judge voted here and was looking at the reveal when they reloaded: show it again, as it
	 * was. Only when the page itself was loaded (a reload), not when opened from a list of battles.
	 */
	let onReveal = $state(false);
	afterNavigate(({ type }) => {
		const me = page.data.me;
		onReveal = type === 'enter' && pb.mine && pb.status === 'voted' && !!pb.reveal && !!me && !!loadBattleState(me.username, pb.id)?.voted;
	});
</script>

<Seo title="Battle {short}" noindex />

{#if pb.mine && pb.status === 'open' && bt}
	<!-- The judge's own open battle: carry on voting. -->
	<BattleArena initial={bt} />
{:else if onReveal && bt}
	<BattleArena initial={bt} voted={pb} />
{:else}
	<div class="wrap d-page">
		<header class="d-hero">
			<div>
				<p class="d-kicker"><span>Battle <span class="mono">{short}</span></span>{#if pb.task}<a href="/benchmarks/{pb.familySlug}#{pb.experiment}">{pb.task}</a>{/if}<span>{when(pb.votedAt ?? pb.createdAt)}</span></p>
				<h1 class="bh1">{pb.choice ? VERDICT[pb.choice] : STATUS[pb.status]}</h1>
				<p class="d-desc">
					{#if pb.mine}Your vote{:else}Judged by <a href="/u/{pb.user}">@{pb.user}</a>{/if}{#if pb.userKind === 'service'}, <Tip text="A model judging through an agent; its votes rank systems on a separate board"><span class="flag">an AI judge</span></Tip>{/if}{#if pb.userKind === 'guest'}, <Tip text="A guest without an account: the vote is kept but doesn't count in the leaderboards"><span class="flag">a guest, not counted</span></Tip>{/if}.
				</p>
				<div class="d-actions">
					<a class="d-link" href="/benchmarks/{pb.familySlug}#{pb.experiment}">The leaderboard →</a>
					{#if page.data.me?.admin}<a class="d-link" href={adminBattleHref(pb.id)}>Editor view →</a>{/if}
				</div>
			</div>
			{#if pb.reveal}
				{@const win = pb.choice === 'a' || pb.choice === 'b' ? pb.choice : null}
				<div class="d-verdict">
					<span class="d-v-k">{win ? 'Chosen' : pb.choice === 'tie' ? 'A tie' : pb.choice === 'both_bad' ? 'Neither' : 'The systems'}</span>
					{#if win}
						{@const w = pb.reveal[win]}
						{@const l = pb.reveal[win === 'a' ? 'b' : 'a']}
						<span class="vw"><MakerLogo logo={w.logo} name={w.name} size={40} /><b>{w.name}</b></span>
						<span class="d-v-sub">over {l.name}</span>
					{:else}
						<span class="vw small"><MakerLogo logo={pb.reveal.a.logo} name={pb.reveal.a.name} size={28} /><b>{pb.reveal.a.name}</b></span>
						<span class="vw small"><MakerLogo logo={pb.reveal.b.logo} name={pb.reveal.b.name} size={28} /><b>{pb.reveal.b.name}</b></span>
					{/if}
				</div>
			{/if}
		</header>

		{#if bt}
			<section class="d-sec" id="request">
				<header class="d-head">
					<p class="n">01</p>
					<h2>{bt.brief.mix ? 'The song' : 'The request'}</h2>
					<p class="aside">{bt.brief.mix ? 'both systems took the vocal out of it' : 'exactly what both systems were given'}</p>
				</header>
				{#if bt.brief.mix}
					<div class="mix"><Player plain label="Song" src={bt.brief.mix.url} duration={bt.brief.mix.durationS} peaks={bt.brief.mix.peaks ?? []} /></div>
				{/if}
				{#if bt.brief.prompt}<p class="prompt"><MusicText text={bt.brief.prompt} /></p>{/if}
				{#if bt.brief.vocals || bt.brief.language || bt.brief.genres?.length}
					<p class="brief-facts">
						{#if bt.brief.vocals}<span><i>Vocals</i> {bt.brief.vocals}</span>{/if}
						{#if bt.brief.language}<span><i>Language</i> {bt.brief.language}</span>{/if}
						{#if bt.brief.genres?.length}<span><i>Genres</i> {bt.brief.genres.join(', ')}</span>{/if}
					</p>
				{/if}
				{#if bt.brief.lyrics}
					<div class="lyrics">
						<div class="lyrics-head">
							<h3 class="d-sub-h">Lyrics</h3>
							<button class="link" onclick={() => (lyricsOpen = !lyricsOpen)} aria-expanded={lyricsOpen}>{lyricsOpen ? 'Collapse' : 'Show all'}</button>
						</div>
						<div class="lyrics-text" class:open={lyricsOpen}>{bt.brief.lyrics.trim()}</div>
					</div>
				{/if}
			</section>

			<section class="d-sec" id="takes">
				<header class="d-head">
					<p class="n">02</p>
					<h2>The two takes</h2>
				</header>
				<div class="duel">
					{#each [['a', 'A'], ['b', 'B']] as const as [side, label] (side)}
						{@const t = bt[side]}
						<Player {label} src={t.url} duration={t.durationS} peaks={t.peaks} locked picked={pb.choice === side} flagged={pb.unlistenable === side || pb.unlistenable === 'both'}>
							{#snippet footer()}
								{#if pb.reveal}
									{@const r = pb.reveal[side]}
									<div class="reveal" class:win={pb.choice === side}>
										<MakerLogo logo={r.logo} name={r.name} size={22} />
										<b>{r.name}</b>{#if r.variant}<span class="muted mono">{r.variant}</span>{/if}
										<span class="rw">{pb.choice === side ? 'Chosen' : r.weights === 'open' ? 'Open weights' : ''}</span>
									</div>
								{/if}
							{/snippet}
						</Player>
					{/each}
				</div>
				{#if pb.unlistenable || pb.adherence || pb.reasons.length}
					<dl class="d-sheet">
						{#if pb.reasons.length}<div class="wide"><dt>What made the difference</dt><dd>{pb.reasons.join(', ')}</dd></div>{/if}
						{#if pb.adherence}<div><dt>Follows the request more closely</dt><dd>{pb.adherence === 'tie' ? 'About the same' : pb.adherence.toUpperCase()}</dd></div>{/if}
						{#if pb.unlistenable}<div><dt>Unlistenable</dt><dd>{pb.unlistenable === 'both' ? 'Both songs' : `Song ${pb.unlistenable.toUpperCase()}`}</dd></div>{/if}
					</dl>
				{/if}
			</section>

			{#if pb.comment}
				<section class="d-sec" id="reasoning">
					<header class="d-head">
						<p class="n">03</p>
						<h2>Why @{pb.user} chose this</h2>
						<p class="aside">its own words</p>
					</header>
					<p class="reasoning-text">{pb.comment}</p>
				</section>
			{/if}
		{:else}
			<p class="d-note lead">This battle has no vote, so there is nothing to show.</p>
		{/if}
	</div>
{/if}

<style>
	.bh1 {
		margin: 0;
		font-size: clamp(2.4rem, 5vw, 3.8rem);
		line-height: 1.05;
	}
	.flag {
		color: var(--signal-ink);
	}
	.muted {
		color: var(--muted);
	}
	.vw {
		display: flex;
		align-items: center;
		gap: 14px;
		margin: 4px 0;
	}
	.vw b {
		font-size: clamp(1.6rem, 2.6vw, 2.2rem);
		font-weight: 700;
		letter-spacing: -0.03em;
		line-height: 1.1;
	}
	.vw.small b {
		font-size: 1.2rem;
	}
	.prompt {
		margin: 0;
		max-width: 46ch;
		font-family: var(--font-serif);
		font-size: clamp(1.4rem, 2.4vw, 1.9rem);
		line-height: 1.3;
		overflow-wrap: anywhere;
	}
	.brief-facts {
		display: flex;
		flex-wrap: wrap;
		gap: 6px 28px;
		margin: 20px 0 0;
		font-size: 0.92rem;
	}
	.brief-facts i {
		margin-right: 6px;
		font-family: var(--font-mono);
		font-size: 0.64rem;
		font-style: normal;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.mix {
		margin: 0 0 20px;
	}
	.lyrics {
		margin-top: 28px;
		padding-top: 4px;
		border-top: 1px solid var(--line);
	}
	.lyrics-head {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
	}
	.link {
		padding: 0;
		border: 0;
		background: none;
		color: var(--signal-ink);
		font: inherit;
		font-size: 0.86rem;
		cursor: pointer;
	}
	.lyrics-text {
		white-space: pre-line;
		line-height: 1.55;
		font-size: 0.92rem;
		color: var(--ink-2);
		max-height: 200px;
		overflow: auto;
		mask-image: linear-gradient(to bottom, #000 82%, transparent);
	}
	.lyrics-text.open {
		max-height: none;
		mask-image: none;
		columns: 15rem;
		column-gap: 32px;
	}
	.duel {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 24px;
	}
	/* Who made each take, on a hairline under its player; the chosen one in the signal colour. */
	.reveal {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 12px 0 0;
		border-top: 1px solid var(--line);
	}
	.reveal.win {
		border-top: 2px solid var(--signal);
	}
	.rw {
		margin-left: auto;
		font-family: var(--font-mono);
		font-size: 0.66rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.reveal.win .rw {
		color: var(--signal-ink);
	}
	.reasoning-text {
		max-width: 72ch;
		margin: 0;
		white-space: pre-line;
		line-height: 1.65;
		color: var(--ink-2);
		overflow-wrap: anywhere;
	}
	@media (max-width: 720px) {
		.duel {
			grid-template-columns: 1fr;
		}
	}
</style>
