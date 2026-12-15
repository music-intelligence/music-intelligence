<script lang="ts">
	// A number tile for admin pages: label, value, an optional change against
	// the period before, a note, and a link to the rows behind it.
	let {
		label,
		value,
		prev,
		note,
		href,
		tone
	}: {
		label: string;
		value: number | string;
		/** The same figure for the period before, to show the change. */
		prev?: number;
		note?: string;
		href?: string;
		tone?: 'signal' | 'ok' | 'bad';
	} = $props();

	const delta = $derived(prev == null || typeof value !== 'number' ? null : value - prev);
	const fmt = (n: number | string) => (typeof n === 'number' ? n.toLocaleString('en-US') : n);
</script>

<svelte:element this={href ? 'a' : 'div'} {href} class="stat tone-{tone ?? 'none'}" class:link={!!href}>
	<span class="label">{label}</span>
	<span class="value">{fmt(value)}</span>
	<span class="foot">
		{#if delta != null}
			<span class="delta" class:up={delta > 0} class:down={delta < 0}>{delta > 0 ? '↑' : delta < 0 ? '↓' : '→'} {Math.abs(delta).toLocaleString('en-US')}</span>
		{/if}
		{#if note}<span class="note">{note}</span>{/if}
	</span>
</svelte:element>

<style>
	.stat {
		display: flex;
		flex-direction: column;
		gap: 4px;
		padding: 14px 16px;
		border: 1px solid var(--line);
		border-radius: var(--radius);
		background: var(--surface);
		color: var(--ink);
		text-decoration: none;
		min-width: 0;
	}
	.stat.link:hover {
		border-color: var(--line-strong);
	}
	.label {
		font-size: 0.8rem;
		color: var(--muted);
	}
	.value {
		font-size: 1.75rem;
		line-height: 1.1;
		font-variant-numeric: tabular-nums;
		letter-spacing: -0.01em;
	}
	.tone-signal .value {
		color: var(--signal-ink);
	}
	.tone-ok .value {
		color: var(--ok);
	}
	.tone-bad .value {
		color: var(--bad);
	}
	.foot {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
		font-size: 0.76rem;
		color: var(--muted);
		min-height: 1em;
	}
	.delta {
		font-family: var(--font-mono);
		font-size: 0.72rem;
	}
	.delta.up {
		color: var(--ok);
	}
	.delta.down {
		color: var(--bad);
	}
</style>
