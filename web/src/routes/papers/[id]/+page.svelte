<script lang="ts">
	// One paper: what it does in our words, what its authors report, and the catalogue entries
	// and News stories it belongs with.
	import CatalogCorrect from '#lib/components/CatalogCorrect.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import SectionBar from '#lib/components/SectionBar.svelte';
	import Seo from '#lib/components/Seo.svelte';
	import { catalogPage, partialDate } from '#lib/api.ts';
	import { PAPERS_PUBLIC, TOPIC, byline } from '#lib/papers.ts';

	let { data } = $props();
	const p = $derived(data.paper);
	const m = $derived(p.meta);
	const KIND = { model: 'Model', dataset: 'Dataset', vendor: 'Maker' } as const;
	const host = (url: string) => {
		try {
			return new URL(url).hostname.replace(/^www\./, '');
		} catch {
			return url;
		}
	};
	const sections = $derived(
		(
			[
				['paper', 'The paper', true],
				['about', 'In the catalogue', !!data.about.length],
				['news', 'In the news', !!data.news.length],
				['links', 'Links', !!m.links?.length]
			] as [string, string, boolean][]
		).filter((x) => x[2])
	);
	const num = (id: string) => String(sections.findIndex(([x]) => x === id) + 1).padStart(2, '0');
</script>

<Seo title="{p.name}: music AI paper" description={m.summary} image={PAPERS_PUBLIC ? `/og/papers/${p.id}.png` : undefined} imageAlt={PAPERS_PUBLIC ? `${p.name} in the Music Intelligence directory` : undefined} noindex={!PAPERS_PUBLIC} />

<div class="wrap d-page" class:admin-only={!PAPERS_PUBLIC}>
	<header class="d-hero">
		<div>
			<p class="d-kicker">
				<a href="/papers">Papers</a>{#each m.topics as t (t)}<a href="/papers?topic={t}">{TOPIC[t].label}</a>{/each}
			</p>
			{#if !PAPERS_PUBLIC}<p class="only"><span class="admin-tag">Admins only</span></p>{/if}
			<h1>{m.headline}</h1>
			<p class="by">{byline(p)}{#if m.labs?.length}{' '}<span class="muted">· {m.labs.join(', ')}</span>{/if}</p>
			<p class="full">{p.name}</p>
			<p class="d-desc">{m.summary}</p>
			<div class="d-actions"><a class="btn btn-primary" href={m.url} rel="external noopener">Read it on {host(m.url)} ↗</a></div>
		</div>
	</header>

	<SectionBar {sections} />

	<section class="d-sec" id="paper">
		<header class="d-head">
			<p class="n">{num('paper')}</p>
			<h2>The paper</h2>
			<p class="aside">Checked on {partialDate(m.verified)}</p>
		</header>
		{#if m.finding}
			<p class="finding">{m.finding}</p>
			<p class="claim">As its authors report it. Music Intelligence has not tested this.</p>
		{/if}
		{#if m.note}<p class="d-note">{m.note}</p>{/if}
		<dl class="d-sheet">
			<div class="wide"><dt>{m.authors.length === 1 ? 'Author' : 'Authors'}</dt><dd>{m.authors.join(', ')}</dd></div>
			<div><dt>From</dt><dd>{#if m.labs?.length}{m.labs.join(', ')}{:else}<span class="role">Not recorded</span>{/if}</dd></div>
			<div><dt>First published</dt><dd>{partialDate(m.published)}</dd></div>
			{#if m.venue}<div><dt>Accepted at</dt><dd>{m.venue}</dd></div>{/if}
		</dl>
	</section>

	{#if data.about.length}
		<section class="d-sec" id="about">
			<header class="d-head">
				<p class="n">{num('about')}</p>
				<h2>In the catalogue</h2>
			</header>
			<ul class="d-rows with">
				{#each data.about as x (x.kind + x.id)}
					<li>
						<MakerLogo logo={x.logo} name={x.by ?? x.name} size={28} />
						<span class="wt"><a class="d-row-link" href={catalogPage(x.kind, x.id)}>{x.name}</a>{#if x.by}<span class="sub">{x.by}</span>{/if}</span>
						<span class="kind">{KIND[x.kind]}</span>
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	{#if data.news.length}
		<section class="d-sec" id="news">
			<header class="d-head">
				<p class="n">{num('news')}</p>
				<h2>In the news</h2>
			</header>
			<ul class="d-links">
				{#each data.news as n (n.slug)}<li><a href="/news/{n.slug}">{n.title}</a></li>{/each}
			</ul>
		</section>
	{/if}

	{#if m.links?.length}
		<section class="d-sec" id="links">
			<header class="d-head">
				<p class="n">{num('links')}</p>
				<h2>Links</h2>
			</header>
			<ul class="d-links cols">
				{#each m.links as l (l.url)}
					<li><a href={l.url} rel="external noopener nofollow">{l.label} <span aria-hidden="true">↗</span></a><span class="muted">{host(l.url)}</span></li>
				{/each}
			</ul>
		</section>
	{/if}

	<CatalogCorrect kind="paper" id={p.id} name={p.name} />
</div>

<style>
	/* The headline is a sentence, not a name: it gets the whole width. */
	.d-hero {
		grid-template-columns: minmax(0, 1fr);
	}
	h1 {
		max-width: 28ch;
		font-size: clamp(1.9rem, 3.8vw, 3rem);
		line-height: 1.08;
		letter-spacing: -0.03em;
		text-wrap: balance;
	}
	.by {
		max-width: 70ch;
		margin: 16px 0 0;
		font-weight: 600;
	}
	.by .muted {
		font-weight: 400;
	}
	.full {
		max-width: 70ch;
		margin: 4px 0 0;
		color: var(--muted);
	}
	.only {
		margin: 0 0 12px;
	}
	.finding {
		max-width: 60ch;
		margin: 0;
		font-size: 1.2rem;
		line-height: 1.45;
		color: var(--ink);
	}
	.claim {
		margin: 8px 0 20px;
		font-size: 0.86rem;
		color: var(--muted);
	}
	.role,
	.sub,
	.kind {
		font-weight: 400;
		color: var(--muted);
	}
	.with > li:first-child,
	.d-links li:first-child {
		border-top: 0;
	}
	.with > li {
		display: grid;
		grid-template-columns: 28px minmax(0, 1fr) auto;
		align-items: center;
		gap: 4px 14px;
		padding: 9px 0;
		font-size: 0.88rem;
	}
	.wt {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.wt a {
		font-size: 0.98rem;
		font-weight: 600;
		color: var(--ink);
		text-decoration: none;
	}
	.sub {
		font-size: 0.8rem;
	}
</style>
