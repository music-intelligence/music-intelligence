<script lang="ts">
	import PageHead from '#lib/components/admin/PageHead.svelte';
	import Pager from '#lib/components/admin/Pager.svelte';
	import SearchBox from '#lib/components/admin/SearchBox.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import Tip from '#lib/components/ui/Tip.svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { adminBattleHref, type AdminBattle, type AdminSide, type BattleDeal, type BattleState } from '#lib/api.ts';
	import { ago, when, withQuery, KIND_LABEL, STATE_LABEL, STATE_TIP } from '#lib/admin.ts';
	import Comment from '~icons/iconoir/chat-bubble';
	import Filter from '~icons/iconoir/filter';

	let { data } = $props();
	const log = $derived(data.log);
	const param = (k: string) => page.url.searchParams.get(k) ?? '';
	const current = $derived(param('state') || 'all');
	let query = $state(page.url.searchParams.get('q') ?? '');
	$effect(() => {
		query = page.url.searchParams.get('q') ?? '';
	});

	const CHOICE: Record<string, string> = { a: 'A better', b: 'B better', tie: 'Tie', both_bad: 'Both bad' };
	const STATES: (BattleState | 'all')[] = ['all', 'voted', 'open', 'put_back', 'skipped', 'abandoned'];
	const filtered = $derived(['experiment', 'kind', 'q', 'system', 'comment', 'deal'].some((k) => page.url.searchParams.has(k)));

	const go = (changes: Record<string, string | number | null>) => goto(withQuery(page.url, changes), { reset: false });
	const won = (b: AdminBattle, side: 'a' | 'b') => b.choice === side;
	const changed = (s: AdminSide) => !!(s.used && (s.used.style_changed || s.used.lyrics_changed));
	const secs = (s: number | null) => (s == null ? '–' : `${Math.round(s)}s`);
	const nameOf = (id: string) => log.systems.find((s) => s.id === id)?.name ?? id;

	/** What a judge narrowed, in a few words, and in full for the tip. */
	function deal(d: BattleDeal) {
		const parts: string[] = [];
		if (d.weights) parts.push('open weights only');
		if (d.tasks?.length) parts.push(`${d.tasks.length} task${d.tasks.length > 1 ? 's' : ''}: ${d.tasks.join(', ')}`);
		if (d.systems?.length) parts.push(`only ${d.systems.map(nameOf).join(', ')}`);
		if (d.versus?.length) parts.push(`versus ${d.versus.map(nameOf).join(', ')}`);
		if (d.experiment) parts.push(`experiment ${d.experiment}`);
		return parts.join(' · ');
	}
</script>

<svelte:head><title>Admin · Battles · Music Intelligence</title></svelte:head>

