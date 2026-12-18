<script lang="ts">
	// Software you install to use music AI models, one full-width row each:
	// its featured screenshot, who makes it, how you use it, where it runs, and
	// the catalog models it offers. Two groups: programs that run the models on
	// your own machine, and hybrid apps, installed but rendering in the maker's
	// cloud. Then a grid of which app runs which model. Online services are
	// under /services.
	import Seo from '#lib/components/Seo.svelte';
	import SearchIcon from '~icons/iconoir/search';
	import Select from '#lib/components/ui/Select.svelte';
	import DirectoryHead from '#lib/components/DirectoryHead.svelte';
	import { GITHUB_URL } from '#lib/components/Seo.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import OfferGrid from '#lib/components/OfferGrid.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import { page } from '$app/state';
	import { replaceState } from '$app/navigation';
	import { APP_TYPE, BACKEND_LABEL, LOCAL_ACCESS, PLATFORM_LABEL, PLUGIN_FORMAT, isLocalService, screenshotSrc, offerLevel, serviceHref, type AppType, type Service, type ServiceOffer } from '#lib/api.ts';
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
	// Workflow tools (node editors) sit with the engines: both are for building your own setup.
	type Cat = Exclude<AppType, 'workflow'>;
	const CATS: Record<Cat, { title: string; lede: string }> = {
		studio: { title: APP_TYPE.studio.plural, lede: APP_TYPE.studio.lede },
		instrument: { title: APP_TYPE.instrument.plural, lede: APP_TYPE.instrument.lede },
		effects: { title: APP_TYPE.effects.plural, lede: APP_TYPE.effects.lede },
		utility: { title: APP_TYPE.utility.plural, lede: APP_TYPE.utility.lede },
		voice: { title: APP_TYPE.voice.plural, lede: APP_TYPE.voice.lede },
		engine: { title: 'Engines & workflows', lede: 'Backends that load the weights and run the models, and node editors for building your own pipelines out of them.' }
	};
	const catOf = (s: Service): Cat => (s.meta.app_type === 'workflow' ? 'engine' : (s.meta.app_type ?? 'studio'));
	const groups = $derived(
		(Object.keys(CATS) as Cat[]).map((id) => ({ id, ...CATS[id], list: apps.filter((s) => catOf(s) === id) })).filter((g) => g.list.length)
	);

	// The chosen category, kept in the address (/apps?type=voice) so it can be linked to.
	const isCat = (v: string | null): v is Cat => !!v && v in CATS;
	let cat = $state<Cat | null>(isCat(page.url.searchParams.get('type')) ? (page.url.searchParams.get('type') as Cat) : null);
	// Two views: a compact table, and a full-width entry per app with what it is and how you use it.
	// A category opens in the detailed view (few apps, compared closely); All opens as the table.
	type View = 'table' | 'detail';
	let viewPick = $state<View | null>(null);
	const view = $derived<View>(viewPick ?? (cat ? 'detail' : 'table'));
	function choose(next: Cat | null) {
		cat = next;
		viewPick = null;
		const url = new URL(page.url.href);
		if (next) url.searchParams.set('type', next);
		else url.searchParams.delete('type');
		replaceState(url, {});
	}
	const inCat = (s: Service) => !cat || catOf(s) === cat;
	const shown = $derived(cat ? groups.filter((g) => g.id === cat) : groups);
	const pool = $derived(apps.filter(inCat));
	const byId = $derived(new Map(apps.map((s) => [s.id, s])));
	const level = (o: ServiceOffer) => offerLevel(o.meta, o.testedBy);
	const tested = (s: Service) => s.offers.filter((o) => level(o) === 'tested').length;

	const runs = (s: Service) => s.offers.filter(live).length;
	// The side column: the apps running the most catalog models.
	const most = $derived(apps.slice(0, 5));
	const mostMax = $derived(Math.max(1, ...most.map(runs)));

	// Filters: where its AI runs, what it runs on, and a search over apps and their models.
	type Where = 'all' | 'local' | 'hybrid';
	// Plugins are a format, not a kind of app: a filter across all the kinds (/apps?plugins).
	const plugin = (s: Service) => !!s.meta.access?.includes('plugin');
	const formats = (s: Service) => (s.meta.plugin_formats ?? []).map((f) => PLUGIN_FORMAT[f]).join(', ');
	let plugins = $state(page.url.searchParams.has('plugins'));
	function togglePlugins(on = !plugins) {
		plugins = on;
		const url = new URL(page.url.href);
		if (on) url.searchParams.set('plugins', '');
		else url.searchParams.delete('plugins');
		replaceState(url, {});
	}
	const RUNS: { id: Where; label: string; test: (s: Service) => boolean }[] = [
		{ id: 'all', label: 'All', test: () => true },
		{ id: 'local', label: 'Fully local', test: (s) => local(s) && !hybrid(s) },
		{ id: 'hybrid', label: 'Hybrid', test: hybrid }
	];
	let where = $state<Where>('all');
	let platform = $state('');
	let q = $state('');
	const platformOptions = $derived([
		{ value: '', label: 'Anything' },
		...[...new Set(apps.flatMap((s) => s.meta.platforms ?? []))].map((p) => ({ value: p, label: PLATFORM_LABEL[p] ?? p }))
	]);
	const keep = (s: Service) => {
		const t = q.trim().toLowerCase();
		return (
			RUNS.find((r) => r.id === where)!.test(s) &&
			(!plugins || plugin(s)) &&
			(!platform || (s.meta.platforms ?? []).includes(platform as never)) &&
			(!t || s.name.toLowerCase().includes(t) || s.offers.some((o) => o.modelName.toLowerCase().includes(t) || o.vendorName.toLowerCase().includes(t)))
		);
	};
	const shownCount = $derived(pool.filter(keep).length);
	type Order = 'models' | 'name' | 'checked';
	const ORDERS: { value: Order; label: string }[] = [
		{ value: 'models', label: 'Most models' },
		{ value: 'name', label: 'Name' },
		{ value: 'checked', label: 'Recently checked' }
	];
	let order = $state<Order>('models');
	const ordered = (list: Service[]) =>
		[...list].sort((a, b) =>
			order === 'name' ? a.name.localeCompare(b.name) : order === 'checked' ? b.meta.verified.localeCompare(a.meta.verified) || a.name.localeCompare(b.name) : runs(b) - runs(a) || a.name.localeCompare(b.name)
		);

	const featured = (s: Service) => s.meta.screenshots?.find((x) => x.featured) ?? s.meta.screenshots?.[0];
