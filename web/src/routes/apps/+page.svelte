<script lang="ts">
	// Software you install to use music AI models, one full-width row each:
	// its featured screenshot, who makes it, how you use it, where it runs, and
	// the catalog models it offers. Two groups: programs that run the models on
	// your own machine, and hybrid apps, installed but rendering in the maker's
	// cloud. Then a grid of which app runs which model. Online services are
	// under /providers.
	import Seo from '#lib/components/Seo.svelte';
	import ViewSwitch, { type ListView } from '#lib/components/ViewSwitch.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import OfferGrid from '#lib/components/OfferGrid.svelte';
	import ServiceTabs from '#lib/components/ServiceTabs.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import { APP_TYPE, LOCAL_ACCESS, OFFER_LEVEL, PLATFORM_LABEL, isLocalService, screenshotSrc, offerLevel, serviceHref, type AppType, type Service, type ServiceOffer } from '#lib/api.ts';
	/** A calendar date (YYYY-MM-DD) as words, without shifting it by time zone. */
	const when = (d: string) => new Date(d + 'T00:00:00Z').toLocaleDateString(undefined, { dateStyle: 'medium', timeZone: 'UTC' });

	let { data } = $props();
	const live = (o: ServiceOffer) => o.meta.status !== 'removed';
	const apps = $derived(
		data.services.filter(isLocalService).sort((a, b) => b.offers.filter(live).length - a.offers.filter(live).length || a.name.localeCompare(b.name))
	);
	const hybrid = (s: Service) => s.meta.kinds.includes('hybrid');
	const local = (s: Service) => s.meta.kinds.includes('local');
	// Grouped by what kind of software it is; where its AI runs is a badge (Hybrid).
	const TYPES: AppType[] = ['studio', 'voice', 'instrument', 'engine', 'workflow', 'utility'];
	const groups = $derived(
		TYPES.map((t) => ({ id: t, title: APP_TYPE[t].plural, lede: APP_TYPE[t].lede, list: apps.filter((s) => (s.meta.app_type ?? 'studio') === t) })).filter((g) => g.list.length)
	);
	const byId = $derived(new Map(apps.map((s) => [s.id, s])));
	/** The apps that run their models through this one. */
	const usedBy = (s: Service) => apps.filter((x) => x.meta.built_on?.includes(s.id));
	const providers = $derived(data.services.filter((s) => !isLocalService(s)).length);
	const level = (o: ServiceOffer) => offerLevel(o.meta, o.testedBy);
	const tested = (s: Service) => s.offers.filter((o) => level(o) === 'tested').length;

	// Cards (a full row each, with its screenshot) or one compact table; one
	// switch for every group, remembered on this device.
	let layout = $state<ListView>('table');
	type SortKey = 'name' | 'models' | 'checked';
	let sortKey = $state<SortKey | null>(null);
	let sortDir = $state<1 | -1>(1);
	const sortBy = (k: SortKey) => {
		if (sortKey === k) sortDir = sortDir === 1 ? -1 : 1;
		else {
			sortKey = k;
			sortDir = k === 'name' ? 1 : -1;
		}
	};
	const aria = (k: SortKey) => (sortKey === k ? (sortDir === 1 ? 'ascending' : 'descending') : 'none');
	/** A group's apps in the table's order; sorting keeps the groups. */
	const sorted = (list: Service[]) => {
		const k = sortKey;
		if (!k) return list;
		const val = (s: Service): number | string => (k === 'name' ? s.name.toLowerCase() : k === 'models' ? s.offers.filter(live).length : s.meta.verified);
		return [...list].sort((a, b) => {
			const x = val(a),
				y = val(b);
			return (x < y ? -1 : x > y ? 1 : 0) * sortDir;
		});
	};

	const ways = (s: Service) => (s.meta.access ?? []).map((a) => LOCAL_ACCESS[a]).filter(Boolean);
	const featured = (s: Service) => s.meta.screenshots?.find((x) => x.featured) ?? s.meta.screenshots?.[0];
	const home = (s: Service) => s.meta.links?.find((l) => l.type === 'repo')?.url ?? s.meta.url;
	const host = (url: string) => {
		try {
			const u = new URL(url);
			return u.hostname === 'github.com' ? u.pathname.slice(1) : u.hostname.replace(/^www\./, '');
		} catch {
			return url;
		}
	};
