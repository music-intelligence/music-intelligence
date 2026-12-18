<script lang="ts">
	// One service, for /services/<id> and /apps/<id>: what it is, how it is used
	// and what it charges, then every catalog model it offers with its name there,
	// price, status and source.
	import CatalogCorrect from '#lib/components/CatalogCorrect.svelte';
	import Seo from '#lib/components/Seo.svelte';
	import SectionBar from '#lib/components/SectionBar.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import ScreenshotGallery from '#lib/components/ScreenshotGallery.svelte';
	import { APP_TYPE, BACKEND_LABEL, LOCAL_ACCESS, OFFER_LEVEL, PLATFORM_LABEL, PLUGIN_FORMAT, SERVICE_ACCESS, SERVICE_KIND, isLocalService, offerLevel, priceText, serviceHref, type Service, type ServiceOffer } from '#lib/api.ts';
	/** A calendar date (YYYY-MM-DD) as words, without shifting it by time zone. */
	const when = (d: string) => new Date(d + 'T00:00:00Z').toLocaleDateString('en-GB', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' });

	let { service }: { service: Service } = $props();
	const s = $derived(service);
	const local = $derived(isLocalService(s));
	const offers = $derived([...s.offers].sort((a, b) => Number(a.meta.status === 'removed') - Number(b.meta.status === 'removed')));
	const level = (o: ServiceOffer) => offerLevel(o.meta, o.testedBy);
	const host = (url: string) => {
		try {
			return new URL(url).hostname.replace(/^www\./, '');
		} catch {
			return url;
		}
	};
	const access = (o: ServiceOffer) => (o.meta.access ?? s.meta.access ?? []).map((a) => SERVICE_ACCESS[a]).join(', ');
	const LINK_TYPE: Record<string, string> = { docs: 'Docs', pricing: 'Pricing', repo: 'Code', terms: 'Terms', download: 'Download', community: 'Community', models: 'Weights', video: 'Video' };
	const live = $derived(s.offers.filter((o) => o.meta.status !== 'removed'));
	const tested = $derived(live.filter((o) => level(o) === 'tested').length);
	const sections = $derived(
		(
			[
				['models', 'Models offered', true],
				['screenshots', 'Screenshots', !!s.meta.screenshots?.length],
				['links', 'Links', !!s.meta.links?.length]
			] as [string, string, boolean][]
		).filter((x) => x[2])
	);
	const num = (id: string) => String(sections.findIndex(([x]) => x === id) + 1).padStart(2, '0');
</script>

<Seo title={local ? `${s.name}: music AI ${s.meta.access?.includes('plugin') ? 'plugin' : 'app'}` : `${s.name}: music AI models offered`} description={s.meta.description} />

<div class="wrap d-page">
	<header class="d-hero">
		<div>
			<p class="d-kicker">
				{#if local}<a href="/apps">App</a>{:else}<a href="/services">Service</a>{/if}{#each s.meta.kinds as k (k)}<Tip text={SERVICE_KIND[k].tip}><span>{SERVICE_KIND[k].label}</span></Tip>{/each}
			</p>
			<div class="d-titled">
				<MakerLogo logo={s.logo} name={s.name} size={64} />
				<h1>{s.name}</h1>
			</div>
			<p class="d-desc">{s.meta.description}</p>
			<div class="d-actions">
				<a class="btn btn-primary" href={s.meta.url} rel="external noopener">{local ? 'Get it' : 'Open'} {host(s.meta.url)} ↗</a>
				{#if s.meta.vendor}<a class="d-link" href="/vendors/{s.meta.vendor}">Its models’ maker →</a>{/if}
			</div>
		</div>
		<a class="d-verdict" href="#models">
			<span class="d-v-k">Catalog models offered</span>
			<span class="d-v-n">{live.length}</span>
			<span class="d-v-place">{#if tested}<b>{tested}</b> of them tested by Music Intelligence{:else}None tested by Music Intelligence yet{/if}</span>
			<span class="d-v-sub">Checked by Music Intelligence on {when(s.meta.verified)}</span>
		</a>
	</header>

	<dl class="d-sheet">
		{#if s.meta.access?.length}
			<div>
				<dt>{local ? 'How you use it' : 'Ways to use it'}</dt>
				<dd>{s.meta.access.map((a) => (local ? LOCAL_ACCESS[a] : SERVICE_ACCESS[a])).filter(Boolean).join(', ')}</dd>
			</div>
		{/if}
		{#if s.meta.pricing}
			<div class="wide">
				<dt>{local ? 'Cost' : `Pricing${s.meta.pricing.free ? ' · free tier' : ''}`}</dt>
				<dd>{s.meta.pricing.summary ?? '—'}<a class="sub" href={s.meta.pricing.source} rel="external noopener">As of {when(s.meta.pricing.as_of)} · source ↗</a></dd>
			</div>
		{/if}
		{#if s.meta.app_type}
			<div><dt>Type</dt><dd>{APP_TYPE[s.meta.app_type].label}{s.meta.kinds.includes('hybrid') ? ', hybrid' : s.meta.kinds.includes('local') ? ', fully local' : ''}</dd></div>
		{/if}
		{#if s.meta.platforms?.length}<div><dt>Runs on</dt><dd>{s.meta.platforms.map((p) => PLATFORM_LABEL[p]).join(', ')}</dd></div>{/if}
		{#if s.meta.plugin_formats?.length}<div><dt>Plugin formats</dt><dd>{s.meta.plugin_formats.map((f) => PLUGIN_FORMAT[f]).join(', ')}</dd></div>{/if}
		{#if s.related?.length}<div><dt>Works with hardware</dt><dd>{#each s.related as r, i (r.id)}{i ? ', ' : ''}<a href={serviceHref(r)}>{r.name}</a>{/each}</dd></div>{/if}
		{#if s.meta.backends?.length}<div><dt>Hardware</dt><dd>{s.meta.backends.map((b) => BACKEND_LABEL[b]).join(', ')}</dd></div>{/if}
		{#if s.meta.release}
			<div>
				<dt>Latest release</dt>
				<dd>
					<a class="mono" href={s.meta.release.url} rel="external noopener">{s.meta.release.version}</a>
					<span class="sub">{s.meta.release.prerelease ? 'Pre-release' : ''}{s.meta.release.prerelease && s.meta.release.date ? ' · ' : ''}{s.meta.release.date ? when(s.meta.release.date) : ''}</span>
				</dd>
			</div>
		{/if}
		{#if s.meta.licence}<div><dt>Licence</dt><dd class="mono">{s.meta.licence}</dd></div>{/if}
		{#if s.meta.built_on?.length}
			<div><dt>Built on</dt><dd>{#each s.meta.built_on as id, i (id)}{i ? ', ' : ''}<a href="/apps/{id}">{id}</a>{/each}</dd></div>
		{/if}
		{#if s.meta.authors?.length}
			<div>
				<dt>Made by</dt>
				<dd>{#each s.meta.authors as a, i (a.name)}{i ? ', ' : ''}{#if a.url}<a href={a.url} rel="external noopener">{a.name}</a>{:else}{a.name}{/if}{#if a.role}{' '}<span class="role">({a.role})</span>{/if}{/each}</dd>
			</div>
		{/if}
		{#if s.meta.install}<div class="wide"><dt>Install</dt><dd class="plain">{s.meta.install}</dd></div>{/if}
		{#if s.meta.requirements}<div class="wide"><dt>Needs</dt><dd class="plain">{s.meta.requirements}</dd></div>{/if}
	</dl>
	{#if s.meta.note}<p class="d-note svc-note">{s.meta.note}</p>{/if}

	<SectionBar {sections} />

	<section class="d-sec" id="models">
		<header class="d-head">
			<p class="n">{num('models')}</p>
			<h2>Models offered</h2>
			<p class="aside"><b>{live.length}</b> from the catalog{#if tested}{' · '}<b>{tested}</b> tested{/if}</p>
		</header>
		<p class="d-note lead">Prices as the service states them on the day shown; they change often. <i>Tested</i> means Music Intelligence generates the model here; <i>documented</i> and <i>advertised</i> rest on the service’s own pages.</p>
		{#if offers.length}
			<ul class="d-rows offers">
				{#each offers as o (o.model)}
					<li class:gone={o.meta.status === 'removed'}>
						<span class="m">
							<MakerLogo logo={o.logo} name={o.vendorName} size={28} />
							<span class="mt"><a class="d-row-link" href="/models/{o.model}">{o.modelName}</a><span class="by">{o.vendorName}</span></span>
						</span>
						<span class="called">
							{#if o.meta.url}<a href={o.meta.url} rel="external noopener">{o.meta.name ?? host(o.meta.url)} ↗</a>{:else}{o.meta.name ?? ''}{/if}
							<span class="acc">{access(o)}</span>
						</span>
						<span class="price">
							{#if o.meta.price}{priceText(o.meta.price)}{#if o.meta.price.note}<span class="pnote">{o.meta.price.note}</span>{/if}{:else if s.meta.pricing?.model === 'free'}Free{:else}<span class="nr">Not recorded</span>{/if}
						</span>
						<span class="ev">
							<Tip text={o.meta.note ?? (level(o) === 'tested' ? `Music Intelligence generates it here: ${o.testedBy.join(', ')}` : OFFER_LEVEL[level(o)].tip)}><span class="lvl {level(o)}">{OFFER_LEVEL[level(o)].label}</span></Tip>
							<a class="src" href={o.meta.source} rel="external noopener">{host(o.meta.source)}</a>
						</span>
					</li>
				{/each}
			</ul>
		{:else}
			<p class="d-note">{local ? 'It uses a model of its own, or its maker doesn’t name one, so no catalog model is matched to it.' : 'No catalog model is matched to this service yet.'}</p>
		{/if}
	</section>

	{#if s.meta.screenshots?.length}
		<section class="d-sec" id="screenshots">
			<header class="d-head">
				<p class="n">{num('screenshots')}</p>
				<h2>Screenshots</h2>
			</header>
			<ScreenshotGallery service={s.id} name={s.name} shots={s.meta.screenshots} />
		</section>
	{/if}

	{#if s.meta.links?.length}
		<section class="d-sec" id="links">
			<header class="d-head">
				<p class="n">{num('links')}</p>
				<h2>Links</h2>
			</header>
			<ul class="d-links cols">
				{#each s.meta.links as l (l.url)}
					<li>
						<a href={l.url} rel="external noopener">{l.label} <span aria-hidden="true">↗</span></a>
						<span class="muted">{l.type && l.type !== 'other' ? `${LINK_TYPE[l.type] ?? l.type} · ` : ''}{host(l.url)}</span>
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	<CatalogCorrect kind="service" id={s.id} name={s.name} />
</div>

<style>
	.role {
		font-weight: 400;
		color: var(--muted);
	}
	.d-sheet dd.plain {
		font-weight: 400;
		font-size: 0.92rem;
		color: var(--ink-2);
	}
	.svc-note {
		margin-top: 16px;
	}
	.offers > li {
		display: grid;
		grid-template-columns: minmax(200px, 1.2fr) minmax(150px, 1fr) minmax(170px, 1.1fr) 150px;
		align-items: center;
		gap: 18px;
		padding: 12px 0;
	}
	.offers > li.gone {
		opacity: 0.55;
	}
	.m {
		display: flex;
		align-items: center;
		gap: 12px;
		min-width: 0;
	}
	.mt {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.mt a {
		color: var(--ink);
		font-weight: 600;
		text-decoration: none;
	}
	li:hover .mt a {
		color: var(--signal-ink);
	}
	.by,
	.acc,
	.pnote {
		font-size: 0.78rem;
		font-weight: 400;
		color: var(--muted);
	}
	.called {
		display: flex;
		flex-direction: column;
		min-width: 0;
		font-family: var(--font-mono);
		font-size: 0.8rem;
		color: var(--ink-2);
		overflow-wrap: anywhere;
	}
	.called a {
		color: var(--ink-2);
		text-decoration: none;
	}
	.called a:hover {
		color: var(--signal-ink);
	}
	.acc {
		font-family: var(--font-sans);
	}
	.price {
		display: flex;
		flex-direction: column;
		font-weight: 600;
	}
	.nr {
		font-weight: 400;
		color: var(--muted);
	}
	.ev {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		gap: 2px;
		text-align: right;
	}
	.lvl {
		font-family: var(--font-mono);
		font-size: 0.66rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		white-space: nowrap;
		color: var(--muted);
	}
	.lvl.tested {
		color: var(--signal-ink);
		font-weight: 600;
	}
	.lvl.tested::before {
		content: '✓ ';
	}
	.src {
		font-size: 0.76rem;
		color: var(--muted);
		text-decoration: none;
	}
	.src:hover {
		color: var(--signal-ink);
	}
	.d-links.cols {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 240px), 1fr));
		gap: 0 32px;
	}
	@media (max-width: 860px) {
		.offers > li {
			grid-template-columns: minmax(0, 1fr) auto;
			gap: 6px 14px;
		}
		.called {
			grid-column: 1 / -1;
			grid-row: 3;
		}
		.price {
			grid-row: 2;
			grid-column: 1 / -1;
		}
		.ev {
			grid-row: 1;
			grid-column: 2;
		}
	}
</style>
