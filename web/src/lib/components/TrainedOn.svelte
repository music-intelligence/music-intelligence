<script lang="ts">
	// "Trained on": what a model's maker says about its training data, and the datasets and
	// other music it was trained on, each with who says so and where.
	import Tip from '#lib/components/ui/Tip.svelte';
	import { partialDate } from '#lib/api.ts';
	import { BASIS, DISCLOSURE, type Training, type TrainingBasis } from '#lib/datasets.ts';

	let { training: t, names }: { training: Training; names: Record<string, string> } = $props();
	const ORDER: TrainingBasis[] = ['maker', 'reported', 'alleged'];
	const rows = $derived(
		[
			...(t.datasets ?? []).map((x) => ({ href: `/datasets/${x.dataset}` as string | null, what: names[x.dataset] ?? x.dataset, note: x.note ?? '', basis: x.basis, source: x.source })),
			...(t.other ?? []).map((x) => ({ href: null, what: x.what, note: '', basis: x.basis, source: x.source }))
		].sort((a, b) => ORDER.indexOf(a.basis) - ORDER.indexOf(b.basis))
	);
	const host = (url: string) => {
		try {
			return new URL(url).hostname.replace(/^www\./, '');
		} catch {
			return url;
		}
	};
</script>

<p class="says"><b>{DISCLOSURE[t.disclosure].label}.</b> {DISCLOSURE[t.disclosure].text}</p>
{#if t.note}<p class="d-note">{t.note}</p>{/if}
{#if rows.length}
	<ul class="d-rows on">
		{#each rows as r (r.what + r.source)}
			<li>
				<span class="what">{#if r.href}<a class="d-row-link" href={r.href}>{r.what}</a>{:else}<span>{r.what}</span>{/if}{#if r.note}<span class="sub">{r.note}</span>{/if}</span>
				<span class="basis"><Tip text={BASIS[r.basis].tip}><span>{BASIS[r.basis].label}</span></Tip></span>
				<a class="src" href={r.source} rel="external noopener nofollow">{host(r.source)} ↗</a>
			</li>
		{/each}
	</ul>
{/if}
<p class="d-note">Checked on {partialDate(t.as_of)}. Models may have been trained on more than is listed.</p>

<style>
	.says {
		max-width: 72ch;
		margin: 0 0 14px;
		color: var(--ink-2);
	}
	.says b {
		color: var(--ink);
	}
	.on {
		margin: 14px 0;
	}
	.on > li {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto 180px;
		align-items: center;
		gap: 4px 18px;
		padding: 9px 0;
		font-size: 0.88rem;
	}
	.what {
		display: flex;
		flex-direction: column;
		min-width: 0;
		font-size: 0.98rem;
		color: var(--ink);
	}
	.what a {
		font-weight: 600;
		color: inherit;
		text-decoration: none;
	}
	.sub {
		font-size: 0.8rem;
		color: var(--muted);
	}
	.basis {
		color: var(--muted);
	}
	.src {
		position: relative;
		z-index: 1;
		overflow: hidden;
		text-align: right;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: var(--muted);
		text-decoration: none;
	}
	.src:hover {
		color: var(--signal-ink);
	}
	@media (max-width: 640px) {
		.on > li {
			grid-template-columns: minmax(0, 1fr) auto;
		}
		.what {
			grid-column: 1 / -1;
		}
		.src {
			max-width: 140px;
		}
	}
</style>