</script>

{#snippet row(s: Service)}
	{@const offers = s.offers.filter(live)}
	{@const shot = featured(s)}
	{@const more = (s.meta.screenshots?.length ?? 0) - 1}
	<li class="app" class:has-shot={!!shot} id={s.id}>
		{#if shot}
			<a class="shot" href="{serviceHref(s)}#screenshots" aria-label="{s.name} screenshots"
				><img src={screenshotSrc(s.id, shot.file)} alt="{s.name}: {shot.caption}" loading="lazy" />{#if more > 0}<span class="more small">+{more} more</span>{/if}</a
			>
		{/if}
		<div class="info">
			<div class="top">
				<a class="name" href={serviceHref(s)}><MakerLogo logo={s.logo} name={s.name} size={40} /><span>{s.name}</span></a>
				{#if hybrid(s)}<Tip text="Installed on your machine; its AI runs in the maker’s cloud"><span class="badge cloud">Hybrid</span></Tip
					>{:else if local(s)}<Tip text="Runs the models on your own machine, offline"><span class="badge local">Fully local</span></Tip>{/if}
				{#if s.meta.kinds.includes('official')}<Tip text="Made by the maker of the models it runs"><span class="badge own">Maker’s own</span></Tip>{/if}
				{#if tested(s)}<Tip text="MIB generates {tested(s)} of its benchmark entries’ models with {s.name}"><span class="badge">MIB uses it</span></Tip>{/if}
			</div>
			{#if s.meta.authors?.length}
				<p class="by">
					by {#each s.meta.authors.filter((a) => a.role !== 'upstream engine') as a, i (a.name)}{i ? ', ' : ''}{#if a.url}<a href={a.url} rel="external noopener">{a.name}</a>{:else}{a.name}{/if}{/each}
				</p>
			{/if}
			<p class="desc">{s.meta.description}</p>
			{#if s.meta.built_on?.length || usedBy(s).length}
				<p class="rel">
					{#if s.meta.built_on?.length}<span class="rel-k">Built on</span><span>{#each s.meta.built_on as id, i (id)}{i ? ', ' : ''}{#if byId.get(id)}<a href="#{id}">{byId.get(id)?.name}</a>{:else}{id}{/if}{/each}</span>{/if}
					{#if usedBy(s).length}<span class="rel-k">Used by</span><span>{#each usedBy(s) as x, i (x.id)}{i ? ', ' : ''}<a href="#{x.id}">{x.name}</a>{/each}</span>{/if}
				</p>
			{/if}
			<dl class="facts">
				{#if ways(s).length}<div><dt>Use it as</dt><dd>{ways(s).join(', ')}</dd></div>{/if}
				{#if s.meta.platforms?.length}<div><dt>Runs on</dt><dd>{s.meta.platforms.map((p) => PLATFORM_LABEL[p]).join(', ')}</dd></div>{/if}
				{#if s.meta.licence}<div><dt>Licence</dt><dd class="mono">{s.meta.licence}</dd></div>{/if}
				{#if s.meta.release}<div>
						<dt>Latest</dt>
						<dd><a class="mono" href={s.meta.release.url} rel="external noopener">{s.meta.release.version}</a>{s.meta.release.prerelease ? ' (pre-release)' : ''}</dd>
					</div>{/if}
				{#if s.meta.pricing?.summary}<div class="wide"><dt>Cost</dt><dd>{s.meta.pricing.summary}</dd></div>{/if}
				{#if s.meta.requirements}<div class="wide"><dt>Needs</dt><dd>{s.meta.requirements}</dd></div>{/if}
			</dl>
			<p class="links small">
				<a class="mono" href={home(s)} rel="external noopener">{host(home(s))}</a>
				{#each (s.meta.links ?? []).filter((l) => l.url !== home(s) && ['docs', 'download', 'community'].includes(l.type ?? '')).slice(0, 3) as l (l.url)}<a href={l.url} rel="external noopener">{l.label}</a>{/each}
				<a href={serviceHref(s)}>All details →</a>
			</p>
		</div>
		<div class="runs">
			<p class="h small muted">{hybrid(s) ? 'Offers' : 'Runs'} {offers.length} catalog {offers.length === 1 ? 'model' : 'models'}</p>
			<ul>
				{#each offers as o (o.model)}
					{@const l = level(o)}
					<li class:t={l === 'tested'}>
						<a href="/models/{o.model}"><MakerLogo logo={o.logo} name={o.vendorName} size={16} />{o.modelName}</a>
						{#if l === 'tested'}<Tip text="MIB runs it here: {o.testedBy.join(', ')}"><span class="ok small">✓</span></Tip>
						{:else if l !== 'documented'}<Tip text={OFFER_LEVEL[l].tip}><span class="muted small">{OFFER_LEVEL[l].label.toLowerCase()}</span></Tip>{/if}
					</li>
				{/each}
			</ul>
			{#if s.meta.note}<p class="note">{s.meta.note}</p>{/if}
			<p class="checked">Checked {when(s.meta.verified)}</p>
		</div>
	</li>
{/snippet}

<Seo title="Apps to run music AI models on your own machine" description="Software you install to use music AI models: open-source programs that run them locally, and hybrid apps that render in the cloud, with what each runs and how you use it." />

<div class="wrap page">
	<ServiceTabs on="apps" {providers} apps={apps.length} />
	<h1>Run the models yourself</h1>
	<p class="lede">
		Software you install to use the models. Each lists the <a href="/models">catalog models</a> it offers; <span class="ok">✓ MIB runs</span> marks the ones MIB generates
		its own benchmark entries with. Hosted services and APIs are under <a href="/providers">Providers</a>.
	</p>
	<div class="bar">
		{#if groups.length > 1 && layout === 'cards'}
			<p class="jump small">{#each groups as g (g.id)}<a href="#{g.id}-title">{g.title} <span class="mono muted">{g.list.length}</span></a>{/each}</p>
		{:else}
			<span></span>
		{/if}
		<ViewSwitch bind:value={layout} key="mib.apps.view" label="Show apps as" />
	</div>

	{#if layout === 'table'}
		<div class="table-wrap tscroll">
			<table class="dtable">
				<thead>
					<tr>
						<th scope="col" aria-sort={aria('name')}><button type="button" onclick={() => sortBy('name')}>App</button></th>
						<th scope="col"><Tip text="Fully local: the models run on your machine. Hybrid: installed, but its AI runs in the maker’s cloud. Not stated: its maker doesn’t say.">AI runs</Tip></th>
						<th scope="col">Built on</th>
						<th scope="col">Use it as</th>
						<th scope="col">Runs on</th>
						<th scope="col">Licence</th>
						<th scope="col">Latest</th>
						<th scope="col" class="num" aria-sort={aria('models')}><button type="button" onclick={() => sortBy('models')}>Models</button></th>
						<th scope="col" class="num"><Tip text="Catalog models MIB generates its own benchmark entries with, through this app">MIB runs</Tip></th>
						<th scope="col" aria-sort={aria('checked')}><button type="button" onclick={() => sortBy('checked')}>Checked</button></th>
					</tr>
				</thead>
				{#each groups as g (g.id)}
					<tbody>
						<tr><th scope="colgroup" colspan="10" class="dgroup">{g.title} <span class="cnt">{g.list.length}</span></th></tr>
						{#each sorted(g.list) as s (s.id)}
							<tr>
								<th scope="row"><a class="tname" href={serviceHref(s)}><MakerLogo logo={s.logo} name={s.name} size={22} /><span>{s.name}</span></a></th>
								<td class="small">{#if hybrid(s)}<span class="badge cloud">Hybrid</span>{:else if local(s)}<span class="badge local">Fully local</span>{:else}<Tip text="Its maker doesn’t say whether its AI runs on your machine or in the cloud"><span class="muted">Not stated</span></Tip>{/if}</td>
								<td class="small">
									{#if s.meta.built_on?.length}{#each s.meta.built_on as id, i (id)}{i ? ', ' : ''}<a href={byId.get(id) ? serviceHref(byId.get(id)!) : '#'}>{byId.get(id)?.name ?? id}</a>{/each}{:else}<span class="muted">—</span>{/if}
								</td>
								<td class="small wrap">{ways(s).join(', ') || '—'}</td>
								<td class="small wrap">{(s.meta.platforms ?? []).map((x) => PLATFORM_LABEL[x] ?? x).join(', ') || '—'}</td>
								<td class="small mono">{s.meta.licence ?? '—'}</td>
								<td class="small mono ver" title={s.meta.release?.version}>{#if s.meta.release}{#if s.meta.release.url}<a href={s.meta.release.url} rel="external noopener">{s.meta.release.version}</a>{:else}{s.meta.release.version}{/if}{:else}<span class="muted">—</span>{/if}</td>
								<td class="num mono">{s.offers.filter(live).length}</td>
								<td class="num mono">{#if tested(s)}<span class="okn">{tested(s)}</span>{:else}<span class="muted">—</span>{/if}</td>
								<td class="small muted">{when(s.meta.verified)}</td>
							</tr>
						{/each}
					</tbody>
				{/each}
			</table>
		</div>
	{:else}
		{#each groups as g (g.id)}
			<section class="group" aria-labelledby="{g.id}-title">
				<h2 id="{g.id}-title">{g.title}</h2>
				<p class="muted g-lede">{g.lede}</p>
				<ul class="apps">
					{#each g.list as s (s.id)}{@render row(s)}{/each}
				</ul>
			</section>
		{/each}
	{/if}

	{#if apps.length > 1}
		<section class="grid-sec" aria-labelledby="grid-title">
			<h2 id="grid-title">Which app runs which model</h2>
			<OfferGrid cols={apps} note="Catalog models each app offers." />
		</section>
	{/if}

	<p class="muted small foot">
		Every app comes from a file in <a href="https://github.com/music-intelligence/music-intelligence-benchmark/tree/main/benchmark/services" rel="external noopener" class="mono"
			>benchmark/services</a
		>, with its sources; screenshots are credited on each app’s page. Know an app that is missing? Add it there or open an issue.
	</p>
</div>

<style>
	.page {
		padding-top: 40px;
	}
	.bar {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 16px;
		margin-top: 14px;
	}
	.jump {
		display: flex;
		flex-wrap: wrap;
		gap: 18px;
		margin: 0;
	}
	.tscroll {
		margin-top: 28px;
	}
	.tname {
		display: inline-flex;
		align-items: center;
		gap: 9px;
		color: var(--ink);
		text-decoration: none;
	}
	/* Long app names wrap rather than widen the table. */
	.dtable tbody th:has(.tname) {
		white-space: normal;
		min-width: 150px;
	}
	.tname :global(img),
	.tname :global(.logo) {
		flex: none;
	}
	.tname:hover span {
		text-decoration: underline;
	}
	.dtable td.wrap {
		white-space: normal;
		min-width: 110px;
	}
	.dtable td.ver {
		max-width: 110px;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.dtable td a {
		color: var(--ink);
	}
	.cnt {
		margin-left: 6px;
		opacity: 0.7;
	}
	.okn {
		color: var(--signal-ink, var(--signal));
		font-weight: 600;
	}
	.group {
		margin-top: 40px;
	}
	.group h2 {
		margin-bottom: 4px;
	}
	.g-lede {
		margin: 0;
		max-width: 76ch;
	}
	.apps {
		list-style: none;
		padding: 0;
		margin: 18px 0 0;
		display: flex;
		flex-direction: column;
		gap: 18px;
	}
	/* One app per row: screenshot and facts side by side, its models across the bottom. */
	.app {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		grid-template-areas: 'info' 'runs';
		gap: 18px 28px;
		padding: 26px;
		border: 1px solid var(--line);
		border-radius: calc(var(--radius) + 4px);
		background:
			radial-gradient(120% 80% at 100% 0%, color-mix(in srgb, var(--signal) 6%, transparent), transparent 60%),
			var(--surface, var(--bg));
		scroll-margin-top: 80px;
	}
	.app.has-shot {
		grid-template-columns: minmax(0, 52fr) minmax(0, 48fr);
		grid-template-areas: 'info shot' 'runs runs';
	}
	.shot {
		grid-area: shot;
		position: relative;
		display: block;
		align-self: start;
		aspect-ratio: 16 / 10;
		overflow: hidden;
		border: 1px solid var(--line-strong);
		border-radius: 10px;
		background: color-mix(in srgb, var(--ink) 4%, var(--surface, var(--bg)));
		box-shadow:
			0 1px 2px color-mix(in srgb, #000 20%, transparent),
			0 18px 40px -18px color-mix(in srgb, #000 55%, transparent);
	}
	.shot img {
		display: block;
		width: 100%;
		height: 100%;
		object-fit: cover;
		object-position: top left;
		transition: transform 0.3s;
	}
	.shot:hover img {
		transform: scale(1.02);
	}
	.more {
		position: absolute;
		right: 10px;
		bottom: 10px;
		padding: 2px 9px;
		border-radius: 999px;
		background: color-mix(in srgb, #000 70%, transparent);
		color: #fff;
	}
	.info {
		grid-area: info;
		display: flex;
		flex-direction: column;
		gap: 10px;
		min-width: 0;
	}
	.top {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px;
	}
	.name {
		display: inline-flex;
		align-items: center;
		gap: 12px;
		margin-right: auto;
		color: inherit;
		text-decoration: none;
		font-size: 1.3rem;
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
	.badge.cloud {
		background: color-mix(in srgb, #4a8fe7 20%, transparent);
	}
	.badge.local {
		background: none;
		border: 1px solid var(--line-strong);
		color: var(--ink-2);
	}
	.badge.own {
		background: color-mix(in srgb, var(--ink) 9%, transparent);
	}
	.by {
		margin: -6px 0 0;
		font-size: 0.85rem;
		color: var(--muted);
	}
	.by a {
		color: var(--ink-2);
	}
	.desc {
		margin: 0;
		color: var(--ink-2);
		font-size: 0.95rem;
		max-width: 72ch;
	}
	.rel {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 2px 8px;
		margin: 0;
		font-size: 0.88rem;
	}
	.rel a {
		color: var(--ink);
	}
	.rel-k {
		font-size: 0.72rem;
		text-transform: uppercase;
		letter-spacing: 0.06em;
		color: var(--muted);
	}
	.rel-k:not(:first-child) {
		margin-left: 16px;
	}
	.facts {
		display: flex;
		flex-wrap: wrap;
		gap: 10px 28px;
		margin: 4px 0 0;
	}
	.facts .wide {
		flex-basis: 100%;
	}
	.facts dt {
		font-size: 0.72rem;
		text-transform: uppercase;
		letter-spacing: 0.06em;
		color: var(--muted);
	}
	.facts dd {
		margin: 2px 0 0;
		font-size: 0.88rem;
		color: var(--ink);
	}
	.links {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 16px;
		margin: auto 0 0;
	}
	.links a {
		color: var(--ink-2);
	}
	.runs {
		grid-area: runs;
		border-top: 1px solid var(--line);
		padding-top: 14px;
	}
	.runs .h {
		margin: 0 0 8px;
	}
	.runs ul {
		list-style: none;
		padding: 0;
		margin: 0;
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.runs li {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 3px 10px 3px 4px;
		border: 1px solid var(--line-strong);
		border-radius: 999px;
		font-size: 0.85rem;
		white-space: nowrap;
	}
	.runs li:hover {
		border-color: var(--ink-2);
	}
	.runs li.t {
		border-color: color-mix(in srgb, var(--signal) 55%, var(--line-strong));
	}
	.runs li a {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		color: var(--ink);
		text-decoration: none;
	}
	.ok {
		color: var(--signal-ink, var(--signal));
		font-weight: 600;
		white-space: nowrap;
	}
	.note,
	.checked {
		margin: 10px 0 0;
		font-size: 0.82rem;
		color: var(--muted);
		max-width: 100ch;
	}
	.checked {
		margin-top: 6px;
	}
	.grid-sec {
		margin-top: 56px;
	}
	.grid-sec h2 {
		margin-bottom: 0;
	}
	.foot {
		margin-top: 32px;
	}
	@media (max-width: 820px) {
		.app.has-shot {
			grid-template-columns: minmax(0, 1fr);
			grid-template-areas: 'info' 'shot' 'runs';
		}
	}
</style>
