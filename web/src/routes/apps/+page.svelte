<script lang="ts">
	// Software to run music AI models on your own machine: free programs, each
	// with how you use it (desktop app, web UI, command line, HTTP API), its
	// licence and the catalog models it runs, then a grid of which app runs which
	// model. Online services are under /providers.
	import Seo from '#lib/components/Seo.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import OfferGrid from '#lib/components/OfferGrid.svelte';
	import ServiceTabs from '#lib/components/ServiceTabs.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import { OFFER_LEVEL, isLocalService, offerLevel, serviceHref, type Service, type ServiceAccess, type ServiceOffer } from '#lib/api.ts';
	/** A calendar date (YYYY-MM-DD) as words, without shifting it by time zone. */
	const when = (d: string) => new Date(d + 'T00:00:00Z').toLocaleDateString(undefined, { dateStyle: 'medium', timeZone: 'UTC' });

	let { data } = $props();
	const live = (o: ServiceOffer) => o.meta.status !== 'removed';
	const apps = $derived(
		data.services
			.filter(isLocalService)
			.sort((a, b) => b.offers.filter(live).length - a.offers.filter(live).length || a.name.localeCompare(b.name))
	);
	const providers = $derived(data.services.filter((s) => !isLocalService(s)).length);
	const level = (o: ServiceOffer) => offerLevel(o.meta, o.testedBy);
	const tested = (s: Service) => s.offers.filter((o) => level(o) === 'tested').length;

	// How you use a program on your own machine.
	const RUN: Partial<Record<ServiceAccess, string>> = { desktop: 'Desktop app', web: 'Web UI', cli: 'Command line', api: 'HTTP API', mobile: 'Mobile' };
	const ways = (s: Service) => (s.meta.access ?? []).map((a) => RUN[a]).filter(Boolean);
	const repo = (s: Service) => s.meta.links?.find((l) => l.type === 'repo')?.url ?? s.meta.url;
	const host = (url: string) => {
		try {
			const u = new URL(url);
			return u.hostname === 'github.com' ? u.pathname.slice(1) : u.hostname.replace(/^www\./, '');
		} catch {
			return url;
		}
	};
</script>

<Seo title="Apps to run music AI models on your own machine" description="Free software to run open music AI models locally: what each app runs, how you use it, and which ones MIB uses itself." />

