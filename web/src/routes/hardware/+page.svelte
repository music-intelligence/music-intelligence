<script lang="ts">
	// Music hardware with trained models in it: instruments, samplers, pedals and the rest.
	// Opens in the detailed view (what the AI does, where it runs, what it costs); the table
	// compares the same facts in a line each.
	import Seo, { GITHUB_URL } from '#lib/components/Seo.svelte';
	import DirectoryHead from '#lib/components/DirectoryHead.svelte';
	import DevicePicture from '#lib/components/DevicePicture.svelte';
	import IconTile from '#lib/components/IconTile.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import { DEVICE_ICON } from '#lib/kindIcons.ts';
	import Select from '#lib/components/ui/Select.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import FilterBar from '#lib/components/FilterBar.svelte';
	import ViewSwitch, { type View } from '#lib/components/ViewSwitch.svelte';
	import { ask, asked, finds, pick } from '#lib/listFilters.ts';
	import { PUBLIC_SPEC_URL } from '$app/env/public';
	import { DEVICE_RUNS, DEVICE_STATUS, DEVICE_TYPE, devicePrice, deviceRuns, hardwareListed, partialDate, serviceHref, type Device, type DeviceRuns, type DeviceStatus, type DeviceType, type Service } from '#lib/api.ts';

	const SPEC_RULE = `${PUBLIC_SPEC_URL}/directory#hardware`;
	let { data } = $props();
	const dev = (s: Service) => s.meta.device as Device;
	const devices = $derived(data.devices.filter((s) => s.meta.device));
	const makers = (s: Service) => (s.meta.authors ?? []).map((a) => a.name).join(', ');

	const groups = $derived((Object.keys(DEVICE_TYPE) as DeviceType[]).map((id) => ({ id, list: devices.filter((s) => dev(s).type === id) })).filter((g) => g.list.length));
	const isType = (v: string | null): v is DeviceType => !!v && v in DEVICE_TYPE;
	// The filters live in the address (?type=…&status=…&runs=…&own&sort=…&view=list&q=…).
	const type = $derived.by(() => {
		const v = asked('type');
		return isType(v) ? v : null;
	});
	const heading = $derived(type ? DEVICE_TYPE[type].plural : 'All hardware');
	const choose = (next: DeviceType | null) => pick({ type: next });

	const view = $derived<View>(asked('view') === 'list' ? 'list' : 'detail');
	const status = $derived((asked('status') ?? '') as DeviceStatus | '');
	const runs = $derived((asked('runs') ?? '') as DeviceRuns | 'unknown' | '');
	const own = $derived(asked('own') !== null);
	let query = $state(asked('q') ?? '');
	const STATUSES = $derived([
		{ value: '', label: 'Any' },
		...(Object.keys(DEVICE_STATUS) as DeviceStatus[]).filter((k) => devices.some((s) => dev(s).status === k)).map((k) => ({ value: k, label: `${DEVICE_STATUS[k].label} · ${devices.filter((s) => keep(s, 'status') && dev(s).status === k).length}` }))
	]);
	const RUNS = $derived([
		{ value: '', label: 'Anywhere' },
		...(Object.keys(DEVICE_RUNS) as DeviceRuns[]).filter((k) => devices.some((s) => dev(s).runs?.includes(k))).map((k) => ({ value: k, label: `${DEVICE_RUNS[k].label} · ${devices.filter((s) => keep(s, 'runs') && dev(s).runs?.includes(k)).length}` })),
		...(devices.some((s) => !dev(s).runs) ? [{ value: 'unknown', label: `Not stated · ${devices.filter((s) => keep(s, 'runs') && !dev(s).runs).length}` }] : [])
	]);
	type Order = 'name' | 'new' | 'checked';
	const ORDERS: { value: Order; label: string }[] = [
		{ value: 'new', label: 'Newest' },
		{ value: 'name', label: 'Name' },
		{ value: 'checked', label: 'Recently checked' }
	];
	const order = $derived(ORDERS.find((o) => o.value === asked('sort'))?.value ?? 'new');

	const keep = (s: Service, skip?: 'status' | 'runs' | 'own') => {
		const d = dev(s);
		return (
			(!type || d.type === type) &&
			(skip === 'status' || !status || d.status === status) &&
			(skip === 'runs' || !runs || (runs === 'unknown' ? !d.runs : !!d.runs?.includes(runs))) &&
			(skip === 'own' || !own || d.own_models === true) &&
			finds(query, [s.name, makers(s), s.meta.description, d.ai, d.engine, ...(d.models ?? [])])
		);
	};
	const shown = $derived(
		devices
			.filter((s) => keep(s))
			.sort(
				(a, b) =>
					(order === 'new' ? (dev(b).released ?? '').localeCompare(dev(a).released ?? '') : order === 'checked' ? b.meta.verified.localeCompare(a.meta.verified) : 0) || a.name.localeCompare(b.name)
			)
	);
	function clear() {
		query = '';
		ask({ q: null, status: null, runs: null, own: null });
	}
	const onDevice = $derived(devices.filter((s) => dev(s).runs?.includes('device')).length);
	const onSale = $derived(devices.filter((s) => dev(s).status === 'shipping').length);
