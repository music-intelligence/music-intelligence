<script lang="ts">
	// What a story covers in the catalogue: a card for each model, maker, service or app,
	// with its logo, what it is and a line about it, linking to its page.
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import type { SearchItem } from '#lib/search.ts';
	import ArrowIcon from '~icons/iconoir/arrow-right';

	let { items }: { items: SearchItem[] } = $props();

	const KIND: Partial<Record<SearchItem['kind'], string>> = {
		model: 'Model',
		family: 'Model family',
		service: 'Service',
		app: 'App',
		hardware: 'Hardware',
		dataset: 'Dataset',
		paper: 'Paper',
		maker: 'Maker',
		benchmark: 'Benchmark'
	};
</script>

{#if items.length}
	<section class="related" aria-labelledby="related-h">
		<h2 id="related-h" class="mono">In the catalogue</h2>
		<ul class:one={items.length === 1}>
			{#each items as it (it.href)}
				<li>
					<a href={it.href}>
						<MakerLogo logo={it.logo} name={it.title} size={40} />
						<span class="txt">
							<span class="k mono">{KIND[it.kind] ?? 'Page'}</span>
							<b>{it.title}</b>
							{#if it.sub}<span class="sub">{it.sub}</span>{/if}
						</span>
						<ArrowIcon class="go" />
					</a>
				</li>
			{/each}
		</ul>
	</section>
{/if}

<style>
	.related {
		margin-top: 30px;
	}
	h2 {
		margin: 0 0 12px;
		font-size: 0.66rem;
		font-weight: 500;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	ul {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 10px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	ul.one {
		grid-template-columns: minmax(0, 1fr);
	}
	a {
		display: grid;
		grid-template-columns: 40px minmax(0, 1fr) 14px;
		align-items: center;
		gap: 14px;
		height: 100%;
		padding: 14px 16px;
		border: 1px solid var(--line);
		border-radius: 12px;
		color: var(--ink);
		text-decoration: none;
		transition:
			border-color 0.15s,
			background 0.15s;
	}
	a:hover {
		border-color: var(--line-strong);
		background: var(--surface-2);
	}
	.txt {
		display: flex;
		flex-direction: column;
		gap: 3px;
		min-width: 0;
	}
	.k {
		font-size: 0.6rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	b {
		font-size: 0.98rem;
		font-weight: 640;
		letter-spacing: -0.01em;
	}
	.sub {
		overflow: hidden;
		font-size: 0.8rem;
		color: var(--ink-2);
		white-space: nowrap;
		text-overflow: ellipsis;
	}
	a :global(.go) {
		width: 14px;
		height: 14px;
		color: var(--muted);
		opacity: 0;
		transform: translateX(-4px);
		transition:
			opacity 0.15s,
			transform 0.15s;
	}
	a:hover :global(.go) {
		opacity: 1;
		transform: none;
	}
	@media (max-width: 560px) {
		ul {
			grid-template-columns: minmax(0, 1fr);
		}
	}
</style>
