<script lang="ts">
	// One device, for /hardware/<id>: what it is, what its trained models do and where they
	// run, the facts with their sources, and the catalog models and apps that go with it.
	import CatalogCorrect from '#lib/components/CatalogCorrect.svelte';
	import DevicePicture from '#lib/components/DevicePicture.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import ScreenshotGallery from '#lib/components/ScreenshotGallery.svelte';
	import SectionBar from '#lib/components/SectionBar.svelte';
	import Seo from '#lib/components/Seo.svelte';
	import VideoGallery from '#lib/components/VideoGallery.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import { DEVICE_RUNS, DEVICE_STATUS, DEVICE_TYPE, devicePrice, deviceRuns, partialDate, serviceHref, type Device, type DeviceFact, type Service } from '#lib/api.ts';

	let { service: s }: { service: Service } = $props();
	const d = $derived(s.meta.device as Device);
	const offers = $derived(s.offers.filter((o) => o.meta.status !== 'removed'));
	const apps = $derived(s.related ?? []);
	const host = (url: string) => {
		try {
			return new URL(url).hostname.replace(/^www\./, '');
		} catch {
			return url;
		}
	};
	// The evidence: every fact with a source, gathered by source and numbered in page order.
	const FACT: [DeviceFact, string][] = [['runs', 'Where it runs'], ['engine', 'Model or engine'], ['own_models', 'Takes your own models'], ['status', 'Status'], ['released', 'Date'], ['models', 'Models in the line'], ['processor', 'Processor'], ['connections', 'Connections']];
	const sources = $derived.by(() => {
		const all: { label: string; source: string; says?: string }[] = [{ label: 'What its AI does', source: d.source }];
		for (const [k, label] of FACT) if (d.evidence?.[k]) all.push({ label, ...d.evidence[k] });
		if (d.price) all.push({ label: 'Price', source: d.price.source, says: `Checked on ${partialDate(d.price.as_of)}.` });
		for (const x of d.specs ?? []) all.push(x);
		const by = new Map<string, { label: string; says?: string }[]>();
		for (const f of all) by.set(f.source, [...(by.get(f.source) ?? []), f]);
		return [...by].map(([url, facts]) => ({ url, facts }));
	});
	const refOf = (url?: string) => (url ? sources.findIndex((x) => x.url === url) + 1 : 0);
	const sections = $derived(
		(
			[
				['ai', 'Its AI', true],
				['facts', 'The device', true],
				['pictures', 'Pictures', !!s.meta.screenshots?.length],
				['videos', 'Videos', !!s.meta.videos?.length],
				['with', 'Goes with', offers.length + apps.length > 0],
				['sources', 'Sources', true],
				['links', 'Links', !!s.meta.links?.length]
			] as [string, string, boolean][]
		).filter((x) => x[2])
	);
	const num = (id: string) => String(sections.findIndex(([x]) => x === id) + 1).padStart(2, '0');
</script>

