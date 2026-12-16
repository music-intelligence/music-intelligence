<script lang="ts">
	import Seo from '#lib/components/Seo.svelte';
	import { AREA_LABEL, systemName, type Area } from '#lib/api.ts';
	let { data } = $props();

	const areas: Area[] = ['create', 'manipulate', 'understand', 'interact'];
	/** "Phase 1 pilot · Phase 3 full" → "Phase 1": when a benchmark in preparation is planned to start. */
	const startOf = (phase: string) => /Phase \d+/.exec(phase)?.[0] ?? phase;

	const items = $derived(
		data.boards.map((x) => {
			const top = x.board?.rows.find((r) => r.rating != null) ?? null;
			const status = x.family.status === 'active' ? 'live' : data.piloting.includes(x.family.slug) ? 'pilot' : 'planned';
			return { ...x.family, status, leader: top ? { name: systemName(x.board!.systems[top.system], top.system), rating: Math.round(top.rating!) } : null };
		})
	);
	const live = $derived(items.filter((f) => f.status !== 'planned').length);
</script>

<Seo
	title="Benchmarks: rankings of music AI"
	description="Ten benchmarks of music AI in four areas, each with its own ranking from blind listening battles and a 95% interval on every rating."
/>

<div class="wrap page">
	<p class="eyebrow">{items.length} benchmarks · {live} with results</p>
	<h1>Benchmarks</h1>
	<p class="lede">Music AI is not one skill, so there is no single winner: each ability gets its own ranking, with a 95% interval on every rating.</p>

	<div class="areas">
		{#each areas as area (area)}
			{@const list = items.filter((f) => f.area === area)}
			{#if list.length}
				<section class="area tone-{area}" aria-labelledby="area-{area}">
					<h2 id="area-{area}" class="mono">{AREA_LABEL[area]}</h2>
					<ul>
						{#each list as f (f.slug)}
							<li>
								<a href="/benchmarks/{f.slug}" class:planned={f.status === 'planned'}>
									<span class="code">{f.code}</span>
									<img src="/illustrations/thumb/{f.slug}.webp" width="120" height="48" alt="" loading="lazy" />
									<span class="body">
										<span class="title">{f.title}</span>
										<span class="sum">{f.summary}</span>
									</span>
									<span class="state">
										{#if f.status === 'live'}
											<span class="tag live mono">Live</span>
										{:else if f.status === 'pilot'}
											<span class="tag pilot mono">Pilot</span>
										{:else}
											<span class="tag mono">{startOf(f.phase)}</span>
										{/if}
										{#if f.leader}<span class="lead">{f.leader.name} <b class="mono">{f.leader.rating}</b></span>{/if}
									</span>
								</a>
							</li>
						{/each}
					</ul>
				</section>
			{/if}
		{/each}
	</div>
</div>

<style>
	.page {
		padding-top: 48px;
		padding-bottom: 32px;
	}
	.areas {
		display: grid;
		gap: 44px;
		margin-top: 44px;
	}
	.area h2 {
		margin: 0;
		padding-top: 12px;
		border-top: 2px solid var(--c);
		font-size: 0.72rem;
		font-weight: 600;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--c);
	}
	ul {
		list-style: none;
		margin: 6px 0 0;
		padding: 0;
	}
	li + li {
		border-top: 1px solid var(--line);
	}
	li a {
		display: grid;
		grid-template-columns: 36px 120px minmax(0, 1fr) auto;
		gap: 4px 18px;
		align-items: center;
		padding: 14px 0;
		color: inherit;
		text-decoration: none;
	}
	.code {
		font-size: 0.78rem;
	}
	.body {
		display: grid;
		gap: 3px;
	}
	.title {
		font-size: 1.12rem;
		font-weight: 650;
		letter-spacing: -0.015em;
	}
	li a:hover .title {
		color: var(--c);
	}
	.sum {
		max-width: 68ch;
		font-size: 0.9rem;
		color: var(--muted);
	}
	.planned .title {
		color: var(--ink-2);
		font-weight: 550;
	}
	.state {
		display: grid;
		justify-items: end;
		gap: 4px;
		text-align: right;
	}
	.tag {
		font-size: 0.66rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.tag.live {
		color: var(--ok);
	}
	.tag.live::before {
		content: '● ';
	}
	.tag.pilot {
		color: var(--c);
	}
	.lead {
		font-size: 0.85rem;
		color: var(--ink-2);
		white-space: nowrap;
	}
	.lead b {
		margin-left: 4px;
		color: var(--ink);
	}
	@media (max-width: 640px) {
		li a {
			grid-template-columns: 1fr auto;
			gap: 4px 12px;
		}
		img {
			width: 90px;
			height: 36px;
		}
		.body,
		.state {
			grid-column: 1 / -1;
		}
		.state {
			justify-items: start;
			text-align: left;
		}
	}
</style>
