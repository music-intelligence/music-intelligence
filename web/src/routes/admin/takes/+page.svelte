<script lang="ts">
	import Select from '#lib/components/ui/Select.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import PageHead from '#lib/components/admin/PageHead.svelte';
	import Pager from '#lib/components/admin/Pager.svelte';
	import SearchBox from '#lib/components/admin/SearchBox.svelte';
	import Stat from '#lib/components/admin/Stat.svelte';
	import { goto, replaceState } from '$app/navigation';
	import { page } from '$app/state';
	import { untrack } from 'svelte';
	import { takeHref, type AdminTakeRow } from '#lib/api.ts';
	import { CHECKS, CHECK_LABEL } from '#lib/checks.ts';
	import { pageOf } from '#lib/admin.ts';

	let { data } = $props();
	const takes = $derived(data.takes);

	// Filters, sort and page live in the address, so a view can be linked to (Overview does).
	const param = (k: string) => page.url.searchParams.get(k) ?? '';
	let experiment = $state(param('experiment'));
	let system = $state(param('system'));
	let show = $state(param('show') || 'all');
	let query = $state(param('q'));

	const experiments = $derived([...new Set(takes.map((t) => t.experiment))]);
	const systems = $derived([...new Map(takes.map((t) => [t.system, t.systemName])).entries()].sort((a, b) => a[1].localeCompare(b[1])));

	const winRate = (t: AdminTakeRow) => (t.votes ? t.wins / t.votes : -1);
	const adherence = (t: AdminTakeRow) => (t.adherenceVotes ? t.adherenceWins / t.adherenceVotes : -1);
	const avgListen = (t: AdminTakeRow) => (t.listens ? t.listenedS / t.listens : -1);

	type Key = 'brief' | 'system' | 'durationS' | 'listenedS' | 'avgListen' | 'votes' | 'wins' | 'losses' | 'ties' | 'bothBad' | 'unlistenable' | 'rate' | 'adherence';
	let sort = $state<Key | ''>((param('sort') as Key) || '');
	let desc = $state(param('dir') !== 'asc');
	const value = (t: AdminTakeRow, k: Key): number | string =>
		k === 'rate' ? winRate(t) : k === 'adherence' ? adherence(t) : k === 'avgListen' ? avgListen(t) : k === 'brief' ? t.brief : k === 'system' ? t.systemName : t[k];
	function sortBy(k: Key) {
		if (sort === k) desc = !desc;
		else {
			sort = k;
			desc = k !== 'brief' && k !== 'system';
		}
	}

	const fold = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase();
	const shown = $derived.by(() => {
		const q = fold(query.trim());
		const rows = takes.filter(
			(t) =>
				(!experiment || t.experiment === experiment) &&
				(!system || t.system === system) &&
				(show === 'all' ||
					(show === 'voted' && t.votes > 0) ||
					(show === 'unvoted' && t.votes === 0) ||
					(show === 'unlistenable' && t.unlistenable > 0) ||
					(show === 'flagged' && !!t.flags?.length) ||
					t.flags?.includes(show)) &&
				(!q || fold(`${t.brief} ${t.briefTitle} ${t.systemName} ${t.system}`).includes(q))
		);
		if (!sort) return rows;
		const k = sort;
		const dir = desc ? -1 : 1;
		return [...rows].sort((a, b) => {
			const x = value(a, k);
			const y = value(b, k);
			const c = typeof x === 'string' ? x.localeCompare(y as string) : x - (y as number);
			return c * dir || b.votes - a.votes;
		});
	});

	let pageNo = $state(Number(param('page')) || 1);
	let per = $state(50);
	const pages = $derived(Math.max(1, Math.ceil(shown.length / per)));
	let first = true;
	$effect(() => {
		[experiment, system, show, query, sort, desc, per];
		if (first) first = false;
		else untrack(() => (pageNo = 1));
	});
	$effect(() => {
		if (pageNo > pages) pageNo = pages;
	});
	$effect(() => {
		const p = new URLSearchParams();
		if (experiment) p.set('experiment', experiment);
		if (system) p.set('system', system);
		if (show !== 'all') p.set('show', show);
		if (query.trim()) p.set('q', query.trim());
		if (sort) p.set('sort', sort);
		if (sort && !desc) p.set('dir', 'asc');
		if (pageNo > 1) p.set('page', String(pageNo));
		const search = p.size ? `?${p}` : '';
		untrack(() => {
			if (search !== location.search) replaceState(location.pathname + search, {});
		});
	});

	const total = $derived(shown.reduce((n, t) => n + t.votes, 0) / 2);
	const unvoted = $derived(shown.filter((t) => t.votes === 0).length);
	const broken = $derived(shown.filter((t) => t.unlistenable > 0).length);
	const flagged = $derived(shown.filter((t) => t.flags?.length).length);
	const checked = $derived(shown.filter((t) => t.flags).length);
	const listened = $derived(shown.reduce((n, t) => n + t.listenedS, 0));

	const pct = (x: number) => (x < 0 ? '–' : `${Math.round(x * 100)}%`);
	const len = (s: number) => {
		const r = Math.round(s);
		return `${Math.floor(r / 60)}:${String(r % 60).padStart(2, '0')}`;
	};
	/** Long spans of listening: "3 h 12 min", "14 min", "40 s". */
	const span = (s: number) => {
		const m = Math.round(s / 60);
		return s < 60 ? `${Math.round(s)} s` : m < 60 ? `${m} min` : `${Math.floor(m / 60)} h ${m % 60} min`;
	};
	const COLUMNS: { key: Key; label: string; num?: boolean; tip?: string }[] = [
		{ key: 'brief', label: 'Brief' },
		{ key: 'system', label: 'System' },
		{ key: 'durationS', label: 'Length', num: true },
		{ key: 'listenedS', label: 'Listened', num: true, tip: 'Time judges spent listening to this take, over all its voted battles' },
		{ key: 'avgListen', label: 'Avg listen', num: true, tip: 'Listening time per voted battle, and how much of the take that is' },
		{ key: 'votes', label: 'Battles', num: true, tip: 'Voted battles this take was in, guests included' },
		{ key: 'wins', label: 'Won', num: true },
		{ key: 'losses', label: 'Lost', num: true, tip: 'Includes battles where it was marked unlistenable' },
		{ key: 'ties', label: 'Tie', num: true },
		{ key: 'bothBad', label: 'Both bad', num: true },
		{ key: 'unlistenable', label: 'Unlist.', num: true, tip: 'Times a judge marked this take unlistenable' },
		{ key: 'rate', label: 'Win %', num: true, tip: 'Won ÷ battles' },
		{ key: 'adherence', label: 'Follows', num: true, tip: 'How often judges said it follows the request more closely than the other take' }
	];