<div class="wrap page">
	<ServiceTabs on="apps" {providers} apps={apps.length} />
	<h1>Run the models yourself</h1>
	<p class="lede">
		Open-weight models can run on your own computer, free, with your music staying on it. These programs load the weights for you. Each lists the
		<a href="/models">catalog models</a> it runs; <span class="ok">✓ MIB runs</span> marks the ones MIB generates its own benchmark entries with. Hosted services are under
		<a href="/providers">Providers</a>.
	</p>

	<ul class="apps">
		{#each apps as s (s.id)}
			{@const offers = s.offers.filter(live)}
			<li class="app">
				<div class="top">
					<a class="name" href={serviceHref(s)}><MakerLogo logo={s.logo} name={s.name} size={40} /><span>{s.name}</span></a>
					{#if tested(s)}<Tip text="MIB generates {tested(s)} of its benchmark entries’ models with {s.name}"><span class="badge">MIB uses it</span></Tip>{/if}
				</div>
				<p class="desc">{s.meta.description}</p>
				{#if ways(s).length}
					<p class="ways">{#each ways(s) as w (w)}<span class="way">{w}</span>{/each}</p>
				{/if}
				<p class="facts small">
					<a class="mono" href={repo(s)} rel="external noopener">{host(repo(s))}</a>
					{#if s.meta.pricing?.summary}<span class="muted">{s.meta.pricing.summary}</span>{/if}
				</p>
				<div class="runs">
					<p class="h small muted">Runs {offers.length} catalog {offers.length === 1 ? 'model' : 'models'}</p>
					<ul>
						{#each offers as o (o.model)}
							{@const l = level(o)}
							<li>
								<a href="/models/{o.model}"><MakerLogo logo={o.logo} name={o.vendorName} size={16} />{o.modelName}</a>
								{#if l === 'tested'}<Tip text="MIB’s {o.testedBy.join(', ')}"><span class="ok small">✓ MIB runs</span></Tip>
								{:else if l !== 'documented'}<Tip text={OFFER_LEVEL[l].tip}><span class="muted small">{OFFER_LEVEL[l].label.toLowerCase()}</span></Tip>{/if}
							</li>
						{/each}
					</ul>
				</div>
				{#if s.meta.note}<p class="note small muted">{s.meta.note}</p>{/if}
				<p class="checked small muted">Checked {when(s.meta.verified)} · <a href={serviceHref(s)}>details and sources</a></p>
			</li>
		{/each}
	</ul>

	{#if apps.length > 1}
		<section class="grid-sec" aria-labelledby="grid-title">
			<h2 id="grid-title">Which app runs which model</h2>
			<OfferGrid cols={apps} note="Catalog models each app runs." />
		</section>
	{/if}

	<p class="muted small foot">
		Every app comes from a file in <a href="https://github.com/music-intelligence/music-intelligence-benchmark/tree/main/benchmark/services" rel="external noopener" class="mono"
			>benchmark/services</a
		>, with its sources. Know an app that is missing? Add it there or open an issue.
	</p>
</div>

<style>
	.page {
		padding-top: 40px;
	}
	.apps {
		list-style: none;
		padding: 0;
		margin: 28px 0 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(420px, 1fr));
		gap: 16px;
	}
	.app {
		display: flex;
		flex-direction: column;
		gap: 10px;
		padding: 20px;
		border: 1px solid var(--line);
		border-radius: var(--radius);
		background: var(--surface, var(--bg));
	}
	.top {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
	}
	.name {
		display: inline-flex;
		align-items: center;
		gap: 12px;
		color: inherit;
		text-decoration: none;
		font-size: 1.2rem;
		font-weight: 500;
	}
	.name:hover span {
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	.badge {
		padding: 2px 8px;
		border-radius: 999px;
		font-size: 0.72rem;
		background: color-mix(in srgb, var(--signal) 16%, transparent);
		color: var(--ink);
		white-space: nowrap;
	}
	.desc {
		margin: 0;
		color: var(--ink-2);
		font-size: 0.93rem;
	}
	.ways {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
		margin: 0;
	}
	.way {
		padding: 2px 9px;
		border: 1px solid var(--line-strong);
		border-radius: 6px;
		font-size: 0.78rem;
		color: var(--ink-2);
	}
	.facts,
	.note,
	.checked {
		font-size: 0.82rem;
		color: var(--muted);
	}
	.facts {
		display: flex;
		flex-wrap: wrap;
		gap: 2px 12px;
		margin: 0;
	}
	.facts a {
		color: var(--ink-2);
	}
	.runs {
		border-top: 1px solid var(--line);
		padding-top: 10px;
	}
	.runs .h {
		margin: 0 0 6px;
	}
	.runs ul {
		list-style: none;
		padding: 0;
		margin: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(190px, 1fr));
		gap: 4px 14px;
	}
	.runs li {
		display: flex;
		align-items: center;
		gap: 6px;
		font-size: 0.88rem;
		min-width: 0;
	}
	.runs li a {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		color: var(--ink);
		text-decoration: none;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.runs li a:hover {
		text-decoration: underline;
	}
	.ok {
		color: var(--signal-ink, var(--signal));
		font-weight: 600;
		white-space: nowrap;
	}
	.note,
	.checked {
		margin: 0;
	}
	.checked {
		margin-top: auto;
	}
	.grid-sec {
		margin-top: 48px;
	}
	.grid-sec h2 {
		margin-bottom: 0;
	}
	.foot {
		margin-top: 32px;
	}
	@media (max-width: 520px) {
		.apps {
			grid-template-columns: 1fr;
		}
	}
</style>
