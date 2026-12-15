<script lang="ts">
	// One service, for /providers/<id> and /apps/<id>: what it is, how it is used
	// and what it charges, then every catalog model it offers with its name there,
	// price, status and source.
	import Seo from '#lib/components/Seo.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import ScreenshotGallery from '#lib/components/ScreenshotGallery.svelte';
	import { APP_TYPE, BACKEND_LABEL, LOCAL_ACCESS, OFFER_LEVEL, PLATFORM_LABEL, SERVICE_ACCESS, SERVICE_KIND, isLocalService, offerLevel, priceText, type Service, type ServiceOffer } from '#lib/api.ts';
	/** A calendar date (YYYY-MM-DD) as words, without shifting it by time zone. */
	const when = (d: string) => new Date(d + 'T00:00:00Z').toLocaleDateString(undefined, { dateStyle: 'medium', timeZone: 'UTC' });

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
	const yamlPath = $derived(`benchmark/services/${s.id}.yaml`);
</script>

<Seo title={local ? `${s.name}: run music AI models on your own machine` : `${s.name}: music AI models offered`} description={s.meta.description} />

<div class="wrap page">
	<p class="eyebrow">{#if local}<a href="/apps">Apps</a>{:else}<a href="/providers">Providers</a>{/if}</p>
	<div class="head">
		<MakerLogo logo={s.logo} name={s.name} size={56} />
		<div>
			<h1>{s.name}</h1>
			<p class="tags">
				{#each s.meta.kinds as k (k)}<Tip text={SERVICE_KIND[k].tip}><span class="tag" class:own={k === 'official'}>{SERVICE_KIND[k].label}</span></Tip>{/each}
				<a class="site" href={s.meta.url} rel="external noopener">{host(s.meta.url)}</a>
			</p>
		</div>
	</div>
	<p class="lede">{s.meta.description}</p>
	{#if s.meta.screenshots?.length}
		<section id="screenshots" aria-labelledby="shots-title">
			<h2 id="shots-title">Screenshots</h2>
			<ScreenshotGallery service={s.id} name={s.name} shots={s.meta.screenshots} />
		</section>
	{/if}

	<dl class="facts">
		<div>
			<dt>Catalog models</dt>
			<dd>{s.offers.filter((o) => o.meta.status !== 'removed').length}</dd>
		</div>
		{#if s.meta.access?.length}
			<div>
				<dt>{local ? 'How you use it' : 'Ways to use it'}</dt>
				<dd>{s.meta.access.map((a) => (local ? LOCAL_ACCESS[a] : SERVICE_ACCESS[a])).filter(Boolean).join(', ')}</dd>
			</div>
		{/if}
		{#if s.meta.pricing}
			<div class="wide">
				<dt>{local ? 'Cost' : `Pricing${s.meta.pricing.free ? ' · free tier' : ''}`}</dt>
				<dd>
					{s.meta.pricing.summary ?? '—'}
					<a class="src" href={s.meta.pricing.source} rel="external noopener">source, {when(s.meta.pricing.as_of)}</a>
				</dd>
			</div>
		{/if}
		<div>
			<dt>Checked by MIB</dt>
			<dd>{when(s.meta.verified)}</dd>
		</div>
		{#if s.meta.app_type}
			<div>
				<dt>Type</dt>
				<dd>{APP_TYPE[s.meta.app_type].label}{s.meta.kinds.includes('hybrid') ? ', hybrid' : s.meta.kinds.includes('local') ? ', fully local' : ''}</dd>
			</div>
		{/if}
		{#if s.meta.built_on?.length}
			<div>
				<dt>Built on</dt>
				<dd>{#each s.meta.built_on as id, i (id)}{i ? ', ' : ''}<a href="/apps/{id}">{id}</a>{/each}</dd>
			</div>
		{/if}
		{#if s.meta.authors?.length}
			<div>
				<dt>Made by</dt>
				<dd>
					{#each s.meta.authors as a, i (a.name)}{i ? ', ' : ''}{#if a.url}<a href={a.url} rel="external noopener">{a.name}</a>{:else}{a.name}{/if}{#if a.role}{' '}<span class="muted small">({a.role})</span>{/if}{/each}
				</dd>
			</div>
		{/if}
		{#if s.meta.licence}
			<div>
				<dt>Licence</dt>
				<dd class="mono">{s.meta.licence}</dd>
			</div>
		{/if}
		{#if s.meta.release}
			<div>
				<dt>Latest release</dt>
				<dd>
					<a class="mono" href={s.meta.release.url} rel="external noopener">{s.meta.release.version}</a>{#if s.meta.release.prerelease}{' '}<span class="muted small">pre-release</span>{/if}{#if s.meta.release.date}{' '}<span class="muted small">· {when(s.meta.release.date)}</span>{/if}
				</dd>
			</div>
		{/if}
		{#if s.meta.platforms?.length}
			<div>
				<dt>Runs on</dt>
				<dd>{s.meta.platforms.map((p) => PLATFORM_LABEL[p]).join(', ')}</dd>
			</div>
		{/if}
		{#if s.meta.backends?.length}
			<div>
				<dt>Hardware</dt>
				<dd>{s.meta.backends.map((b) => BACKEND_LABEL[b]).join(', ')}</dd>
			</div>
		{/if}
		{#if s.meta.install}
			<div class="wide">
				<dt>Install</dt>
				<dd>{s.meta.install}</dd>
			</div>
		{/if}
		{#if s.meta.requirements}
			<div class="wide">
				<dt>Needs</dt>
				<dd>{s.meta.requirements}</dd>
			</div>
		{/if}
		{#if s.meta.vendor}
			<div>
				<dt>Maker</dt>
				<dd><a href="/vendors/{s.meta.vendor}">Its models’ maker</a></dd>
			</div>
		{/if}
	</dl>
	{#if s.meta.note}<p class="note">{s.meta.note}</p>{/if}


	<section aria-labelledby="models-title">
		<h2 id="models-title">Models offered</h2>
		{#if offers.length}
			<div class="scroll">
				<table class="offers">
					<thead>
						<tr>
							<th scope="col">Model</th>
							<th scope="col">Called there</th>
							<th scope="col">Access</th>
							<th scope="col">Price</th>
							<th scope="col"><Tip text="How sure MIB is that the service runs this model: tested, documented or advertised">Evidence</Tip></th>
							<th scope="col">Source</th>
						</tr>
					</thead>
					<tbody>
						{#each offers as o (o.model)}
							<tr class:gone={o.meta.status === 'removed'}>
								<th scope="row">
									<a class="m" href="/models/{o.model}"><MakerLogo logo={o.logo} name={o.vendorName} size={20} /><span>{o.modelName}<span class="by">{o.vendorName}</span></span></a>
								</th>
								<td class="mono small">{#if o.meta.url}<a href={o.meta.url} rel="external noopener">{o.meta.name ?? host(o.meta.url)}</a>{:else}{o.meta.name ?? '—'}{/if}</td>
								<td class="small">{access(o) || '—'}</td>
								<td class="small">{#if o.meta.price}{priceText(o.meta.price)}{#if o.meta.price.note}<span class="pnote">{o.meta.price.note}</span>{/if}{:else if s.meta.pricing?.model === 'free'}Free{:else}<span class="muted">Not recorded</span>{/if}</td>
								<td class="small">
									<Tip text={o.meta.note ?? (level(o) === 'tested' ? `MIB generates it here: ${o.testedBy.join(', ')}` : OFFER_LEVEL[level(o)].tip)}
										><span class="st {level(o)}">{OFFER_LEVEL[level(o)].label}</span></Tip
									>
								</td>
								<td class="small"><a href={o.meta.source} rel="external noopener">{host(o.meta.source)}</a></td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{:else}
			<p class="muted">No catalog model is matched to this service yet.</p>
		{/if}
	</section>

	{#if s.meta.links?.length}
		<section aria-labelledby="links-title">
			<h2 id="links-title">Links</h2>
			<ul class="links">
				{#each s.meta.links as l (l.url)}<li>
						{#if l.type && l.type !== 'other'}<span class="ltype small">{LINK_TYPE[l.type] ?? l.type}</span>{/if}<a href={l.url} rel="external noopener">{l.label}</a>
						<span class="muted small">{host(l.url)}</span>
					</li>{/each}
			</ul>
		</section>
	{/if}

	<p class="muted small foot">
		Prices are as the service states them on the day shown; they change often. Everything here comes from
		<a href="https://github.com/music-intelligence/music-intelligence-benchmark/blob/main/{yamlPath}" rel="external noopener" class="mono">{yamlPath}</a>:
		<a href="https://github.com/music-intelligence/music-intelligence-benchmark/edit/main/{yamlPath}" rel="external noopener">edit it on GitHub</a> if something is wrong.
	</p>
</div>

<style>
	.ltype {
		display: inline-block;
		min-width: 72px;
		color: var(--muted);
	}
	#screenshots {
		margin-top: 32px;
	}
	.page {
		padding-top: 40px;
		max-width: 1100px;
	}
	.eyebrow a {
		color: inherit;
	}
	.head {
		display: flex;
		align-items: center;
		gap: 16px;
	}
	.head h1 {
		margin: 0;
	}
	.tags {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 6px;
		margin: 8px 0 0;
	}
	.tag {
		padding: 1px 7px;
		border-radius: 6px;
		font-size: 0.75rem;
		background: color-mix(in srgb, var(--signal) 14%, transparent);
	}
	.tag.own {
		background: color-mix(in srgb, var(--ink) 9%, transparent);
	}
	.site {
		color: var(--muted);
		font-size: 0.88rem;
		margin-left: 4px;
	}
	.lede {
		margin-top: 18px;
		max-width: 76ch;
	}
	.facts {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
		gap: 12px;
		margin: 22px 0 0;
	}
	.facts > div {
		padding: 12px 14px;
		border: 1px solid var(--line);
		border-radius: 12px;
		background: var(--surface);
	}
	.facts .wide {
		grid-column: span 2;
	}
	dt {
		font-size: 0.78rem;
		color: var(--muted);
	}
	dd {
		margin: 4px 0 0;
	}
	.src {
		display: block;
		margin-top: 4px;
		font-size: 0.8rem;
		color: var(--muted);
	}
	.note {
		margin-top: 14px;
		color: var(--ink-2);
		font-size: 0.92rem;
		max-width: 80ch;
	}
	section {
		margin-top: 36px;
	}
	.scroll {
		overflow-x: auto;
		border: 1px solid var(--line);
		border-radius: var(--radius);
	}
	.offers {
		width: 100%;
		border-collapse: collapse;
		font-size: 0.9rem;
	}
	.offers th,
	.offers td {
		padding: 8px 12px;
		border-bottom: 1px solid var(--line);
		text-align: left;
		vertical-align: middle;
	}
	.offers thead th {
		font-size: 0.78rem;
		font-weight: 500;
		color: var(--muted);
	}
	.offers tbody tr:last-child > * {
		border-bottom: 0;
	}
	.offers tbody th {
		font-weight: 400;
	}
	.m {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		color: var(--ink);
		text-decoration: none;
	}
	.m:hover > span {
		text-decoration: underline;
	}
	.by {
		display: block;
		font-size: 0.76rem;
		color: var(--muted);
	}
	.gone {
		opacity: 0.6;
	}
	.st.advertised {
		color: var(--ink-2);
		font-style: italic;
	}
	.st.removed {
		color: var(--muted);
	}
	.small {
		font-size: 0.84rem;
	}
	.links {
		padding-left: 18px;
	}
	.foot {
		margin-top: 32px;
	}
	@media (max-width: 600px) {
		.facts .wide {
			grid-column: auto;
		}
	}
	.offers tbody th,
	.offers thead th {
		font-family: inherit;
		text-transform: none;
		letter-spacing: normal;
	}
	.offers tbody th {
		font-size: 0.86rem;
		font-weight: 400;
		color: var(--ink);
	}
	.pnote {
		display: block;
		color: var(--muted);
		font-size: 0.78rem;
	}
	.st.tested {
		color: var(--signal-ink, var(--signal));
		font-weight: 600;
	}
</style>
