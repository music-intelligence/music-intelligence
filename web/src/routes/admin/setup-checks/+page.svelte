<script lang="ts">
	import PageHead from '#lib/components/admin/PageHead.svelte';
	import Pager from '#lib/components/admin/Pager.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { ago, day, when, withQuery, KIND_LABEL } from '#lib/admin.ts';
	import { DEVICES } from '#lib/setupCheck.ts';

	let { data } = $props();
	const c = $derived(data.checks);
	const device = $derived(page.url.searchParams.get('device') ?? '');
	const deviceTotal = $derived(Object.values(c.devices).reduce((a, b) => a + b, 0));
	const deviceLabel = (d: string) => DEVICES.find((x) => x.value === d)?.label ?? d;

	const PART_LABEL = {
		stereo: 'Stereo',
		headphones: 'Headphones',
		compression32: 'Compression, 32 kbps',
		compression64: 'Compression, 64 kbps',
		bass: 'Bass'
	} as const;
	const PART_TIP = {
		stereo: 'Hears left and right on the correct sides, 4 times of 4',
		headphones: 'Finds the tone hidden in noise, heard only through headphones, 5 times of 6',
		compression32: 'Tells the original from a 32 kbps MP3 every time',
		compression64: 'Of those who passed at 32 kbps: also tells the original from a 64 kbps MP3, 5 times of 6',
		bass: 'Tells the low bass apart, 3 times of 3'
	} as const;
	const pct = (a: number, b: number) => (b ? `${Math.round((a / b) * 100)}%` : '–');
	/** A part's result: ✓, ✗ or – when it was not run. */
	const mark = (v: boolean | null) => (v == null ? '–' : v ? '✓' : '✗');
	const browser = (ua: string | null) => {
		if (!ua) return '';
		const os = /iPhone|iPad/.test(ua) ? 'iOS' : /Android/.test(ua) ? 'Android' : /Mac OS X/.test(ua) ? 'macOS' : /Windows/.test(ua) ? 'Windows' : /Linux/.test(ua) ? 'Linux' : '';
		const b = /Edg\//.test(ua) ? 'Edge' : /Firefox\//.test(ua) ? 'Firefox' : /Chrome\//.test(ua) ? 'Chrome' : /Safari\//.test(ua) ? 'Safari' : '';
		return [b, os].filter(Boolean).join(' on ');
	};
</script>

<svelte:head><title>Admin · Setup checks · Music Intelligence</title></svelte:head>

<div class="a-page">
	<PageHead title="Setup checks" crumbs={[{ href: '/admin/users', label: 'Users' }]} summary="Checks judges ran on their listening setup, and the votes made under them.">
		{#snippet actions()}<a class="btn btn-sm" href="/setup-check">Open the setup check →</a>{/snippet}
		{#snippet about()}
			<p>
				The setup check is optional. Each part runs on its own; a check keeps every part this device has run, and is valid
				for 30 days from its oldest part. Votes made while one is valid record it. Pass rates count only the checks that ran
				the part.
			</p>
		{/snippet}
	</PageHead>

	<div class="rates">
		{#each c.rates as r (r.part)}
			<Tip text={PART_TIP[r.part]}>
				<div class="rate">
					<span class="label">{PART_LABEL[r.part]}</span>
					<span class="value">{pct(r.passed, r.ran)}</span>
					<span class="bar" aria-hidden="true"><span style:width={r.ran ? `${(r.passed / r.ran) * 100}%` : '0'}></span></span>
					<span class="note">{r.passed} of {r.ran} passed</span>
				</div>
			</Tip>
		{/each}
	</div>

	<nav class="a-chips" aria-label="Device">
		<a class="a-chip" class:on={!device} href={withQuery(page.url, { device: null })} data-sveltekit-reset="false">All<span class="n">{deviceTotal}</span></a>
		{#each DEVICES as d (d.value)}
			{#if c.devices[d.value]}
				<a class="a-chip" class:on={device === d.value} href={withQuery(page.url, { device: d.value })} data-sveltekit-reset="false">{d.label}<span class="n">{c.devices[d.value]}</span></a>
			{/if}
		{/each}
	</nav>

	{#if c.checks.length === 0}
		<div class="a-panel a-empty">No setup checks yet.</div>
	{:else}
		<div class="table-wrap">
			<table class="a-table">
				<thead>
					<tr>
						<th>Saved</th>
						<th>Judge</th>
						<th>Device</th>
						<th class="c">Stereo</th>
						<th class="c">Headphones</th>
						<th class="c">Compression</th>
						<th class="c">Bass</th>
						<th class="num">Votes</th>
						<th>Valid until</th>
						<th>Browser</th>
					</tr>
				</thead>
				<tbody>
					{#each c.checks as s (s.id)}
						{@const expired = new Date(s.validUntil) < new Date()}
						<tr>
							<td class="nowrap"><span title={when(s.createdAt)}>{ago(s.createdAt)} ago</span></td>
							<td class="nowrap"><a href="/admin/battles?q={encodeURIComponent(s.user)}">{s.user}</a>{#if s.kind !== 'person'}<span class="badge kind">{KIND_LABEL[s.kind]}</span>{/if}</td>
							<td>{deviceLabel(s.device)}</td>
							<td class="c r" class:ok={s.stereo} class:no={s.stereo === false}>{mark(s.stereo)}</td>
							<td class="c r" class:ok={s.headphones} class:no={s.headphones === false}>{mark(s.headphones)}</td>
							<td class="c r" class:ok={!!s.compressionKbps} class:no={s.compression === false && !s.compressionKbps}>
								{s.compressionKbps ? `${s.compressionKbps} kbps` : mark(s.compression)}
							</td>
							<td class="c r" class:ok={s.bass} class:no={s.bass === false}>{mark(s.bass)}</td>
							<td class="num mono">{s.votes || '–'}</td>
							<td class="nowrap" class:muted={expired}>{expired ? 'expired' : day(s.validUntil)}</td>
							<td class="muted ua" title={s.userAgent ?? ''}>{browser(s.userAgent)}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
	<Pager total={c.total} page={c.page} per={c.per} noun="checks" sizes={[25, 50, 100]} href={(p) => withQuery(page.url, { page: p })} onper={(n) => goto(withQuery(page.url, { per: n === 50 ? null : n }), { reset: false })} />
</div>

<style>
	.rates {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
		gap: 10px;
	}
	.rates :global(> *) {
		display: block;
	}
	.rate {
		display: flex;
		flex-direction: column;
		gap: 4px;
		padding: 14px 0;
		border-top: 1px solid var(--line);
		border-radius: 0;
		background: none;
		height: 100%;
	}
	.rate .label {
		font-size: 0.8rem;
		color: var(--muted);
	}
	.rate .value {
		font-size: 1.6rem;
		font-variant-numeric: tabular-nums;
	}
	.bar {
		height: 4px;
		border-radius: 2px;
		background: var(--surface-2);
		overflow: hidden;
	}
	.bar span {
		display: block;
		height: 100%;
		background: var(--ok);
		border-radius: 2px;
	}
	.rate .note {
		font-size: 0.76rem;
		color: var(--muted);
	}
	th.c,
	td.c {
		text-align: center;
	}
	td.r {
		font-family: var(--font-mono);
		color: var(--muted);
	}
	td.r.ok {
		color: var(--ok);
	}
	td.r.no {
		color: var(--bad);
	}
	.ua {
		font-size: 0.8rem;
		white-space: nowrap;
	}
</style>