{#snippet ref(url?: string)}{@const n = refOf(url)}{#if n}<a class="ref mono" href="#source-{n}" aria-label="Source {n}">{n}</a>{/if}{/snippet}

<Seo title="{s.name}: music hardware with AI" description={`${s.meta.description} ${d.ai}`} />

<div class="wrap d-page">
	<header class="d-hero">
		<div>
			<p class="d-kicker">
				<a href="/hardware">Hardware</a><a href="/hardware?type={d.type}">{DEVICE_TYPE[d.type].label}</a><Tip text={DEVICE_STATUS[d.status].tip}><span>{DEVICE_STATUS[d.status].label}</span></Tip>
			</p>
			<div class="d-titled">
				{#if s.logo}<MakerLogo logo={s.logo} name={s.name} size={64} />{/if}
				<h1>{s.name}</h1>
			</div>
			<p class="d-desc">{s.meta.description}</p>
			<div class="d-actions"><a class="btn btn-primary" href={s.meta.url} rel="external noopener">Open {host(s.meta.url)} ↗</a></div>
		</div>
		<div class="pic"><DevicePicture service={s} /><p>Checked by Music Intelligence on {partialDate(s.meta.verified)}</p></div>
	</header>

	<SectionBar {sections} />

	<section class="d-sec" id="ai">
		<header class="d-head">
			<p class="n">{num('ai')}</p>
			<h2>Its AI</h2>
		</header>
		<p class="does">{d.ai}{@render ref(d.source)}</p>
		<dl class="d-sheet">
			<div class:wide={!!d.runs_note}>
				<dt>Where it runs{@render ref(d.evidence?.runs?.source)}</dt>
				<dd>
					{#if d.runs}{#each d.runs as r, i (r)}{i ? ', ' : ''}<Tip text={DEVICE_RUNS[r].tip}><span>{i ? DEVICE_RUNS[r].label.toLowerCase() : DEVICE_RUNS[r].label}</span></Tip>{/each}{:else}<span class="role">{deviceRuns(d)}</span>{/if}
					{#if d.runs_note}<span class="sub">{d.runs_note}</span>{/if}
				</dd>
			</div>
			<div><dt>Model or engine{@render ref(d.evidence?.engine?.source)}</dt><dd>{#if d.engine}{d.engine}{:else}<span class="role">Not named</span>{/if}</dd></div>
			<div class:wide={!!d.own_models_note}>
				<dt>Takes your own models{@render ref(d.evidence?.own_models?.source)}</dt>
				<dd>{#if d.own_models === undefined}{#if d.own_models_note}{d.own_models_note}{:else}<span class="role">Not stated</span>{/if}{:else}{d.own_models ? 'Yes' : 'No'}{#if d.own_models_note}<span class="sub">{d.own_models_note}</span>{/if}{/if}</dd>
			</div>
		</dl>
	</section>

	<section class="d-sec" id="facts">
		<header class="d-head">
			<p class="n">{num('facts')}</p>
			<h2>The device</h2>
		</header>
		<dl class="d-sheet">
			{#if s.meta.authors?.length}
				<div>
					<dt>Made by</dt>
					<dd>{#each s.meta.authors as a, i (a.name)}{i ? ', ' : ''}{#if a.url}<a href={a.url} rel="external noopener">{a.name}</a>{:else}{a.name}{/if}{#if a.role}{' '}<span class="role">({a.role})</span>{/if}{/each}</dd>
				</div>
			{/if}
			<div><dt>Status{@render ref(d.evidence?.status?.source)}</dt><dd>{DEVICE_STATUS[d.status].label}</dd></div>
			{#if d.released}<div><dt>{d.status === 'prototype' ? 'First shown' : d.status === 'pre-order' ? 'Announced' : 'Released'}{@render ref(d.evidence?.released?.source)}</dt><dd>{partialDate(d.released)}</dd></div>{/if}
			<div>
				<dt>Price{@render ref(d.price?.source)}</dt>
				<dd>
					{#if d.price}{devicePrice(d.price)}{#if d.price.note}{' '}<span class="role">{d.price.note}</span>{/if}<span class="sub">As of {partialDate(d.price.as_of)}</span>{:else}<span class="role">Not recorded</span>{/if}
				</dd>
			</div>
			{#if d.models?.length}<div class="wide"><dt>Models in the line{@render ref(d.evidence?.models?.source)}</dt><dd>{d.models.join(', ')}</dd></div>{/if}
			{#if d.processor}<div><dt>Processor{@render ref(d.evidence?.processor?.source)}</dt><dd>{d.processor}</dd></div>{/if}
			{#if d.connections}<div class="wide"><dt>Connections{@render ref(d.evidence?.connections?.source)}</dt><dd>{d.connections}</dd></div>{/if}
			{#each d.specs ?? [] as x (x.label)}<div class:wide={x.value.length > 44}><dt>{x.label}{@render ref(x.source)}</dt><dd>{x.value}</dd></div>{/each}
			{#if s.meta.licence}<div><dt>Code licence</dt><dd class="mono">{s.meta.licence}</dd></div>{/if}
		</dl>
		{#if s.meta.note}<p class="d-note note">{s.meta.note}</p>{/if}
	</section>

	{#if s.meta.screenshots?.length}
		<section class="d-sec" id="pictures">
			<header class="d-head">
				<p class="n">{num('pictures')}</p>
				<h2>Pictures</h2>
			</header>
			<ScreenshotGallery service={s.id} name={s.name} shots={s.meta.screenshots} />
		</section>
	{/if}

	{#if s.meta.videos?.length}
		<section class="d-sec" id="videos">
			<header class="d-head">
				<p class="n">{num('videos')}</p>
				<h2>Videos</h2>
			</header>
			<VideoGallery service={s.id} videos={s.meta.videos} />
		</section>
	{/if}

	{#if offers.length || apps.length}
		<section class="d-sec" id="with">
			<header class="d-head">
				<p class="n">{num('with')}</p>
				<h2>Goes with</h2>
			</header>
			<ul class="d-rows with">
				{#each apps as a (a.id)}
					<li><MakerLogo logo={a.logo} name={a.name} size={28} /><a class="d-row-link" href={serviceHref(a)}>{a.name}</a><span>App</span></li>
				{/each}
				{#each offers as o (o.model)}
					<li><MakerLogo logo={o.logo} name={o.vendorName} size={28} /><a class="d-row-link" href="/models/{o.model}">{o.modelName}</a><span>Model it runs · {o.vendorName}</span></li>
				{/each}
			</ul>
		</section>
	{/if}

	<section class="d-sec" id="sources">
		<header class="d-head">
			<p class="n">{num('sources')}</p>
			<h2>Sources</h2>
			<p class="aside">The numbers above lead here</p>
		</header>
		<ol class="sources">
			{#each sources as x, i (x.url)}
				<li id="source-{i + 1}">
					<span class="mono n">{i + 1}</span>
					<div>
						<a class="src" href={x.url} rel="external noopener">{s.meta.links?.find((l) => l.url === x.url)?.label ?? host(x.url)} ↗</a>
						<span class="where">{x.url.replace(/^https?:\/\/(www\.)?/, '').replace(/\/$/, '')}</span>
					</div>
					<ul>
						{#each x.facts as f (f.label)}<li><b>{f.label}</b>{#if f.says}<span>{f.says}</span>{/if}</li>{/each}
					</ul>
				</li>
			{/each}
		</ol>
	</section>

	{#if s.meta.links?.length}
		<section class="d-sec" id="links">
			<header class="d-head">
				<p class="n">{num('links')}</p>
				<h2>Links</h2>
			</header>
			<ul class="d-links cols">
				{#each s.meta.links as l (l.url)}
					<li><a href={l.url} rel="external noopener">{l.label} <span aria-hidden="true">↗</span></a><span class="muted">{host(l.url)}</span></li>
				{/each}
			</ul>
		</section>
	{/if}

	<CatalogCorrect kind="service" id={s.id} name={s.name} />
</div>

<style>
	.pic {
		align-self: center;
	}
	.pic p {
		margin: 10px 0 0;
		font-size: 0.8rem;
		color: var(--muted);
	}
	.does {
		max-width: 62ch;
		margin: 4px 0 26px;
		font-size: 1.15rem;
		line-height: 1.55;
		color: var(--ink);
	}
	.role {
		font-weight: 400;
		color: var(--muted);
	}
	.note {
		margin-top: 16px;
	}
	.ref {
		display: inline-block;
		margin-left: 5px;
		padding: 1px 5px;
		border-radius: 4px;
		background: var(--surface-2);
		font-size: 0.62rem;
		line-height: 1.4;
		letter-spacing: 0;
		vertical-align: 0.15em;
		color: var(--muted);
		text-decoration: none;
	}
	.ref:hover {
		background: var(--signal);
		color: #fff;
	}
	.sources {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.sources > li {
		display: grid;
		grid-template-columns: 28px minmax(0, 1fr) minmax(0, 2fr);
		gap: 6px 20px;
		padding: 18px 0;
		border-top: 1px solid var(--line);
	}
	.sources > li:target .n {
		color: var(--signal-ink);
	}
	.sources .n {
		font-size: 0.78rem;
		line-height: 1.6;
		color: var(--muted);
	}
	.src {
		font-weight: 600;
		color: var(--ink);
		text-decoration: none;
	}
	.where {
		display: block;
		margin-top: 2px;
		overflow: hidden;
		font-size: 0.78rem;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: var(--muted);
	}
	.sources ul {
		display: grid;
		gap: 8px;
		margin: 0;
		padding: 0;
		font-size: 0.9rem;
		list-style: none;
	}
	.sources ul li {
		display: grid;
		grid-template-columns: minmax(0, 150px) minmax(0, 1fr);
		gap: 14px;
	}
	.sources b {
		font-weight: 550;
	}
	.sources ul span {
		color: var(--ink-2);
	}
	@media (max-width: 760px) {
		.sources > li {
			grid-template-columns: 22px minmax(0, 1fr);
		}
		.sources > li > ul {
			grid-column: 2;
		}
		.sources ul li {
			grid-template-columns: minmax(0, 1fr);
			gap: 1px;
		}
	}
	.with > li {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		align-items: center;
		gap: 14px;
		padding: 12px 0;
	}
	.with a {
		font-weight: 600;
		color: var(--ink);
		text-decoration: none;
	}
	.with span {
		font-size: 0.84rem;
		color: var(--muted);
	}
	.d-links.cols {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 240px), 1fr));
		gap: 0 32px;
	}
</style>
