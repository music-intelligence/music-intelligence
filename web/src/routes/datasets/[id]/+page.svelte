<script lang="ts">
	// One dataset: what is in it, where its music comes from (with the source that says so),
	// on what terms it can be had, and the catalog models trained on it. Never its files.
	import CatalogCorrect from '#lib/components/CatalogCorrect.svelte';
	import FamilyChip from '#lib/components/FamilyChip.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import PaperRows from '#lib/components/PaperRows.svelte';
	import { PAPERS_PUBLIC } from '#lib/papers.ts';
	import SectionBar from '#lib/components/SectionBar.svelte';
	import Seo from '#lib/components/Seo.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import { partialDate } from '#lib/api.ts';
	import { ACCESS, BASIS, CONTENT, MADE_FROM, MUSIC_SOURCE, USE, DATASETS_PUBLIC, datasetSize } from '#lib/datasets.ts';
	import { ELSEWHERE } from '#lib/elsewhere.ts';

	let { data } = $props();
	const d = $derived(data.dataset);
	const m = $derived(d.meta);
	const from = $derived(m.music_source);
	const pirated = $derived(from?.value === 'pirated');
	const families = $derived((m.families ?? []).map((c) => data.families.find((f) => f.code === c)).filter((f) => !!f));
	const test = $derived(ELSEWHERE.find((e) => e.id === d.id));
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
				['facts', 'The dataset', true],
				['source', 'Its music', true],
				['models', 'Models trained on it', true],
				['papers', 'Papers', data.papers.length > 0],
				['links', 'Links', !!m.links?.length]
			] as [string, string, boolean][]
		).filter((x) => x[2])
	);
	const num = (id: string) => String(sections.findIndex(([x]) => x === id) + 1).padStart(2, '0');
</script>

<Seo title="{d.name}: music dataset" description={m.description} image={DATASETS_PUBLIC ? `/og/datasets/${d.id}.png` : undefined} imageAlt={DATASETS_PUBLIC ? `${d.name} in the Music Intelligence directory` : undefined} noindex={!DATASETS_PUBLIC} />