</script>

<svelte:head><title>Admin · Takes · Music Intelligence</title></svelte:head>

<div class="a-page">
	<PageHead title="Takes" summary="Every imported take of every brief, and how it did in voted battles.">
		{#snippet about()}
			<p>
				Votes from guests count here, though not in leaderboards. Marking a take unlistenable makes the other one win, so
				it also counts as a loss. Click a column to sort, a row to open the take.
			</p>
		{/snippet}
	</PageHead>

	<div class="stats">
		<Stat label="Takes" value={shown.length} note={shown.length < takes.length ? `of ${takes.length.toLocaleString('en-US')}` : undefined} />
		<Stat label="Voted battles" value={total} />
		<Stat label="Never in a battle" value={unvoted} />
		<Stat label="Marked unlistenable" value={broken} tone={broken ? 'bad' : undefined} />
		{#if checked}<Stat label="Technical flags" value={flagged} note="of {checked.toLocaleString('en-US')} checked" />{/if}
		<Stat label="Listened in total" value={span(listened)} />
	</div>

	<div class="filters a-toolbar">
		<Select
			label="Experiment"
			value={experiment}
			options={[{ value: '', label: 'All' }, ...experiments.map((e) => ({ value: e, label: e }))]}
			onchange={(v) => (experiment = v)}
		/>
		<Select label="System" value={system} options={[{ value: '', label: 'All' }, ...systems.map(([id, name]) => ({ value: id, label: name }))]} onchange={(v) => (system = v)} />
		<Select
			label="Show"
			value={show}
			options={[
				{ value: 'all', label: 'All takes' },
				{ value: 'voted', label: 'In at least one battle' },
				{ value: 'unvoted', label: 'Never in a battle' },
				{ value: 'unlistenable', label: 'Marked unlistenable' },
				{ value: 'flagged', label: 'Any technical flag' },
				...CHECKS.map((c) => ({ value: c.id, label: `Flag: ${c.label}` }))
			]}
			onchange={(v) => (show = v)}
		/>
		<div class="find"><SearchBox bind:value={query} label="Find takes" placeholder="Brief or system…" /></div>
	</div>

	{#if shown.length === 0}
		<div class="a-panel a-empty">No takes{takes.length ? ' match these filters' : ' imported yet'}.</div>
	{:else}
		<div class="table-wrap">
			<table class="a-table">
				<thead>
					<tr>
						{#each COLUMNS as c (c.key)}
							<th class:num={c.num} aria-sort={sort === c.key ? (desc ? 'descending' : 'ascending') : undefined}>
								<button type="button" class="sort" onclick={() => sortBy(c.key)}>
									{#if c.tip}<Tip text={c.tip}><span>{c.label}</span></Tip>{:else}{c.label}{/if}{#if sort === c.key}<span aria-hidden="true">{desc ? ' ↓' : ' ↑'}</span>{/if}
								</button>
							</th>
						{/each}
					</tr>
				</thead>
				<tbody>
					{#each pageOf(shown, pageNo, per) as t (`${t.experiment}/${t.brief}/${t.system}/${t.take}`)}
						{@const href = takeHref(t.brief, t.experiment, t.system, t.take)}
						<tr class="row" onclick={() => goto(href)}>
							<td>
								<a {href}><span class="mono">{t.brief}</span></a>
								<span class="muted">{t.briefTitle}</span>
								{#if !experiment && experiments.length > 1}<span class="mono muted exp">{t.experiment}</span>{/if}
							</td>
							<td>
								{t.systemName} <span class="mono muted">t{t.take}</span>
								{#each t.flags ?? [] as f (f)}<span class="flag">{CHECK_LABEL[f] ?? f}</span>{/each}
							</td>
							<td class="num mono">{len(t.durationS)}</td>
							<td class="num mono">{t.listenedS >= 1 ? span(t.listenedS) : '–'}</td>
							<td class="num mono">
								{#if t.listens}{len(avgListen(t))}{#if t.durationS > 0}<span class="muted share"> {Math.min(100, Math.round((100 * avgListen(t)) / t.durationS))}%</span>{/if}{:else}–{/if}
							</td>
							<td class="num">{t.votes || '–'}{#if t.guestVotes}<Tip text="{t.guestVotes} from guests"><span class="muted g"> ·{t.guestVotes}g</span></Tip>{/if}</td>
							<td class="num" class:good={t.wins > 0}>{t.wins || '–'}</td>
							<td class="num">{t.losses || '–'}</td>
							<td class="num">{t.ties || '–'}</td>
							<td class="num">{t.bothBad || '–'}</td>
							<td class="num" class:bad={t.unlistenable > 0}>{t.unlistenable || '–'}</td>
							<td class="num mono"><strong>{pct(winRate(t))}</strong></td>
							<td class="num mono">{pct(adherence(t))}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
	<Pager total={shown.length} page={pageNo} {per} noun="takes" onpage={(p) => (pageNo = p)} onper={(n) => (per = n)} />
</div>

<style>
	.flag {
		display: inline-block;
		margin-left: 4px;
		padding: 0 6px;
		border-radius: 999px;
		font-size: 0.72rem;
		color: var(--bad);
		border: 1px solid color-mix(in srgb, var(--bad) 45%, transparent);
		white-space: nowrap;
	}
	.stats {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
		gap: 10px;
	}
	.find {
		flex: 1 1 220px;
		max-width: 360px;
	}
	.sort {
		all: unset;
		cursor: pointer;
	}
	.sort:focus-visible {
		outline: 2px solid var(--signal);
		outline-offset: 2px;
	}
	.row {
		cursor: pointer;
	}
	.row:hover {
		background: color-mix(in srgb, var(--ink) 4%, transparent);
	}
	.exp {
		font-size: 0.75rem;
		margin-left: 6px;
	}
	.g {
		font-size: 0.75rem;
	}
	.share {
		font-size: 0.75rem;
	}
	.good {
		color: var(--good, inherit);
		font-weight: 600;
	}
	.bad {
		color: var(--bad);
		font-weight: 600;
	}
</style>
