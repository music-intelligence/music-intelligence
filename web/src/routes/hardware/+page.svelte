<script lang="ts">
	// Music hardware with trained models in it: instruments, samplers, pedals and the rest.
	// Opens in the detailed view (what the AI does, where it runs, what it costs); the table
	// compares the same facts in a line each.
	import Seo, { GITHUB_URL } from '#lib/components/Seo.svelte';
	import DirectoryHead from '#lib/components/DirectoryHead.svelte';
	import DevicePicture from '#lib/components/DevicePicture.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import SearchIcon from '~icons/iconoir/search';
	import { PUBLIC_SPEC_URL } from '$app/env/public';
	import { page } from '$app/state';
	import { replaceState } from '$app/navigation';
	import { DEVICE_RUNS, DEVICE_STATUS, DEVICE_TYPE, devicePrice, deviceRuns, hardwareListed, partialDate, serviceHref, type Device, type DeviceRuns, type DeviceStatus, type DeviceType, type Service } from '#lib/api.ts';

	const SPEC_RULE = `${PUBLIC_SPEC_URL}/directory#hardware`;
	let { data } = $props();
	const dev = (s: Service) => s.meta.device as Device;
	const devices = $derived(data.devices.filter((s) => s.meta.device));
	const makers = (s: Service) => (s.meta.authors ?? []).map((a) => a.name).join(', ');

	const groups = $derived((Object.keys(DEVICE_TYPE) as DeviceType[]).map((id) => ({ id, list: devices.filter((s) => dev(s).type === id) })).filter((g) => g.list.length));
	const isType = (v: string | null): v is DeviceType => !!v && v in DEVICE_TYPE;
	const asked = page.url.searchParams.get('type');
	let type = $state<DeviceType | null>(isType(asked) ? asked : null);
	function choose(next: DeviceType | null) {
		type = next;
		const url = new URL(page.url.href);
		if (next) url.searchParams.set('type', next);
		else url.searchParams.delete('type');
		replaceState(url, {});
	}

	let view = $state<'detail' | 'table'>('detail');
	let status = $state<DeviceStatus | ''>('');
	let runs = $state<DeviceRuns | 'unknown' | ''>('');
	let own = $state(false);
	let q = $state('');
	const STATUSES = $derived([
		{ value: '', label: 'Any' },
		...(Object.keys(DEVICE_STATUS) as DeviceStatus[]).filter((k) => devices.some((s) => dev(s).status === k)).map((k) => ({ value: k, label: DEVICE_STATUS[k].label }))
	]);
	const RUNS = $derived([
		{ value: '', label: 'Anywhere' },
		...(Object.keys(DEVICE_RUNS) as DeviceRuns[]).filter((k) => devices.some((s) => dev(s).runs?.includes(k))).map((k) => ({ value: k, label: DEVICE_RUNS[k].label })),
		...(devices.some((s) => !dev(s).runs) ? [{ value: 'unknown', label: 'Not stated' }] : [])
	]);
	type Order = 'name' | 'new' | 'checked';
	const ORDERS: { value: Order; label: string }[] = [
		{ value: 'name', label: 'Name' },
		{ value: 'new', label: 'Newest' },
		{ value: 'checked', label: 'Recently checked' }
	];
	let order = $state<Order>('name');

	const keep = (s: Service) => {
		const d = dev(s);
		const t = q.trim().toLowerCase();
		return (
			(!type || d.type === type) &&
			(!status || d.status === status) &&
			(!runs || (runs === 'unknown' ? !d.runs : d.runs?.includes(runs))) &&
			(!own || d.own_models === true) &&
			(!t || [s.name, makers(s), s.meta.description, d.ai, d.engine, ...(d.models ?? [])].join(' ').toLowerCase().includes(t))
		);
	};
	const shown = $derived(
		devices
			.filter(keep)
			.sort(
				(a, b) =>
					(order === 'new' ? (dev(b).released ?? '').localeCompare(dev(a).released ?? '') : order === 'checked' ? b.meta.verified.localeCompare(a.meta.verified) : 0) || a.name.localeCompare(b.name)
			)
	);
	function clear() {
		choose(null);
		status = '';
		runs = '';
		own = false;
		q = '';
	}
	/** The side column, as on Models: the newest on sale, then what can be pre-ordered. */
	const newest = (st: DeviceStatus, n: number) =>
		devices
			.filter((s) => dev(s).status === st && dev(s).released)
			.sort((a, b) => dev(b).released!.localeCompare(dev(a).released!))
			.slice(0, n);
	const latest = $derived(newest('shipping', 4));
	const next = $derived(newest('pre-order', 3));
	/** "2026-01-23" → "23 Jan 2026", as far as the date is known. */
	const shortDate = (d: string) => {
		const [y, m, dd] = d.split('-');
		return new Date(Date.UTC(+y, m ? +m - 1 : 0, dd ? +dd : 1)).toLocaleDateString('en-GB', { day: dd ? 'numeric' : undefined, month: m ? 'short' : undefined, year: 'numeric', timeZone: 'UTC' }).replace('Sept', 'Sep');
	};
	const onDevice = $derived(devices.filter((s) => dev(s).runs?.includes('device')).length);
	const onSale = $derived(devices.filter((s) => dev(s).status === 'shipping').length);