<div class="wrap d-page" class:admin-only={!DATASETS_PUBLIC}>
	<header class="d-hero">
		<div>
			<p class="d-kicker">
				<a href="/datasets">Datasets</a>{#each m.contents as c (c)}<a href="/datasets?contents={c}">{CONTENT[c].label}</a>{/each}
			</p>
			{#if !DATASETS_PUBLIC}<p class="only"><span class="admin-tag">Admins only</span></p>{/if}
			<div class="d-titled">
				{#if d.logo}<MakerLogo logo={d.logo} name={m.publisher} size={64} />{/if}
				<h1>{d.name}</h1>
			</div>
			<p class="d-desc">{m.description}</p>
			<div class="d-actions"><a class="btn btn-primary" href={m.url} rel="external noopener nofollow">{pirated ? `About it on ${host(m.url)}` : `Open ${host(m.url)}`} ↗</a></div>
		</div>
	</header>

	<SectionBar {sections} />

	<section class="d-sec" id="facts">
		<header class="d-head">
			<p class="n">{num('facts')}</p>
			<h2>The dataset</h2>
			<p class="aside">Checked on {partialDate(m.verified)}</p>
		</header>
		<dl class="d-sheet">
			<div><dt>Publisher</dt><dd>{#if m.vendor}<a href="/vendors/{m.vendor}">{m.publisher}</a>{:else}{m.publisher}{/if}</dd></div>
			{#if m.released}<div><dt>Published</dt><dd>{partialDate(m.released)}</dd></div>{/if}
			<div>
				<dt>Size</dt>
				<dd>
					{#if datasetSize(d)}{datasetSize(d)}{:else}<span class="role">Not recorded</span>{/if}{#if m.size?.note && m.size.note !== datasetSize(d)}<span class="sub">{m.size.note}</span>{/if}{#if m.size?.source}<a class="sub" href={m.size.source} rel="external noopener nofollow">Source ↗</a>{/if}
				</dd>
			</div>
			<div><dt>Contents</dt><dd>{#each m.contents as c, i (c)}{i ? ', ' : ''}<Tip text={CONTENT[c].tip}><span>{i ? CONTENT[c].label.toLowerCase() : CONTENT[c].label}</span></Tip>{/each}</dd></div>
			<div><dt>Used for</dt><dd>{#each m.used_for as u, i (u)}{i ? ', ' : ''}<Tip text={USE[u].tip}><span>{i ? USE[u].label.toLowerCase() : USE[u].label}</span></Tip>{/each}{#if test}<a class="sub" href="/benchmarks/elsewhere#{test.id}">How it is used as a test</a>{/if}</dd></div>
			{#if families.length}<div><dt>Useful for</dt><dd class="does">{#each families as f (f!.code)}<FamilyChip family={f!} />{/each}</dd></div>{/if}
			<div><dt>Access</dt><dd>{#if m.access}<Tip text={ACCESS[m.access].tip}><span>{ACCESS[m.access].label}</span></Tip>{:else}<span class="role">Not checked yet</span>{/if}</dd></div>
			<div class:wide={!!m.licence?.note}>
				<dt>Licence of the dataset</dt>
				<dd>{#if m.licence}{#if m.licence.url}<a href={m.licence.url} rel="external noopener nofollow">{m.licence.name} ↗</a>{:else}{m.licence.name}{/if}{#if m.licence.note}<span class="sub">{m.licence.note}</span>{/if}{:else}<span class="role">Not stated</span>{/if}</dd>
			</div>
		</dl>
		{#if m.note}<p class="d-note">{m.note}</p>{/if}
	</section>

	<section class="d-sec" id="source">
		<header class="d-head">
			<p class="n">{num('source')}</p>
			<h2>Its music</h2>
		</header>
		{#if from}
			<p class="from">{MUSIC_SOURCE[from.value].label}</p>
			<p class="means">{MUSIC_SOURCE[from.value].tip}. <a href={from.source} rel="external noopener nofollow">Source: {host(from.source)} ↗</a></p>
			{#if from.note}<p class="means">{from.note}</p>{/if}
		{:else}
			<p class="means">Nobody has checked yet where its music comes from.</p>
		{/if}
		{#if m.made_from || m.credits?.length}
			<dl class="d-sheet">
				{#if m.made_from}<div><dt>Made from</dt><dd>{MADE_FROM[m.made_from]}</dd></div>{/if}
				{#if m.credits?.length}<div class="wide"><dt>Whose music it holds</dt><dd>{m.credits.join(', ')}</dd></div>{/if}
			</dl>
		{/if}
		<p class="d-note">
			{#if pirated}Music Intelligence documents this dataset because it matters to how models are made. It does not link to the files.{:else}The licence of a dataset and the rights to the music in it can differ. This is a summary of what its sources say, not legal advice.{/if}
		</p>
	</section>

	<section class="d-sec" id="models">
		<header class="d-head">
			<p class="n">{num('models')}</p>
			<h2>Models trained on it</h2>
			<p class="aside"><b>{data.models.length}</b> in the catalogue</p>
		</header>
		{#if data.models.length}
			<ul class="d-rows with">
				{#each data.models as x (x.id)}
					<li>
						<MakerLogo logo={x.logo} name={x.vendorName} size={28} />
						<span class="wt"><a class="d-row-link" href="/models/{x.id}">{x.name}</a><span class="sub">{x.vendorName}{#if x.note}{' · '}{x.note}{/if}</span></span>
						<span class="basis b-{x.basis}"><Tip text={BASIS[x.basis].tip}><span>{BASIS[x.basis].label}</span></Tip></span>
						<a class="src" href={x.source} rel="external noopener nofollow">{host(x.source)} ↗</a>
					</li>
				{/each}
			</ul>
		{:else}
			<p class="d-note">No model in the catalogue is recorded as trained on it. Many makers do not say what they used.</p>
		{/if}
	</section>

	{#if data.papers.length}
		<section class="d-sec" class:admin-only={!PAPERS_PUBLIC} id="papers">
			<header class="d-head">
				<p class="n">{num('papers')}</p>
				<h2>Papers</h2>
				{#if !PAPERS_PUBLIC}<p class="aside"><span class="admin-tag">Admins only</span></p>{/if}
			</header>
			<PaperRows papers={data.papers} />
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

	<CatalogCorrect kind="dataset" id={d.id} name={d.name} />
</div>

<style>
	.only {
		margin: 0 0 12px;
	}
	.d-sec :global(.d-sheet) {
		margin-top: 0;
		border-top: 0;
	}
	#source .d-sheet {
		margin-top: 24px;
		border-top: 1px solid var(--line);
	}
	.role {
		font-weight: 400;
		color: var(--muted);
	}
	.does {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.from {
		margin: 0;
		font-size: 1.3rem;
		font-weight: 650;
		letter-spacing: -0.02em;
	}
	.means {
		max-width: 72ch;
		margin: 6px 0 0;
		color: var(--ink-2);
	}
	.with > li:first-child,
	#links li:first-child {
		border-top: 0;
	}
	.with > li {
		display: grid;
		grid-template-columns: 28px minmax(0, 1fr) auto 180px;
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
	.sub,
	.basis {
		color: var(--muted);
	}
	.sub {
		font-size: 0.8rem;
	}
	.src {
		position: relative;
		z-index: 1;
		overflow: hidden;
		text-align: right;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: var(--muted);
		text-decoration: none;
	}
	.src:hover {
		color: var(--signal-ink);
	}
	@media (max-width: 720px) {
		.with > li {
			grid-template-columns: 28px minmax(0, 1fr) auto;
		}
		.basis {
			grid-column: 2;
			grid-row: 2;
		}
		.src {
			grid-column: 3;
			grid-row: 2;
			max-width: 130px;
		}
		.wt {
			grid-column: 2 / -1;
		}
	}
</style>