</script>

<Seo title="Music AI apps and DAW plugins" description="Software you install to make music with AI: programs that run open models locally, hybrid apps that render in the cloud, and VST, AU and AAX plugins for your DAW, with what each runs and how you use it." />

<div class="wrap d-page">
	<DirectoryHead
		on="apps"
		title="Apps"
		stats={[
			{ value: apps.length, label: 'apps' },
			{ value: apps.filter(local).length, label: 'fully local' },
			{ value: apps.filter(hybrid).length, label: 'hybrid' },
			{ value: apps.filter(plugin).length, label: 'DAW plugins' },
			{ value: apps.filter((s) => tested(s) > 0).length, label: 'used by Music Intelligence' }
		]}
	>
		{#snippet lede()}Software you install to make music with AI: apps that run the <a href="/models">catalog models</a>, and studios and DAW plugins with models of their own. To use them online instead, see <a href="/services">Services</a>.{/snippet}
		{#snippet aside()}
			<p class="tag">Runs the most catalog models</p>
			<ul class="d-bars">
				{#each most as s (s.id)}
					<li>
						<a href={serviceHref(s)}><MakerLogo logo={s.logo} name={s.name} size={22} /><span>{s.name}</span></a>
						<span class="v">{runs(s)} models</span>
						<span class="b" aria-hidden="true"><i style:width="{(runs(s) / mostMax) * 100}%"></i></span>
					</li>
				{/each}
			</ul>
		{/snippet}
	</DirectoryHead>

	<section class="d-sec" id="all">
		<header class="d-head">
			<p class="n">01</p>
			<h2>{cat ? CATS[cat].title : 'All apps'}</h2>
			<p class="aside"><b>{shownCount}</b> of {pool.length}</p>
		</header>

		<!-- What kind of app: pick one to see only those, or keep them all. -->
		<div class="cats" role="group" aria-label="Kind of app">
			<button type="button" class="cat" aria-pressed={!cat} onclick={() => choose(null)}>
				<span class="ct"><span>All apps</span><span class="cn">{apps.length}</span></span>
				<span class="cl">Everything you can install, by kind.</span>
				<span class="cs" aria-hidden="true">{#each apps.slice(0, 4) as s (s.id)}<MakerLogo logo={s.logo} name={s.name} size={20} />{/each}</span>
			</button>
			{#each groups as g (g.id)}
				<button type="button" class="cat" aria-pressed={cat === g.id} onclick={() => choose(g.id)}>
					<span class="ct"><span>{g.title}</span><span class="cn">{g.list.length}</span></span>
					<span class="cl">{g.lede}</span>
					<span class="cs" aria-hidden="true">{#each g.list.slice(0, 4) as s (s.id)}<MakerLogo logo={s.logo} name={s.name} size={20} />{/each}</span>
				</button>
			{/each}
		</div>

		<div class="d-filter" role="group" aria-label="Where its AI runs, and plugins">
			{#each RUNS as r (r.id)}
				<button type="button" aria-pressed={where === r.id} onclick={() => (where = r.id)}>{r.label}<span class="n">{pool.filter(r.test).length}</span></button>
			{/each}
			<button type="button" class="plug" aria-pressed={plugins} onclick={() => togglePlugins()}>DAW plugins<span class="n">{pool.filter(plugin).length}</span></button>
		</div>
		<div class="narrow">
			<label class="search">
				<SearchIcon aria-hidden="true" />
				<input type="text" role="searchbox" placeholder="Search apps or the models they run" bind:value={q} aria-label="Search apps and models" />
			</label>
			<div class="selects d-quiet">
				<Select label="Runs on" value={platform} options={platformOptions} onchange={(v) => (platform = v)} />
				<Select label="Order" value={order} options={ORDERS} onchange={(v) => (order = v as Order)} />
			</div>
			<div class="d-filter views" role="group" aria-label="View">
				<button type="button" aria-pressed={view === 'detail'} onclick={() => (viewPick = 'detail')}>Detailed</button>
				<button type="button" aria-pressed={view === 'table'} onclick={() => (viewPick = 'table')}>Table</button>
			</div>
		</div>

		{#if shownCount}
			{#if view === 'table'}<div class="cols" aria-hidden="true"><span>App</span><span>AI runs</span><span>Runs on</span><span>Models</span><span class="r">Latest</span></div>{/if}
			{#each shown as g (g.id)}
				{@const list = ordered(g.list.filter(keep))}
				{#if list.length}
					{#if !cat}<h3 class="grp-h" id="{g.id}-title"><span>{g.title}</span><span class="cnt">{list.length}</span></h3>{/if}
					{#if view === 'detail'}
						<ol class="detail">
							{#each list as s (s.id)}
								{@const shot = featured(s)}
								{@const offers = s.offers.filter(live)}
								{@const authors = (s.meta.authors ?? []).filter((a) => a.role !== 'upstream engine').map((a) => a.name)}
								<li id={s.id}>
									<a class="shot" href={serviceHref(s)} tabindex="-1" aria-hidden="true">
										{#if shot}<img src={screenshotSrc(s.id, shot.file)} alt="" loading="lazy" />{:else}<span class="noshot"><MakerLogo logo={s.logo} name={s.name} size={44} /></span>{/if}
									</a>
									<div class="body">
										<div class="top">
											<h4><a class="d-row-link" href={serviceHref(s)}>{s.name}</a></h4>
											{#if s.meta.release}<span class="rel mono">{s.meta.release.version}{#if s.meta.release.prerelease} · pre-release{/if}{#if s.meta.release.date} · {when(s.meta.release.date)}{/if}</span>{/if}
										</div>
										{#if authors.length || s.meta.built_on?.length}
											<p class="by">{#if authors.length}by {authors.join(', ')}{/if}{#if s.meta.built_on?.length}{authors.length ? ' · ' : ''}built on {s.meta.built_on.map((id) => byId.get(id)?.name ?? id).join(', ')}{/if}</p>
										{/if}
										<p class="desc">{s.meta.description}</p>
										<dl class="facts">
											<div><dt>AI runs</dt><dd>{#if hybrid(s)}<span class="hy">In the maker’s cloud</span>{:else if local(s)}<span class="lo">On your machine</span>{:else}<span class="none">Not stated</span>{/if}</dd></div>
											{#if s.meta.access?.length}<div><dt>Use it as</dt><dd>{s.meta.access.map((a) => LOCAL_ACCESS[a]).filter(Boolean).join(', ')}</dd></div>{/if}
											{#if formats(s)}<div><dt>Plugin formats</dt><dd>{formats(s)}</dd></div>{/if}
											{#if s.meta.platforms?.length}<div><dt>Runs on</dt><dd>{s.meta.platforms.map((x) => PLATFORM_LABEL[x] ?? x).join(', ')}</dd></div>{/if}
											{#if s.meta.backends?.length}<div><dt>Hardware</dt><dd>{s.meta.backends.map((b) => BACKEND_LABEL[b] ?? b).join(', ')}</dd></div>{/if}
											{#if s.meta.licence}<div><dt>Licence</dt><dd>{s.meta.licence}</dd></div>{/if}
											{#if s.meta.pricing}<div><dt>Price</dt><dd>{s.meta.pricing.summary ?? (s.meta.pricing.free ? 'Free' : '–')}</dd></div>{/if}
										</dl>
										{#if offers.length}
											<div class="models">
												<span class="ml">{offers.length} model{offers.length === 1 ? '' : 's'}{#if tested(s)}<Tip text="Music Intelligence generates {tested(s)} of its benchmark entries’ models with {s.name}"><span class="ok">· ✓ {tested(s)} used by Music Intelligence</span></Tip>{/if}</span>
												<ul>
													{#each offers.slice(0, 8) as o (o.model)}
														<li><a href="/models/{o.model}"><MakerLogo logo={o.logo} name={o.vendorName} size={16} />{o.modelName}</a></li>
													{/each}
													{#if offers.length > 8}<li><a class="more" href={serviceHref(s)}>+{offers.length - 8} more</a></li>{/if}
												</ul>
											</div>
										{/if}
									</div>
								</li>
							{/each}
						</ol>
					{:else}
					<ul class="d-rows app-rows">
						{#each list as s (s.id)}
							{@const shot = featured(s)}
							{@const offers = s.offers.filter(live)}
							<li id={s.id}>
								<span class="who">
									{#if shot}
										<img class="thumb" src={screenshotSrc(s.id, shot.file)} alt="" loading="lazy" />
									{:else}
										<span class="thumb none"><MakerLogo logo={s.logo} name={s.name} size={28} /></span>
									{/if}
									<span class="wt">
										<a class="d-row-link nm" href={serviceHref(s)}>{s.name}</a>
										<span class="sub">
											{#if s.meta.authors?.length}by {s.meta.authors
													.filter((a) => a.role !== 'upstream engine')
													.map((a) => a.name)
													.join(', ')}{/if}{#if s.meta.built_on?.length}{s.meta.authors?.length ? ' · ' : ''}built on {s.meta.built_on.map((id) => byId.get(id)?.name ?? id).join(', ')}{/if}{#if !s.meta.authors?.length && !s.meta.built_on?.length}{s.meta.description}{/if}
										</span>
									</span>
								</span>
								<span class="runs-where">
									{#if hybrid(s)}<Tip text="Installed on your machine; its AI runs in the maker’s cloud"><span class="hy">Hybrid</span></Tip>
									{:else if local(s)}<Tip text="Runs the models on your own machine, offline"><span class="lo">Fully local</span></Tip>
									{:else}<span class="none">Not stated</span>{/if}
								</span>
								<span class="plat">{(s.meta.platforms ?? []).map((x) => PLATFORM_LABEL[x] ?? x).join(', ') || '–'}</span>
								<span class="mods">
									<span class="stack" title={offers.map((o) => o.modelName).join(', ')}>{#each offers.slice(0, 4) as o (o.model)}<MakerLogo logo={o.logo} name={o.vendorName} size={20} />{/each}</span>
									<b>{offers.length}</b>{#if tested(s)}<Tip text="Music Intelligence generates {tested(s)} of its benchmark entries’ models with {s.name}"><span class="ok">✓ {tested(s)} by Music Intelligence</span></Tip>{/if}
								</span>
								<span class="ver">{#if s.meta.release}{s.meta.release.version}{#if s.meta.release.prerelease}<span class="pre">pre-release</span>{/if}{:else}<span class="none">–</span>{/if}</span>
							</li>
						{/each}
					</ul>
					{/if}
				{/if}
			{/each}
		{:else}
			<p class="nothing">No app matches. <button class="clear" onclick={() => ((where = 'all'), (platform = ''), (q = ''), togglePlugins(false))}>Clear filters</button></p>
		{/if}
	</section>

	{#if apps.length > 1}
		<section class="d-sec" id="grid">
			<header class="d-head">
				<p class="n">02</p>
				<h2>Which app runs which model</h2>
			</header>
			<OfferGrid cols={apps.filter((s) => s.offers.some(live))} note="Catalog models each app offers." />
		</section>
	{/if}

	<p class="d-correct">
		Every app comes with its sources; screenshots are credited on
		each app’s page. Know an app that is missing? <a href="{GITHUB_URL}/issues/new" rel="external noopener">Tell us on GitHub</a>.
	</p>
</div>

<style>
	.narrow {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 12px 20px;
		margin-top: 22px;
		padding-top: 18px;
		border-top: 1px solid var(--line);
	}
	.search {
		display: flex;
		align-items: center;
		gap: 8px;
		flex: 1 1 260px;
		min-width: 220px;
		margin: 0;
		padding-bottom: 6px;
		border-bottom: 1px solid var(--line-strong);
		color: var(--muted);
	}
	.search:focus-within {
		border-bottom-color: var(--signal);
	}
	.search :global(svg) {
		width: 18px;
		height: 18px;
		flex: none;
	}
	.search input {
		flex: 1;
		min-width: 0;
		height: auto;
		margin: 0;
		padding: 4px 0;
		border: 0;
		border-radius: 0;
		background: none;
		box-shadow: none;
		font-size: 0.95rem;
		outline: none;
	}
	.plug {
		margin-left: 14px;
	}
	.selects {
		display: flex;
		flex-wrap: wrap;
		gap: 10px 14px;
	}
	.clear {
		padding: 0;
		border: 0;
		background: none;
		color: var(--signal-ink);
		font: inherit;
		cursor: pointer;
	}

	/* ── The kinds of app: a ruled grid of choices, the chosen one marked in the signal colour. ── */
	.cats {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 0 28px;
		margin: 8px 0 26px;
	}
	.cat {
		display: grid;
		grid-template-rows: auto 1fr auto;
		gap: 6px;
		padding: 14px 0 16px;
		border: 0;
		border-top: 1px solid var(--line-strong);
		border-radius: 0;
		background: none;
		color: var(--ink-2);
		font: inherit;
		text-align: left;
		cursor: pointer;
		transition:
			border-color 0.15s,
			color 0.15s;
	}
	.cat:hover {
		border-top-color: var(--ink-2);
		color: var(--ink);
	}
	.cat[aria-pressed='true'] {
		border-top: 2px solid var(--signal);
		padding-top: 13px;
		color: var(--ink);
	}
	.ct {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 10px;
		font-size: 1.02rem;
		font-weight: 650;
		letter-spacing: -0.01em;
		color: var(--ink);
	}
	.cn {
		font-family: var(--font-mono);
		font-size: 0.78rem;
		font-weight: 400;
		color: var(--muted);
	}
	.cat[aria-pressed='true'] .cn {
		color: var(--signal-ink);
	}
	.cl {
		font-size: 0.82rem;
		line-height: 1.45;
		color: var(--muted);
	}
	.cs {
		display: flex;
	}
	.cs :global(.logo + .logo) {
		margin-left: -5px;
	}
	.cs :global(.logo) {
		box-shadow: 0 0 0 2px var(--bg);
		border-radius: 6px;
	}
	@media (max-width: 900px) {
		.cats {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	@media (max-width: 560px) {
		.cats {
			grid-template-columns: minmax(0, 1fr);
		}
		.cl,
		.cs {
			display: none;
		}
		.cat {
			padding-block: 10px;
		}
	}

	.views {
		margin-left: auto;
		align-self: flex-end;
	}

	/* ── The detailed view: one full-width entry per app, ruled between, no boxes. ── */
	.detail {
		list-style: none;
		margin: 10px 0 0;
		padding: 0;
	}
	.detail > li {
		position: relative;
		display: grid;
		grid-template-columns: 280px minmax(0, 1fr);
		gap: 28px;
		padding: 26px 0;
		border-top: 1px solid var(--line);
	}
	.detail > li:first-child {
		border-top: 0;
	}
	.shot {
		display: block;
		align-self: start;
	}
	.shot img,
	.noshot {
		display: block;
		width: 100%;
		aspect-ratio: 16 / 10;
		border-radius: 8px;
		object-fit: cover;
		object-position: top left;
		box-shadow: 0 0 0 1px var(--line);
		background: var(--surface-2);
	}
	.noshot {
		display: grid;
		place-items: center;
	}
	.body {
		display: flex;
		flex-direction: column;
		gap: 8px;
		min-width: 0;
	}
	.top {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 4px 16px;
	}
	.top h4 {
		margin: 0;
		font-size: 1.3rem;
		letter-spacing: -0.02em;
	}
	.top h4 a {
		color: var(--ink);
		text-decoration: none;
	}
	.detail > li:hover h4 a {
		color: var(--signal-ink);
	}
	.rel {
		font-size: 0.78rem;
		color: var(--muted);
	}
	.by {
		margin: -4px 0 0;
		font-size: 0.84rem;
		color: var(--muted);
	}
	.desc {
		margin: 0;
		max-width: 75ch;
		color: var(--ink-2);
		line-height: 1.55;
	}
	.facts {
		display: flex;
		flex-wrap: wrap;
		gap: 8px 28px;
		margin: 6px 0 0;
	}
	.facts dt {
		font-family: var(--font-mono);
		font-size: 0.62rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.facts dd {
		margin: 2px 0 0;
		font-size: 0.88rem;
		color: var(--ink);
	}
	.models {
		position: relative;
		z-index: 2;
		display: flex;
		flex-direction: column;
		gap: 6px;
		margin-top: 6px;
	}
	.ml {
		font-size: 0.8rem;
		color: var(--muted);
	}
	.models ul {
		display: flex;
		flex-wrap: wrap;
		gap: 6px 16px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.models a {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		font-size: 0.86rem;
		color: var(--ink-2);
		text-decoration: none;
	}
	.models a:hover {
		color: var(--signal-ink);
	}
	.more {
		color: var(--muted) !important;
	}
	@media (max-width: 900px) {
		.detail > li {
			grid-template-columns: 180px minmax(0, 1fr);
			gap: 18px;
		}
	}
	@media (max-width: 600px) {
		.detail > li {
			grid-template-columns: minmax(0, 1fr);
		}
		.shot {
			max-width: 360px;
		}
	}

	/* ── The list ── */
	.cols,
	.app-rows > li {
		display: grid;
		grid-template-columns: minmax(0, 1.6fr) 110px minmax(120px, 0.8fr) minmax(170px, 1fr) 110px;
		align-items: center;
		gap: 16px;
	}
	.cols {
		margin-top: 32px;
		padding-bottom: 8px;
		font-family: var(--font-mono);
		font-size: 0.64rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.r {
		text-align: right;
	}
	.grp-h {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 2px 10px;
		margin: 28px 0 0;
		padding: 0 0 8px;
		border-bottom: 1px solid var(--rule);
		font-size: 1.05rem;
		font-weight: 650;
	}
	.grp-h .cnt {
		font-family: var(--font-mono);
		font-size: 0.72rem;
		font-weight: 400;
		color: var(--muted);
	}
	.app-rows > li {
		padding: 10px 0;
	}
	.app-rows > li:first-child {
		border-top: 0;
	}
	.who {
		display: flex;
		align-items: center;
		gap: 14px;
		min-width: 0;
	}
	/* Its featured screenshot, small: what the app looks like, at a glance. */
	.thumb {
		flex: none;
		width: 72px;
		height: 46px;
		border-radius: 5px;
		object-fit: cover;
		object-position: top left;
		box-shadow: 0 0 0 1px var(--line);
		background: var(--surface-2);
	}
	.thumb.none {
		display: grid;
		place-items: center;
	}
	.wt {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.nm {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: var(--ink);
		font-weight: 600;
		text-decoration: none;
	}
	.app-rows > li:hover .nm {
		color: var(--signal-ink);
	}
	.sub {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 0.8rem;
		color: var(--muted);
	}
	.runs-where {
		position: relative;
		z-index: 2;
		font-size: 0.86rem;
	}
	.lo {
		color: var(--ok);
	}
	.hy {
		color: var(--signal-ink);
	}
	.plat {
		font-size: 0.86rem;
		color: var(--ink-2);
	}
	.mods {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 4px 10px;
		font-size: 0.86rem;
	}
	.mods b {
		font-variant-numeric: tabular-nums;
	}
	.stack {
		display: flex;
	}
	.stack :global(.logo + .logo) {
		margin-left: -5px;
	}
	.stack :global(.logo) {
		box-shadow: 0 0 0 2px var(--bg);
		border-radius: 6px;
	}
	.ok {
		position: relative;
		z-index: 2;
		font-size: 0.78rem;
		font-weight: 600;
		color: var(--signal-ink);
	}
	.ver {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		font-family: var(--font-mono);
		font-size: 0.8rem;
		color: var(--ink-2);
		overflow-wrap: anywhere;
		text-align: right;
	}
	.pre {
		font-family: var(--font-sans);
		font-size: 0.72rem;
		color: var(--muted);
	}
	.none {
		color: var(--muted);
	}
	.nothing {
		margin-top: 24px;
		padding: 32px 0;
		border-top: 1px solid var(--line);
		color: var(--muted);
	}

	@media (max-width: 1100px) {
		.cols,
		.app-rows > li {
			grid-template-columns: minmax(0, 1.6fr) 100px minmax(150px, 1fr);
		}
		.cols > :nth-child(3),
		.cols > :nth-child(5),
		.plat,
		.ver {
			display: none;
		}
	}
	@media (max-width: 720px) {
		.cols {
			display: none;
		}
		.app-rows > li {
			grid-template-columns: minmax(0, 1fr) auto;
			gap: 4px 12px;
		}
		.mods {
			grid-column: 1 / -1;
			padding-left: 86px;
		}
	}
</style>