<div class="a-page">
	<PageHead title="Battles" summary="Every battle dealt to a judge, newest first, with the systems named.">
		{#snippet about()}
			<p>
				Judges never see this: in a battle they get only the brief's own prompt and lyrics. Open battles wait for their
				judge's vote; after an hour unanswered they are abandoned. Put-back battles (New battle, or changed preferences:
				the pair may come again), skipped ones (Skip: that pair never comes back to that judge) and abandoned ones count
				for nothing.
			</p>
			<p>
				A dot next to a system means the service rewrote the request (Suno's expanded style, lyrics a system wrote
				itself); the battle shows what it actually used. The filter icon marks battles dealt under narrowed battle
				preferences; battles from before v0.124 did not record them.
			</p>
		{/snippet}
	</PageHead>

	<nav class="a-chips" aria-label="State">
		{#each STATES as s (s)}
			<a
				class="a-chip"
				class:on={current === s}
				href={withQuery(page.url, { state: s === 'all' ? null : s })}
				data-sveltekit-reset="false"
				aria-current={current === s ? 'true' : undefined}
			>
				{s === 'all' ? 'All' : STATE_LABEL[s]}<span class="n">{log.states[s].toLocaleString('en-US')}</span>
			</a>
		{/each}
	</nav>

	<div class="a-toolbar">
		<div class="grow"><SearchBox bind:value={query} label="Search battles" placeholder="Judge, brief id or title…" onsearch={(v) => go({ q: v.trim() || null })} /></div>
		<Select
			label="Experiment"
			value={param('experiment')}
			options={[{ value: '', label: 'All experiments' }, ...log.experiments.map((e) => ({ value: e, label: e }))]}
			onchange={(v) => go({ experiment: v || null })}
		/>
		<Select
			label="System"
			value={param('system')}
			options={[{ value: '', label: 'Any system' }, ...log.systems.map((s) => ({ value: s.id, label: s.name }))]}
			onchange={(v) => go({ system: v || null })}
		/>
		<Select
			label="Judge"
			value={param('kind')}
			options={[
				{ value: '', label: 'Anyone' },
				{ value: 'person', label: 'People' },
				{ value: 'service', label: 'AI judges' },
				{ value: 'guest', label: 'Guests' }
			]}
			onchange={(v) => go({ kind: v || null })}
		/>
		<Select
			label="Preferences"
			value={param('deal')}
			options={[
				{ value: '', label: 'Any' },
				{ value: 'default', label: 'Default' },
				{ value: 'narrowed', label: 'Narrowed by the judge' },
				{ value: 'unknown', label: 'Not recorded (before v0.124)' }
			]}
			onchange={(v) => go({ deal: v || null })}
		/>
		<button class="a-chip" class:on={param('comment') === '1'} aria-pressed={param('comment') === '1'} onclick={() => go({ comment: param('comment') === '1' ? null : '1' })}>
			<Comment aria-hidden="true" width="14" height="14" /> With a comment
		</button>
		{#if filtered}<a class="clear" href={withQuery(page.url, { experiment: null, kind: null, q: null, system: null, comment: null, deal: null })}>Clear filters</a>{/if}
	</div>

	{#if log.battles.length === 0}
		<div class="a-panel a-empty">No battles{filtered || current !== 'all' ? ' match these filters' : ' yet'}.</div>
	{:else}
		<div class="table-wrap">
			<table class="a-table">
				<thead>
					<tr>
						<th>Dealt</th>
						<th>Judge</th>
						<th>Brief</th>
						<th>A</th>
						<th>B</th>
						<th>Result</th>
						<th class="num">Listened A / B</th>
					</tr>
				</thead>
				<tbody>
					{#each log.battles as b (b.id)}
						<tr class="link" onclick={(e) => !(e.target as HTMLElement).closest('a') && goto(adminBattleHref(b.id))}>
							<td class="nowrap"><a href={adminBattleHref(b.id)} title={when(b.createdAt)}>{ago(b.createdAt)} ago</a></td>
							<td>
								<span class="judge">
									<a href="/u/{b.user}">{b.user}</a>
									{#if b.userKind !== 'person'}<span class="badge kind">{KIND_LABEL[b.userKind]}</span>{/if}
									{#if b.comment}<Tip text={b.comment}><Comment class="ico" aria-label="Has a comment" /></Tip>{/if}
									{#if b.deal && Object.keys(b.deal).length}<Tip text="Dealt under narrowed preferences: {deal(b.deal)}"><Filter class="ico" aria-label="Narrowed preferences" /></Tip>{/if}
								</span>
							</td>
							<td class="brief"><span class="mono">{b.brief}</span> <span class="muted">{b.briefTitle}</span></td>
							<td class:win={won(b, 'a')}>{b.a.name} <span class="mono muted">t{b.a.take}</span>{#if changed(b.a)}<Tip text="The service changed the request"><span class="dot">●</span></Tip>{/if}</td>
							<td class:win={won(b, 'b')}>{b.b.name} <span class="mono muted">t{b.b.take}</span>{#if changed(b.b)}<Tip text="The service changed the request"><span class="dot">●</span></Tip>{/if}</td>
							<td class="nowrap">
								{#if b.choice}<span class="badge result">{CHOICE[b.choice] ?? b.choice}</span>
								{:else}<Tip text={STATE_TIP[b.status]}><span class="badge state-{b.status}">{STATE_LABEL[b.status]}</span></Tip>{/if}
							</td>
							<td class="num mono nowrap">{secs(b.listenA)} / {secs(b.listenB)}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
	<Pager total={log.total} page={log.page} per={log.per} noun="battles" href={(p) => withQuery(page.url, { page: p })} onper={(n) => go({ per: n === 50 ? null : n })} />
</div>

<style>
	.a-toolbar :global([data-scope='select'][data-part='root']) {
		min-width: 150px;
	}
	.a-toolbar > .a-chip {
		height: 38px;
	}
	.clear {
		align-self: center;
		font-size: 0.85rem;
	}
	.judge {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		white-space: nowrap;
	}
	.judge .kind {
		margin: 0;
	}
	.judge :global(.ico) {
		width: 14px;
		height: 14px;
		color: var(--muted);
	}
	.brief {
		max-width: 260px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	td.win {
		font-weight: 600;
	}
	.dot {
		color: var(--signal);
		font-size: 0.6rem;
		margin-left: 6px;
		vertical-align: middle;
	}
	.badge.result {
		color: var(--ink);
	}
	.state-open {
		color: var(--signal-ink);
		border-color: color-mix(in srgb, var(--signal) 40%, transparent);
		background: var(--signal-soft);
	}
	.state-put_back,
	.state-skipped,
	.state-abandoned {
		color: var(--muted);
		border-style: dashed;
	}
</style>
