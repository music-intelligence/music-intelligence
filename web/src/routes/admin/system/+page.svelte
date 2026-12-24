<script lang="ts">
	// The admin System page: the API and web processes, their host, the database,
	// the job queue, requests and the chat. Refreshed every 10 s while the tab is
	// in view; the API keeps an hour of readings for the trends.
	import { onMount } from 'svelte';
	import PageHead from '#lib/components/admin/PageHead.svelte';
	import { api } from '#lib/api.ts';
	import Trend from './Trend.svelte';
	import type { ApiSystem, WebProcess } from './types.ts';

	let { data } = $props();
	// The loaded figures, replaced in place by each refresh.
	let fresh = $state<{ sys: ApiSystem; web: WebProcess | null } | null>(null);
	const sys = $derived(fresh?.sys ?? data.sys);
	const web = $derived(fresh ? fresh.web : data.web);
	let updated = $state(Date.now());
	let failed = $state(false);

	async function refresh() {
		try {
			const [s, w] = await Promise.all([
				api<ApiSystem>('/admin/system'),
				fetch('/admin/system/web.json').then((r) => (r.ok ? (r.json() as Promise<WebProcess>) : null)).catch(() => null)
			]);
			fresh = { sys: s, web: w };
			updated = Date.now();
			failed = false;
		} catch {
			failed = true;
		}
	}
	onMount(() => {
		const t = setInterval(() => document.visibilityState === 'visible' && refresh(), 10_000);
		return () => clearInterval(t);
	});

	const p = $derived(sys.process);
	const series = $derived(sys.series.map((s) => ({ ...s, t: Date.parse(s.at) })));
	const pick = (k: 'cpu' | 'rss' | 'rps' | 'p95' | 'goroutines' | 'dbInUse') => series.map((s) => ({ t: s.t, v: s[k] }));

	const bytes = (n: number) => {
		if (!n) return '0 B';
		const u = ['B', 'KB', 'MB', 'GB', 'TB'];
		const i = Math.min(u.length - 1, Math.floor(Math.log(n) / Math.log(1024)));
		return `${(n / 1024 ** i).toFixed(i >= 2 ? 1 : 0)} ${u[i]}`;
	};
	const num = (n: number) => n.toLocaleString('en');
	const pct = (n: number) => `${n.toFixed(n < 10 ? 1 : 0)}%`;
	const ms = (n: number) => `${n < 10 ? n.toFixed(1) : Math.round(n)} ms`;
	const dur = (s: number) => {
		const d = Math.floor(s / 86400), h = Math.floor((s % 86400) / 3600), m = Math.floor((s % 3600) / 60);
		return d ? `${d} d ${h} h` : h ? `${h} h ${m} min` : `${m} min ${Math.floor(s % 60)} s`;
	};
	const apiUp = $derived((Date.parse(sys.now) - Date.parse(p.started)) / 1000);
	const memUsed = $derived(sys.host.memTotal ? sys.host.memTotal - sys.host.memAvailable : 0);
	const errorsHour = $derived(series.reduce((a, s) => a + s.errors, 0));
	const queued = $derived(sys.jobs.byStatus.queued ?? 0);
	const running = $derived(sys.jobs.byStatus.running ?? 0);
	const oldestMin = $derived(sys.jobs.oldestQueued ? (Date.now() - Date.parse(sys.jobs.oldestQueued)) / 60000 : 0);
	const load = $derived(sys.host.load);

	// Backups: the newest should be under a day and a half old once there is a timer.
	const bk = $derived(sys.backups);
	const newest = $derived(bk?.files[0]);
	const newestHours = $derived(newest ? (Date.parse(sys.now) - Date.parse(newest.at)) / 3_600_000 : Infinity);
	const bkExpected = $derived(!!bk?.timer || !!bk?.files.length);
	const bkFailed = $derived(!!bk?.timer?.lastResult && bk.timer.lastResult !== 'success');
	const ago = (iso: string) => {
		const s = (Date.parse(sys.now) - Date.parse(iso)) / 1000;
		return s < 3600 ? `${Math.max(1, Math.round(s / 60))} min ago` : s < 172_800 ? `${Math.round(s / 3600)} h ago` : `${Math.round(s / 86400)} days ago`;
	};
	const inTime = (iso: string) => {
		const s = (Date.parse(iso) - Date.parse(sys.now)) / 1000;
		return s < 60 ? 'now' : s < 3600 ? `in ${Math.round(s / 60)} min` : `in ${Math.round(s / 3600)} h`;
	};
	const when = (iso: string) => new Date(iso).toLocaleString('en-GB', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit', timeZone: 'UTC' }) + ' UTC';

	// Public data: the daily dump and the torrent of every take, made by a process of its own.
	const ex = $derived(sys.exports);
	const exs = $derived(ex?.status ?? null);
	const seeded = $derived(exs?.torrents ?? []);
	const current = $derived(seeded[0]);
	const seeding = $derived(current?.state === 'Seeding');
	let asked = $state(false);
	let runError = $state('');
	async function runExports() {
		asked = true;
		runError = '';
		try {
			await api('/admin/exports/run', { method: 'POST' });
			await new Promise((r) => setTimeout(r, 1500)); // the process reports when it starts
			await refresh();
		} catch (e) {
			runError = e instanceof Error ? e.message : 'It did not start.';
		}
		asked = false;
	}

	// Response times per endpoint: the costliest (most total time) first; a filter narrows them.
	let epQuery = $state('');
	let epAll = $state(false);
	const endpoints = $derived(
		(sys.endpoints ?? []).filter((e) => !epQuery || e.pattern.toLowerCase().includes(epQuery.trim().toLowerCase()))
	);
	const epShown = $derived(epAll || epQuery ? endpoints : endpoints.slice(0, 15));
	const slowMs = 500;
	const splitPattern = (pt: string) => {
		const m = pt.match(/^([A-Z]+) (.*)$/);
		return m ? { method: m[1], path: m[2] } : { method: '', path: pt === '(no route)' ? 'No route (unknown paths)' : pt };
	};

	/** A short verdict per area: what needs a look. */
	const issues = $derived(
		[
			sys.requests['5xx'] && errorsHour ? `${errorsHour} server error${errorsHour === 1 ? '' : 's'} in the last hour` : '',
			oldestMin > 5 ? `a job has waited ${Math.round(oldestMin)} min` : '',
			sys.jobs.failedDay ? `${sys.jobs.failedDay} job${sys.jobs.failedDay === 1 ? '' : 's'} failed today` : '',
			sys.db.pool.inUse >= sys.db.pool.max ? 'the database pool is full' : '',
			sys.host.memTotal && sys.host.memAvailable / sys.host.memTotal < 0.1 ? 'the host has under 10% memory free' : '',
			...sys.host.disks.map((d) => (d.total && d.free / d.total < 0.1 ? `${d.path} has under 10% disk free` : '')),
			load && load[0] > p.cpus ? `load ${load[0].toFixed(2)} is above the ${p.cpus} CPUs` : '',
			!web ? 'the web process did not answer' : '',
			bkExpected && !newest ? 'there is no database backup yet' : '',
			bkExpected && newest && newestHours > 36 ? `the newest database backup is ${Math.round(newestHours)} h old` : '',
			bkFailed ? `the last backup run failed (${bk.timer?.lastResult})` : '',
			ex?.enabled && !ex.alive ? 'the public data process is not running' : '',
			ex?.enabled && exs?.error ? 'the last public data run failed' : '',
			ex?.enabled && current?.error ? 'the torrent of takes has stopped' : '',
			ex?.enabled && current?.missing.length ? `${num(current.missing.length)} take${current.missing.length === 1 ? ' is' : 's are'} missing from the torrent` : ''
		].filter(Boolean)
	);
	let tick = $state(0);
	onMount(() => {
		const t = setInterval(() => tick++, 1000);
		return () => clearInterval(t);
	});
	const since = $derived(tick >= 0 ? Math.max(0, Math.round((Date.now() - updated) / 1000)) : 0);
</script>

<svelte:head><title>Admin · System · Music Intelligence</title></svelte:head>

<div class="a-page">
	<PageHead title="System" summary="The API and web processes, their host, the database and its backups, the public data, jobs, requests and the chat.">
		{#snippet actions()}
			<span class="live mono" class:bad={failed}><i aria-hidden="true"></i>{failed ? 'Not updating' : `Updated ${since} s ago`}</span>
			<button class="btn btn-sm" onclick={refresh}>Refresh</button>
		{/snippet}
	</PageHead>

	<p class="verdict" class:ok={!issues.length}>
		<i aria-hidden="true"></i>
		{#if issues.length}<strong>Needs a look:</strong> {issues.join(' · ')}{:else}<strong>All healthy.</strong> API up {dur(apiUp)} on {sys.host.name || 'this host'}.{/if}
	</p>

	<div class="trends">
		<Trend label="API CPU · % of one core" points={pick('cpu')} format={pct} />
		<Trend label="API memory · resident" points={pick('rss')} format={bytes} />
		<Trend label="Requests per second" points={pick('rps')} format={(v) => v.toFixed(v < 10 ? 2 : 0)} />
		<Trend label="Response time · p95" points={pick('p95')} format={ms} />
		<Trend label="Goroutines" points={pick('goroutines')} format={(v) => num(Math.round(v))} />
		<Trend label="Database connections in use" points={pick('dbInUse')} format={(v) => num(Math.round(v))} max={sys.db.pool.max} />
	</div>

	<section class="sec eps">
		<div class="eps-head">
			<h2>Response times by endpoint</h2>
			<input class="eps-q" type="search" placeholder="Filter endpoints" bind:value={epQuery} aria-label="Filter endpoints" />
		</div>
		{#if endpoints.length}
			<div class="eps-wrap">
				<table class="tbl ep">
					<thead>
						<tr>
							<th>Endpoint</th><th class="r">Calls</th><th class="r">Avg</th><th class="r">p50</th><th class="r">p95</th><th class="r">Max</th><th class="r">4xx</th><th class="r">5xx</th><th class="r">Time in all</th>
						</tr>
					</thead>
					<tbody>
						{#each epShown as e (e.pattern)}
							{@const pt = splitPattern(e.pattern)}
							<tr>
								<td class="mono pat"><span class="m m-{pt.method.toLowerCase()}">{pt.method}</span>{pt.path}</td>
								<td class="r mono">{num(e.count)}</td>
								<td class="r mono">{ms(e.avgMs)}</td>
								<td class="r mono">{ms(e.p50)}</td>
								<td class="r mono" class:bad={e.p95 >= slowMs}>{ms(e.p95)}</td>
								<td class="r mono muted">{ms(e.maxMs)}</td>
								<td class="r mono" class:muted={!e['4xx']}>{num(e['4xx'])}</td>
								<td class="r mono" class:bad={e['5xx'] > 0} class:muted={!e['5xx']}>{num(e['5xx'])}</td>
								<td class="r mono"><span class="meter sm" style:--v={e.totalMs / endpoints[0].totalMs}><i></i></span>{e.totalMs >= 60_000 ? `${(e.totalMs / 60_000).toFixed(1)} min` : e.totalMs >= 1000 ? `${(e.totalMs / 1000).toFixed(1)} s` : ms(e.totalMs)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
			<p class="eps-foot muted">
				Since the API started {dur(apiUp)} ago · p50 and p95 over each endpoint's last 500 calls · p95 of {slowMs} ms or more in red.
				{#if !epQuery && endpoints.length > 15}<button class="linkish" onclick={() => (epAll = !epAll)}>{epAll ? 'Show the top 15' : `Show all ${endpoints.length}`}</button>{/if}
			</p>
		{:else}
			<p class="muted">{epQuery ? 'No endpoint matches.' : 'No requests yet since the API started.'}</p>
		{/if}
	</section>

	<div class="cols">
		<section class="sec">
			<h2>API process</h2>
			<dl>
				<dt>Uptime</dt><dd>{dur(apiUp)} <span class="muted">· since {new Date(p.started).toLocaleString('en-GB')}</span></dd>
				<dt>CPU</dt><dd>{pct(p.cpu)} <span class="muted">· {p.cpuUser.toFixed(0)} s user, {p.cpuSystem.toFixed(0)} s system in all</span></dd>
				<dt>Memory</dt><dd>{bytes(p.rss)} resident{#if p.rssPeak}<span class="muted"> · peak {bytes(p.rssPeak)}</span>{/if}</dd>
				<dt>Go heap</dt><dd>{bytes(p.heapAlloc)} of {bytes(p.heapSys)} <span class="muted">· {num(p.heapObjects)} objects · next GC at {bytes(p.nextGC)}</span></dd>
				<dt>Garbage collection</dt><dd>{num(p.gcCount)} runs <span class="muted">· last pause {ms(p.gcLastPauseMs)} · {p.gcCPU.toFixed(2)}% of CPU</span></dd>
				<dt>Goroutines</dt><dd>{num(p.goroutines)}{#if p.threads}<span class="muted"> · {p.threads} threads</span>{/if}</dd>
				<dt>Runtime</dt><dd class="mono">{p.go} · {p.os} · {p.maxprocs}/{p.cpus} CPUs · pid {p.pid}</dd>
			</dl>
		</section>

		<section class="sec">
			<h2>Web process</h2>
			{#if web}
				<dl>
					<dt>Uptime</dt><dd>{dur(web.uptime)}</dd>
					<dt>CPU</dt><dd>{pct(web.cpu)} <span class="muted">· since the last refresh · {web.cpuUser.toFixed(0)} s user, {web.cpuSystem.toFixed(0)} s system in all</span></dd>
					<dt>Memory</dt><dd>{bytes(web.rss)} resident</dd>
					<dt>JS heap</dt><dd>{bytes(web.heapUsed)} of {bytes(web.heapTotal)} <span class="muted">· {bytes(web.external)} external</span></dd>
					<dt>Runtime</dt><dd class="mono">Node {web.node} · {web.os} · pid {web.pid}</dd>
				</dl>
			{:else}
				<p class="muted">The web process did not answer.</p>
			{/if}
		</section>

		<section class="sec">
			<h2>Host</h2>
			<dl>
				<dt>Name</dt><dd class="mono">{sys.host.name || '–'}</dd>
				{#if load}<dt>Load</dt><dd class="mono">{load.map((l) => l.toFixed(2)).join(' · ')} <span class="muted">(1, 5, 15 min) on {p.cpus} CPUs</span></dd>{/if}
				{#if sys.host.memTotal}
					<dt>Memory</dt>
					<dd>
						<span class="meter" style:--v={memUsed / sys.host.memTotal}><i></i></span>
						{bytes(memUsed)} of {bytes(sys.host.memTotal)} used <span class="muted">· {bytes(sys.host.memAvailable)} free</span>
					</dd>
				{/if}
				{#each sys.host.disks as d (d.path)}
					<dt>Disk <span class="mono">{d.path}</span></dt>
					<dd>
						<span class="meter" style:--v={(d.total - d.free) / d.total}><i></i></span>
						{bytes(d.total - d.free)} of {bytes(d.total)} used <span class="muted">· {bytes(d.free)} free</span>
					</dd>
				{/each}
			</dl>
		</section>

		<section class="sec">
			<h2>Requests</h2>
			<dl>
				<dt>Since start</dt><dd>{num(sys.requests.total)}</dd>
				<dt>Client errors</dt><dd>{num(sys.requests['4xx'])} <span class="muted">4xx since start</span></dd>
				<dt>Server errors</dt><dd class:bad={errorsHour > 0}>{num(errorsHour)} in the last hour <span class="muted">· {num(sys.requests['5xx'])} 5xx since start</span></dd>
				<dt>Now</dt><dd>{(series.at(-1)?.rps ?? 0).toFixed(2)}/s <span class="muted">· p95 {ms(series.at(-1)?.p95 ?? 0)}</span></dd>
			</dl>
		</section>

		<section class="sec">
			<h2>Database</h2>
			<dl>
				<dt>Postgres</dt><dd class="mono">{sys.db.version} · ping {ms(sys.db.pingMs)}</dd>
				<dt>Size</dt><dd>{bytes(sys.db.size)}</dd>
				<dt>Pool</dt><dd><span class="meter" style:--v={sys.db.pool.inUse / sys.db.pool.max}><i></i></span>{sys.db.pool.inUse} in use, {sys.db.pool.idle} idle of {sys.db.pool.max} <span class="muted">· {num(sys.db.pool.acquires)} acquires, {num(sys.db.pool.waited)} waited</span></dd>
				<dt>Connections</dt><dd>{sys.db.connections} to this database <span class="muted">· {sys.db.active} active</span></dd>
			</dl>
			<table class="tbl">
				<thead><tr><th>Largest tables</th><th class="r">Rows</th><th class="r">Size</th></tr></thead>
				<tbody>
					{#each sys.db.tables as t (t.name)}
						<tr><td class="mono">{t.name}</td><td class="r mono">{num(t.rows)}</td><td class="r mono">{bytes(t.bytes)}</td></tr>
					{/each}
				</tbody>
			</table>
		</section>

		<section class="sec">
			<h2>Backups</h2>
			{#if bkExpected}
				<dl>
					<dt>Newest</dt>
					<dd class:bad={!newest || newestHours > 36}>
						{#if newest}{ago(newest.at)} <span class="muted">· {bytes(newest.bytes)} · {when(newest.at)}</span>{:else}None yet{/if}
					</dd>
					<dt>Kept</dt><dd>{bk.files.length} backup{bk.files.length === 1 ? '' : 's'}, {bytes(bk.total)} <span class="muted">· {bk.keepDays} days, never fewer than 3</span></dd>
					{#if bk.timer}
						<dt>Next run</dt><dd>{bk.timer.next ? `${inTime(bk.timer.next)}` : 'Not scheduled'}{#if bk.timer.next}<span class="muted"> · {when(bk.timer.next)}</span>{/if}</dd>
						<dt>Last run</dt>
						<dd class:bad={bkFailed}>
							{#if bk.timer.lastRun}{bkFailed ? `Failed (${bk.timer.lastResult})` : 'Succeeded'} <span class="muted">· {ago(bk.timer.lastRun)}</span>{:else}<span class="muted">The timer hasn't run yet</span>{/if}
						</dd>
					{:else}
						<dt>Timer</dt><dd class="muted">No mib-backup timer on this host</dd>
					{/if}
					<dt>Folder</dt><dd class="mono">{bk.dir}</dd>
				</dl>
				{#if bk.files.length > 1}
					<table class="tbl">
						<thead><tr><th>Recent</th><th class="r">Size</th></tr></thead>
						<tbody>
							{#each bk.files.slice(0, 5) as f (f.name)}
								<tr><td class="mono">{f.name}</td><td class="r mono">{bytes(f.bytes)}</td></tr>
							{/each}
						</tbody>
					</table>
				{/if}
				<p class="eps-foot muted">zstd-compressed pg_dump. <span class="mono">mib backup</span> makes one now; <span class="mono">mib backup pull</span> copies one here.</p>
			{:else}
				<p class="muted">No backups on this host. On the server a timer makes one daily (<span class="mono">deploy/backup.sh</span>).</p>
			{/if}
		</section>

		<section class="sec" id="public-data">
			<h2>Public data</h2>
			{#if exs}
				<dl>
					<dt>Process</dt>
					<dd class:bad={ex.enabled && !ex.alive}>
						{#if ex.alive}{exs.running ? 'Making the files now' : 'Running'} <span class="muted">· pid {exs.pid}</span>{:else}{ex.enabled ? 'Not running' : 'Off on this host'} <span class="muted">· last seen {ago(exs.at)}</span>{/if}
					</dd>
					<dt>Last run</dt>
					<dd class:bad={!!exs.error}>
						{#if exs.lastRun}{exs.error ? 'Failed' : 'Succeeded'} <span class="muted">· {ago(exs.lastRun)}, took {exs.lastMs < 1000 ? ms(exs.lastMs) : dur(exs.lastMs / 1000)}</span>{:else}<span class="muted">Not yet</span>{/if}
					</dd>
					{#if exs.error}<dt>Error</dt><dd class="mono err">{exs.error}</dd>{/if}
					{#if ex.alive}<dt>Next run</dt><dd>{inTime(exs.nextRun)} <span class="muted">· {when(exs.nextRun)}</span></dd>{/if}
					<dt>Database dump</dt>
					<dd>
						{#if exs.dump}<a href="/api/data/music-intelligence.sqlite.gz" download>SQLite</a> {bytes(exs.dump.sqlite.bytes)} · <a href="/api/data/music-intelligence.csv.zip" download>CSV</a> {bytes(exs.dump.csv.bytes)} <span class="muted">· {exs.dump.tables.length} tables, {ago(exs.dump.at)}</span>{:else}<span class="muted">None yet</span>{/if}
					</dd>
					<dt>Torrent</dt>
					{#if exs.mode === 'off'}
						<dd class="muted">Off (<span class="mono">TORRENT=off</span>)</dd>
					{:else if current}
						<dd class:bad={!!current.error}>
							<a href="/api/data/takes.torrent" download>{current.version}</a> · {current.state}{exs.mode === 'local' ? ', on this machine only' : ''}
							<span class="muted">· {bytes(current.bytes)}</span>
						</dd>
						{#if current.error}<dt>Torrent error</dt><dd class="mono err">{current.error}</dd>{/if}
						<dt>Takes in it</dt>
						<dd class:bad={current.missing.length > 0}>
							{num(current.takes)} of {num(current.takes + current.missing.length)}
							{#if current.missing.length}<details><summary>No audio on this server</summary><ul class="mono">{#each current.missing as m (m)}<li>{m}</li>{/each}</ul></details>{/if}
						</dd>
						<dt>Originals</dt>
						<dd>
							{num(current.takes - current.copies.length)} of {num(current.takes)}
							{#if current.copies.length}<details><summary>In it as listening copies</summary><ul class="mono">{#each current.copies as m (m)}<li>{m}</li>{/each}</ul></details>{/if}
						</dd>
						<dt>Peers</dt>
						<dd>{num(current.peers)} connected {#if seeding}<span class="muted">· {bytes(current.uploaded)} uploaded, without web seed downloads</span>{/if}</dd>
						<dt>Ports</dt><dd class="mono">TCP {exs.port}–{exs.port + 7}{exs.dht ? ` · UDP ${exs.port}` : ''}</dd>
						<dt>Info hash</dt><dd class="mono hash">{current.infoHash}</dd>
					{:else}
						<dd class="muted">None yet</dd>
					{/if}
					<dt>Folder</dt><dd class="mono">{ex.dir}</dd>
				</dl>
				{#if seeded.length > 1}
					<table class="tbl">
						<thead><tr><th>Replaced, seeded for a week more</th><th class="r">Takes</th><th class="r">Peers</th><th class="r">Uploaded</th></tr></thead>
						<tbody>
							{#each seeded.slice(1) as t (t.version)}
								<tr><td class="mono">{t.version}</td><td class="r mono">{num(t.takes)}</td><td class="r mono">{num(t.peers)}</td><td class="r mono">{bytes(t.uploaded)}</td></tr>
							{/each}
						</tbody>
					</table>
				{/if}
				<p class="eps-foot muted">
					The dump is made daily, a new torrent only when takes were added or changed. Both are on the <a href="/data#downloads">Data page</a>.
					{#if ex.enabled}<button class="linkish" onclick={runExports} disabled={asked || exs.running || !ex.alive}>{exs.running ? 'Running' : 'Run now'}</button>{/if}
					{#if runError}<span class="bad">{runError}</span>{/if}
				</p>
			{:else}
				<p class="muted">{ex?.enabled ? 'The process has not reported yet.' : 'Off on this host. Set EXPORTS=true to make the database dump and the torrent of takes here.'}</p>
			{/if}
		</section>

		<section class="sec">
			<h2>Jobs</h2>
			<dl>
				<dt>Queued</dt><dd class:bad={oldestMin > 5}>{num(queued)}{#if sys.jobs.oldestQueued}<span class="muted"> · oldest waiting {oldestMin < 1 ? 'under a minute' : `${Math.round(oldestMin)} min`}</span>{/if}</dd>
				<dt>Running</dt><dd>{num(running)}</dd>
				<dt>Done</dt><dd>{num(sys.jobs.byStatus.done ?? 0)}</dd>
				<dt>Failed</dt><dd class:bad={sys.jobs.failedDay > 0}>{num(sys.jobs.byStatus.failed ?? 0)} <span class="muted">· {sys.jobs.failedDay} today</span></dd>
				{#if sys.jobs.lastError}<dt>Last error</dt><dd class="mono err">{sys.jobs.lastError}</dd>{/if}
			</dl>
			<h2 class="h2b">Chat</h2>
			<dl>
				<dt>Sockets</dt><dd>{num(sys.chat.sockets)} open</dd>
				<dt>Here now</dt><dd>{sys.chat.people} registered · {sys.chat.guests} guests · {sys.chat.readers} without an account</dd>
				<dt>Discord bridge</dt><dd>{sys.chat.discord ? 'On' : 'Off'}</dd>
			</dl>
		</section>
	</div>
</div>

<style>
	.live {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		margin-right: 6px;
		font-size: 0.7rem;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.live i {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--ok);
		box-shadow: 0 0 0 3px color-mix(in srgb, var(--ok) 25%, transparent);
	}
	.live.bad i {
		background: var(--bad, #e5484d);
	}
	.verdict {
		display: flex;
		align-items: baseline;
		gap: 10px;
		margin: 0;
		padding: 12px 14px;
		border-left: 2px solid var(--bad, #e5484d);
		background: color-mix(in srgb, var(--bad, #e5484d) 8%, transparent);
		font-size: 0.92rem;
	}
	.verdict.ok {
		border-left-color: var(--ok);
		background: color-mix(in srgb, var(--ok) 8%, transparent);
	}
	.verdict i {
		flex: none;
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: currentColor;
		color: var(--bad, #e5484d);
		translate: 0 -1px;
	}
	.verdict.ok i {
		color: var(--ok);
	}
	.trends {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
		gap: 8px 28px;
	}
	.cols {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(420px, 1fr));
		gap: 8px 40px;
	}
	.sec {
		padding-top: 14px;
		border-top: 1px solid var(--line);
		min-width: 0;
	}
	h2 {
		margin: 0 0 10px;
		font-size: 0.7rem;
		font-family: var(--font-mono);
		font-weight: 500;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.h2b {
		margin-top: 20px;
	}
	dl {
		display: grid;
		grid-template-columns: 150px minmax(0, 1fr);
		margin: 0;
		font-size: 0.88rem;
	}
	dt,
	dd {
		margin: 0;
		padding: 6px 0;
		border-bottom: 1px solid var(--line);
	}
	dt {
		color: var(--muted);
	}
	dd {
		color: var(--ink);
		font-variant-numeric: tabular-nums;
	}
	dd.mono {
		font-size: 0.8rem;
	}
	.bad {
		color: var(--bad, #e5484d);
	}
	.hash {
		overflow-wrap: anywhere;
	}
	details ul {
		max-height: 12em;
		overflow: auto;
		margin: 6px 0 0;
		padding: 0;
		list-style: none;
		font-size: 0.75rem;
	}
	.err {
		max-height: 4.5em;
		overflow: auto;
		white-space: pre-wrap;
		word-break: break-word;
		color: var(--bad, #e5484d);
	}
	.meter {
		display: inline-block;
		position: relative;
		width: 64px;
		height: 6px;
		margin-right: 8px;
		border-radius: 3px;
		background: var(--surface-2);
		overflow: hidden;
		vertical-align: 1px;
	}
	.meter i {
		position: absolute;
		inset: 0 auto 0 0;
		width: calc(var(--v) * 100%);
		border-radius: 3px;
		background: var(--signal);
	}
	.tbl {
		width: 100%;
		margin-top: 14px;
		border-collapse: collapse;
		font-size: 0.84rem;
	}
	.tbl th {
		padding: 5px 0;
		border-bottom: 1px solid var(--line-strong);
		text-align: left;
		font: 500 0.66rem var(--font-mono);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.tbl td {
		padding: 4px 0;
		border-bottom: 1px solid var(--line);
	}
	.r {
		text-align: right;
	}
	.tbl th.r {
		text-align: right;
	}
.eps-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		margin-bottom: 4px;
	}
	.eps-head h2 {
		margin: 0;
	}
	.eps-q {
		width: 220px;
		padding: 6px 10px;
		border: 1px solid var(--line);
		border-radius: 8px;
		background: var(--bg);
		color: var(--ink);
		font: 0.84rem var(--font-sans);
	}
	.eps-wrap {
		overflow-x: auto;
	}
	.tbl.ep {
		min-width: 860px;
		margin-top: 6px;
	}
	.tbl.ep th:not(:first-child),
	.tbl.ep td:not(:first-child) {
		padding-left: 14px;
	}
	.pat {
		font-size: 0.78rem;
		white-space: nowrap;
	}
	.m {
		display: inline-block;
		width: 52px;
		font-size: 0.66rem;
		font-weight: 600;
		letter-spacing: 0.04em;
		color: var(--muted);
	}
	.m-post,
	.m-put,
	.m-patch {
		color: var(--signal);
	}
	.m-delete {
		color: var(--bad);
	}
	.meter.sm {
		width: 44px;
		height: 4px;
	}
	.eps-foot {
		margin: 8px 0 0;
		font-size: 0.78rem;
	}
	.linkish {
		margin-left: 8px;
		padding: 0;
		border: 0;
		background: none;
		color: var(--signal);
		font: inherit;
		cursor: pointer;
	}
	@media (max-width: 560px) {
		.cols {
			grid-template-columns: 1fr;
		}
		dl {
			grid-template-columns: 110px minmax(0, 1fr);
		}
	}
</style>