</script>

<Seo
	title="Music AI hardware"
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
		{#snippet aside()}
			{#each [{ h: 'Latest devices', list: latest }, { h: 'Pre-order', list: next }].filter((g) => g.list.length) as g (g.h)}
				<p class="tag">{g.h}</p>
				<ul class="d-bars">
					{#each g.list as s (s.id)}
						<li>
							<a href={serviceHref(s)}><MakerLogo logo={s.logo} name={s.name} size={22} /><span>{s.name}</span></a>
							<span class="v">{shortDate(dev(s).released!)}</span>
						</li>
					{/each}
				</ul>
			{/each}
		{/snippet}
	</DirectoryHead>

	<section class="d-sec" id="all">
		<header class="d-head">
			<p class="n">01</p>
			<h2>{type ? DEVICE_TYPE[type].plural : 'All hardware'}</h2>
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
					<span class="ct"><span>{DEVICE_TYPE[g.id].plural}</span><span class="cn">{g.list.length}</span></span>
					<span class="cl">{DEVICE_TYPE[g.id].lede}</span>
					<span class="cs" aria-hidden="true">{#each g.list.slice(0, 4) as s (s.id)}<MakerLogo logo={s.logo} name={s.name} size={20} />{/each}</span>
				</button>
			{/each}
		</div>
		<div class="narrow">
			<label class="search">
				<SearchIcon aria-hidden="true" />
				<input type="text" role="searchbox" placeholder="Search devices, makers or what the AI does" bind:value={q} aria-label="Search hardware" />
			</label>
			<div class="selects d-quiet">
				<Select label="Status" value={status} options={STATUSES} onchange={(v) => (status = v as DeviceStatus | '')} />
				<Select label="AI runs" value={runs} options={RUNS} onchange={(v) => (runs = v as DeviceRuns | 'unknown' | '')} />
				<Select label="Order" value={order} options={ORDERS} onchange={(v) => (order = v as Order)} />
			</div>
			<div class="d-filter" role="group" aria-label="Your own models">
				<button type="button" aria-pressed={own} onclick={() => (own = !own)}>Takes your own models<span class="n">{devices.filter((s) => dev(s).own_models).length}</span></button>
			</div>
			<div class="d-filter views" role="group" aria-label="View">
				<button type="button" aria-pressed={view === 'detail'} onclick={() => (view = 'detail')}>Detailed</button>
				<button type="button" aria-pressed={view === 'table'} onclick={() => (view = 'table')}>Table</button>
			</div>
		</div>

		{#if !devices.length}
			<p class="nothing">No hardware is listed yet.</p>
		{:else if !shown.length}
			<p class="nothing">No device matches. <button class="clear" onclick={clear}>Clear filters</button></p>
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
	.selects {
		display: flex;
		flex-wrap: wrap;
		gap: 10px 14px;
	}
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
	}
	.clear {
		padding: 0;
		border: 0;
		background: none;
		color: var(--signal-ink);
		font: inherit;
		cursor: pointer;
	}
	.nothing {
		margin-top: 24px;
		padding: 32px 0;
		border-top: 1px solid var(--line);
		color: var(--muted);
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