</script>

<Seo
	title={type ? `${heading} · Music AI hardware` : 'Music AI hardware'}
	description="Synths, samplers, pedals and other music hardware with trained models in it: what the AI does, whether it runs on the device or in the cloud, what it costs and whether you can buy it."
	noindex={!hardwareListed(devices.length)}
/>

<div class="wrap d-page">
	<DirectoryHead
		on="hardware"
		title="Hardware"
		stats={[
			{ value: devices.length, label: devices.length === 1 ? 'device' : 'devices' },
			{ value: onDevice, label: 'run AI on the device' },
			{ value: onSale, label: 'on sale' }
		]}
	>
		{#snippet lede()}Instruments, samplers, pedals and other music gear in which trained models do something musical (<a href={SPEC_RULE}>what gets in</a>). For software, see <a href="/apps">Apps</a>.{/snippet}
	</DirectoryHead>

	<section class="d-sec" id="all">
		<header class="d-head">
			<p class="n">01</p>
			<h2>{heading}</h2>
			<p class="aside"><b>{shown.length}</b> of {devices.length}</p>
		</header>

		<!-- What kind of hardware: pick one to see only those, or keep them all (as on Apps). -->
		<div class="cats" role="group" aria-label="Kind of hardware">
			<button type="button" class="cat" aria-pressed={!type} onclick={() => choose(null)}>
				<span class="ct"><span>All hardware</span><span class="cn">{devices.length}</span></span>
				<span class="cl">Everything in the directory, by kind.</span>
				<span class="cs" aria-hidden="true">{#each devices.slice(0, 4) as s (s.id)}<MakerLogo logo={s.logo} name={s.name} size={20} />{/each}</span>
			</button>
			{#each groups as g (g.id)}
				<button type="button" class="cat" aria-pressed={type === g.id} onclick={() => choose(g.id)}>
					<span class="ct"><IconTile of={DEVICE_ICON[g.id]} size={22} /><span>{DEVICE_TYPE[g.id].plural}</span><span class="cn">{g.list.length}</span></span>
					<span class="cl">{DEVICE_TYPE[g.id].lede}</span>
					<span class="cs" aria-hidden="true">{#each g.list.slice(0, 4) as s (s.id)}<MakerLogo logo={s.logo} name={s.name} size={20} />{/each}</span>
				</button>
			{/each}
		</div>
		<FilterBar bind:query placeholder="Search devices, makers and what the AI does" filtered={!!status || !!runs || own} onclear={clear}>
			{#snippet selects()}
				<Select label="Status" value={status} options={STATUSES} onchange={(v) => ask({ status: v || null })} />
				<Select label="AI runs" value={runs} options={RUNS} onchange={(v) => ask({ runs: v || null })} />
				<Select label="Order" value={order} options={ORDERS} onchange={(v) => ask({ sort: v === 'new' ? null : v })} />
			{/snippet}
			{#snippet extra()}
				<div class="d-filter" role="group" aria-label="Your own models">
					<button type="button" aria-pressed={own} onclick={() => ask({ own: own ? null : '' })}>Takes your own models<span class="n">{devices.filter((s) => keep(s, 'own') && dev(s).own_models).length}</span></button>
				</div>
				<ViewSwitch value={view} onchange={(v) => ask({ view: v === 'detail' ? null : v })} />
			{/snippet}
		</FilterBar>

		{#if !devices.length}
			<p class="d-nothing">No hardware is listed yet.</p>
		{:else if !shown.length}
			<p class="d-nothing">No device matches. <button type="button" class="d-clear" onclick={clear}>Clear filters</button></p>
		{:else if view === 'detail'}
			<ol class="detail">
				{#each shown as s (s.id)}
					{@const d = dev(s)}
					<li id={s.id}>
						<a class="shot" href={serviceHref(s)} tabindex="-1" aria-hidden="true"><DevicePicture service={s} /></a>
						<div class="body">
							<div class="top">
								<h3><a class="d-row-link" href={serviceHref(s)}>{s.name}</a></h3>
								<span class="st mono {d.status}">{DEVICE_STATUS[d.status].label}{#if d.released} · {partialDate(d.released)}{/if}</span>
							</div>
							<p class="by">{DEVICE_TYPE[d.type].label}{makers(s) ? ` by ${makers(s)}` : ''}</p>
							<p class="desc">{s.meta.description}</p>
							<div class="ai"><span class="mono">What the AI does</span><p>{d.ai}</p></div>
							<dl class="facts">
								<div><dt>AI runs</dt><dd class:none={!d.runs}>{deviceRuns(d)}</dd></div>
								{#if d.engine}<div><dt>Model or engine</dt><dd>{d.engine}</dd></div>{/if}
								<div><dt>Your own models</dt><dd class:none={d.own_models === undefined}>{d.own_models === undefined ? 'Not stated' : d.own_models ? 'Yes' : 'No'}</dd></div>
								{#if d.processor}<div><dt>Processor</dt><dd>{d.processor}</dd></div>{/if}
								{#if d.price}<div><dt>Price</dt><dd>{devicePrice(d.price)}{#if d.price.note}<span class="pn">{d.price.note}</span>{/if}</dd></div>{/if}
							</dl>
						</div>
					</li>
				{/each}
			</ol>
		{:else}
			<div class="cols" aria-hidden="true"><span>Device</span><span>Kind</span><span>AI runs</span><span>Status</span><span class="r">Price</span></div>
			<ul class="d-rows rows">
				{#each shown as s (s.id)}
					{@const d = dev(s)}
					<li id={s.id}>
						<span class="who">
							<DevicePicture service={s} small />
							<span class="wt"><a class="d-row-link nm" href={serviceHref(s)}>{s.name}</a><span class="sub">{makers(s)}</span></span>
						</span>
						<span class="kind">{DEVICE_TYPE[d.type].label}</span>
						<span class:none={!d.runs}>{deviceRuns(d)}</span>
						<span><Tip text={DEVICE_STATUS[d.status].tip}><span>{DEVICE_STATUS[d.status].label}</span></Tip></span>
						<span class="price r" class:none={!d.price}>{#if d.price?.note}<Tip text={`${devicePrice(d.price)} ${d.price.note}`}><span>{devicePrice(d.price)}*</span></Tip>{:else}{d.price ? devicePrice(d.price) : '–'}{/if}</span>
					</li>
				{/each}
			</ul>
		{/if}
	</section>

	<p class="d-correct">
		Every device comes with its sources. Prices are as stated on the day each page shows. Know one that is missing?
		<a href="{GITHUB_URL}/issues/new" rel="external noopener">Tell us on GitHub</a>.
	</p>
</div>

<style>
	/* ── The kinds of hardware: a ruled grid of choices, the chosen one marked in the signal colour. ── */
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
		align-items: center;
		gap: 8px;
		font-size: 1.02rem;
		font-weight: 650;
		letter-spacing: -0.01em;
		color: var(--ink);
	}
	.cn {
		margin-left: auto;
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

	.none {
		color: var(--muted) !important;
	}

	/* ── The detailed view: one full-width entry per device, ruled between. ── */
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
		padding: 28px 0;
		border-top: 1px solid var(--line);
	}
	.detail > li:first-child {
		border-top: 0;
	}
	.shot {
		align-self: start;
		text-decoration: none;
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
	.top h3 {
		margin: 0;
		font-size: 1.3rem;
		letter-spacing: -0.02em;
	}
	.top h3 a {
		color: var(--ink);
		text-decoration: none;
	}
	.detail > li:hover h3 a,
	.rows > li:hover .nm {
		color: var(--signal-ink);
	}
	.st {
		font-size: 0.78rem;
		color: var(--muted);
	}
	.st.shipping {
		color: var(--ok);
	}
	.by {
		margin: -4px 0 0;
		font-size: 0.84rem;
		color: var(--muted);
	}
	.desc,
	.ai p {
		margin: 0;
		max-width: 75ch;
		color: var(--ink-2);
		line-height: 1.55;
	}
	.ai {
		margin-top: 4px;
	}
	.ai .mono,
	.facts dt {
		font-family: var(--font-mono);
		font-size: 0.62rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.ai p {
		color: var(--ink);
	}
	.facts {
		display: flex;
		flex-wrap: wrap;
		gap: 8px 28px;
		margin: 6px 0 0;
	}
	.facts dd {
		margin: 2px 0 0;
		font-size: 0.88rem;
		color: var(--ink);
	}
	.pn {
		margin-left: 6px;
		color: var(--muted);
	}

	/* ── The table ── */
	.cols,
	.rows > li {
		display: grid;
		grid-template-columns: minmax(0, 1.7fr) minmax(0, 1fr) minmax(0, 1.1fr) 110px 90px;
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
	.rows > li {
		padding: 10px 0;
		font-size: 0.86rem;
		color: var(--ink-2);
	}
	.who {
		display: flex;
		align-items: center;
		gap: 14px;
		min-width: 0;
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
		font-size: 1rem;
		font-weight: 600;
		color: var(--ink);
		text-decoration: none;
	}
	.sub {
		font-size: 0.8rem;
		color: var(--muted);
	}
	.price {
		font-variant-numeric: tabular-nums;
	}
	@media (max-width: 900px) {
		.detail > li {
			grid-template-columns: 180px minmax(0, 1fr);
			gap: 18px;
		}
	}
	@media (max-width: 720px) {
		.cols,
		.kind {
			display: none;
		}
		.rows > li {
			grid-template-columns: minmax(0, 1fr) auto;
			gap: 4px 12px;
		}
		.who {
			grid-column: 1 / -1;
		}
		.price {
			display: none;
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
</style>
