<script lang="ts">
	// Benchmarks run by others, beside ours: each with its published results as a
	// ranking, and how it was reached. Their numbers stay theirs: nothing here is
	// merged into Music Intelligence's ratings.
	import Seo from '#lib/components/Seo.svelte';
	import { PUBLIC_SPEC_URL } from '$app/env/public';
	import { GITHUB_URL } from '#lib/components/Seo.svelte';
	import ResultBars from '#lib/components/ResultBars.svelte';
	import { ELSEWHERE, ELSEWHERE_GROUPS, SCORED_BY, fmtDate, type ElsewhereGroup } from '#lib/elsewhere.ts';

	let { data } = $props();

	const groups = (Object.keys(ELSEWHERE_GROUPS) as ElsewhereGroup[])
		.map((id) => {
			const all = ELSEWHERE.filter((e) => e.group === id);
			return { id, ...ELSEWHERE_GROUPS[id], ranked: all.filter((e) => e.results?.length), plain: all.filter((e) => !e.results?.length) };
		})
		.filter((g) => g.ranked.length || g.plain.length);

	/** Which board each benchmark shows, when it has more than one. */
	let tab = $state<Record<string, number>>({});
	const host = (u: string) => new URL(u).hostname.replace(/^www\./, '');
	const checked = ELSEWHERE.map((e) => e.checked).sort().at(-1)!;
	const boards = ELSEWHERE.reduce((n, e) => n + (e.results?.length ?? 0), 0);
</script>

<Seo
	title="Benchmarks elsewhere: other music AI rankings"
	description="Results from music AI benchmarks run by others, from WildSongBench and GroovaScore to MMAU and the Sound Demixing Challenge, with how each was scored and what to weigh."
/>

<div class="wrap d-page">
	<header class="head">
		<p class="d-kicker"><a href="/benchmarks">Benchmarks</a><span>Elsewhere</span></p>
		<h1>Benchmarks elsewhere</h1>
		<p class="d-desc">
			What other music AI benchmarks found: {boards} published rankings from {ELSEWHERE.filter((e) => e.results?.length).length} benchmarks, as their makers report
			them, with how each was scored. They use their own methods, so their numbers are never mixed into <a href="/benchmarks">our rankings</a>.
		</p>
		<nav class="jump" aria-label="Areas">
			{#each groups as g (g.id)}<a href="#{g.id}">{g.title}</a>{/each}
		</nav>
	</header>

	{#each groups as g, gi (g.id)}
		<section class="d-sec" id={g.id}>
			<header class="d-head">
				<p class="n">{String(gi + 1).padStart(2, '0')}</p>
				<h2>{g.title}</h2>
				{#if g.ours}<p class="aside"><a href="/benchmarks/{g.ours.slug}">Ours: {g.ours.label} →</a></p>{/if}
			</header>

			{#each g.ranked as e (e.id)}
				{@const i = tab[e.id] ?? 0}
				{@const b = e.results![i]}
				<article class="bench" id={e.id}>
					<div class="about">
						<h3><a href={e.links[0].url} rel="external noopener">{e.name}</a></h3>
						<p class="by">{e.by}</p>
						<p class="what">{e.what}</p>
						<p class="chips">
							<span class="chip" class:auto={e.scoredBy.includes('model') && !e.scoredBy.includes('people')}>{e.scoredBy.map((s) => SCORED_BY[s]).join(' + ')}</span>
							<span class="chip">{e.size}</span>
							{#if e.licence}<span class="chip">{e.licence}</span>{/if}
						</p>
						{#if e.flags.length}
							<ul class="flags" aria-label="Worth weighing">
								{#each e.flags as f (f)}<li>{f}</li>{/each}
							</ul>
						{/if}
						<p class="links">
							{#each e.links as l (l.url)}<a href={l.url} rel="external noopener">{l.label}<span class="host">{host(l.url)}</span></a>{/each}{#if data.datasets.includes(e.id)}<a href="/datasets/{e.id}">What is in it</a>{/if}
						</p>
					</div>

					<div class="result">
						<div class="rhead">
							{#if e.results!.length > 1}
								<div class="tabs" role="group" aria-label="Which ranking">
									{#each e.results! as r, ri (r.label)}
										<button type="button" aria-pressed={ri === i} onclick={() => (tab[e.id] = ri)}>{r.label}</button>
									{/each}
								</div>
							{:else}
								<p class="blabel">{b.label}</p>
							{/if}
							<p class="metric mono">{b.metric} · {b.unit}{b.lowerIsBetter ? ', lower is better' : ''} · {fmtDate(b.date)}</p>
						</div>
						<ResultBars board={b} logos={data.logos} />
						{#if b.note}<p class="bnote">{b.note} <a href={b.source} rel="external noopener">Source</a></p>{/if}
					</div>
				</article>
			{/each}

			{#if g.plain.length}
				<div class="plain">
					<p class="ptitle mono">Also here, without a ranking</p>
					<ul>
						{#each g.plain as e (e.id)}
							<li id={e.id}>
								<a class="pn" href={e.links[0].url} rel="external noopener">{e.name}</a>
								<span class="pw">{e.what}</span>
								<span class="pm mono">{e.scoredBy.map((s) => SCORED_BY[s]).join(' + ')} · {e.size}{e.licence ? ` · ${e.licence}` : ''}{#if data.datasets.includes(e.id)}{' · '}<a href="/datasets/{e.id}">What is in it</a>{/if}</span>
							</li>
						{/each}
					</ul>
				</div>
			{/if}
		</section>
	{/each}

	<p class="d-correct">
		Results are copied from each benchmark’s own leaderboard or paper, checked on {fmtDate(checked)}; a model links to its page here only when the names match
		exactly. How Music Intelligence relates to this work is in the <a href="{PUBLIC_SPEC_URL}/positioning" rel="external">specification</a>. Know a benchmark
		we should add, or see a mistake? <a href="{GITHUB_URL}/issues/new" rel="external noopener">Tell us on GitHub</a>.
	</p>
</div>

<style>
	.head {
		max-width: 860px;
	}
	.head h1 {
		margin: 10px 0 12px;
	}
	.jump {
		display: flex;
		flex-wrap: wrap;
		gap: 6px 22px;
		margin-top: 20px;
	}
	.jump a {
		font-size: 0.9rem;
		color: var(--ink-2);
		text-decoration: none;
		box-shadow: inset 0 -1px 0 var(--line-strong);
	}
	.jump a:hover {
		color: var(--signal-ink);
	}
	.d-head .aside a {
		color: var(--signal-ink);
		text-decoration: none;
		font-size: 0.88rem;
	}

	/* One benchmark: what it is on the left, its ranking on the right. */
	.bench {
		display: grid;
		grid-template-columns: minmax(0, 5fr) minmax(0, 7fr);
		gap: 40px;
		padding: 30px 0;
		border-bottom: 1px solid var(--line);
	}
	.about {
		display: flex;
		flex-direction: column;
		gap: 10px;
		min-width: 0;
	}
	h3 {
		margin: 0;
		font-size: 1.45rem;
		letter-spacing: -0.025em;
	}
	h3 a {
		color: var(--ink);
		text-decoration: none;
	}
	h3 a:hover {
		color: var(--signal-ink);
	}
	.by {
		margin: -6px 0 0;
		font-size: 0.84rem;
		color: var(--muted);
	}
	.what {
		margin: 0;
		color: var(--ink-2);
		line-height: 1.55;
	}
	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
		margin: 0;
	}
	.chip {
		padding: 2px 8px;
		border-radius: 999px;
		background: var(--surface-2);
		font-size: 0.76rem;
		color: var(--ink-2);
	}
	.chip.auto {
		color: var(--create);
	}
	.flags {
		display: grid;
		gap: 5px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.flags li {
		padding-left: 10px;
		border-left: 2px solid var(--create);
		font-size: 0.82rem;
		line-height: 1.45;
		color: var(--ink-2);
	}
	.links {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 16px;
		margin: 2px 0 0;
	}
	.links a {
		font-size: 0.84rem;
		color: var(--signal-ink);
		text-decoration: none;
	}
	.links a:hover {
		text-decoration: underline;
	}
	.host {
		margin-left: 5px;
		font-size: 0.72rem;
		color: var(--muted);
	}

	.result {
		min-width: 0;
	}
	.rhead {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		justify-content: space-between;
		gap: 6px 16px;
		margin-bottom: 10px;
		padding-bottom: 8px;
		border-bottom: 1px solid var(--line);
	}
	.blabel {
		margin: 0;
		font-weight: 650;
	}
	.tabs {
		display: flex;
		gap: 18px;
	}
	.tabs button {
		padding: 0 0 2px;
		border: 0;
		background: none;
		color: var(--muted);
		font: inherit;
		font-weight: 600;
		cursor: pointer;
	}
	.tabs button[aria-pressed='true'] {
		color: var(--ink);
		box-shadow: inset 0 -2px 0 var(--signal);
	}
	.metric {
		margin: 0;
		font-size: 0.7rem;
		letter-spacing: 0.04em;
		color: var(--muted);
	}
	.bnote {
		margin: 12px 0 0;
		font-size: 0.8rem;
		line-height: 1.5;
		color: var(--muted);
	}
	.bnote a {
		color: var(--signal-ink);
	}

	/* Datasets without a ranking: one quiet line each. */
	.plain {
		margin-top: 22px;
	}
	.ptitle {
		margin: 0 0 6px;
		font-size: 0.64rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.plain ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.plain li {
		display: grid;
		grid-template-columns: 10rem minmax(0, 1fr);
		gap: 2px 20px;
		padding: 10px 0;
		border-top: 1px solid var(--line);
	}
	.pn {
		font-weight: 600;
		color: var(--ink);
		text-decoration: none;
	}
	.pn:hover {
		color: var(--signal-ink);
	}
	.pw {
		font-size: 0.88rem;
		color: var(--ink-2);
	}
	.pm {
		grid-column: 2;
		font-size: 0.7rem;
		color: var(--muted);
	}

	@media (max-width: 960px) {
		.bench {
			grid-template-columns: minmax(0, 1fr);
			gap: 20px;
		}
	}
	@media (max-width: 560px) {
		.plain li {
			grid-template-columns: minmax(0, 1fr);
		}
		.pm {
			grid-column: 1;
		}
	}
</style>
