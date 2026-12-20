<script lang="ts">
	// An app's screenshots as thumbnails; one opens big in a dialog (Ark UI),
	// with the others a key or click away. Each credits where it comes from.
	import { Dialog } from '@ark-ui/svelte/dialog';
	import { Portal } from '@ark-ui/svelte/portal';
	import { backdrop } from '#lib/backdrop.ts';
	import { previewSrc, screenshotSrc } from '#lib/api.ts';

	type Shot = { file: string; caption: string; source: string; featured?: boolean };
	let { service, name, shots }: { service: string; name: string; shots: Shot[] } = $props();

	// The featured one first.
	const list = $derived([...shots].sort((a, b) => Number(!!b.featured) - Number(!!a.featured)));
	let at = $state<number | null>(null);
	const cur = $derived(at === null ? null : list[at]);
	const go = (d: number) => at !== null && (at = (at + d + list.length) % list.length);
	const host = (url: string) => {
		try {
			const u = new URL(url);
			return u.hostname === 'raw.githubusercontent.com' ? `github.com/${u.pathname.split('/').slice(1, 3).join('/')}` : u.hostname.replace(/^www\./, '');
		} catch {
			return url;
		}
	};
</script>

<ul class="thumbs" class:one={list.length === 1}>
	{#each list as sh, i (sh.file)}
		<li>
			<button type="button" class="thumb" onclick={() => (at = i)} aria-label="Open screenshot: {sh.caption}">
				<img src={previewSrc(service, sh.file, list.length === 1 ? 1280 : 800)} alt="{name}: {sh.caption}" loading="lazy" {@attach backdrop} />
			</button>
			<p class="cap small">{sh.caption}</p>
		</li>
	{/each}
</ul>

<Dialog.Root open={at !== null} onOpenChange={(d) => !d.open && (at = null)}>
	<Portal>
		<Dialog.Backdrop class="shot-backdrop" />
		<Dialog.Positioner class="shot-pos">
			<Dialog.Content class="shot-dialog" onkeydown={(e: KeyboardEvent) => (e.key === 'ArrowRight' ? go(1) : e.key === 'ArrowLeft' ? go(-1) : null)}>
				{#if cur && at !== null}
					<img src={screenshotSrc(service, cur.file)} alt="{name}: {cur.caption}" />
					<div class="bar">
						<Dialog.Title class="shot-title">{cur.caption}</Dialog.Title>
						<span class="muted small">
							{at + 1} / {list.length} · from <a href={cur.source} rel="external noopener">{host(cur.source)}</a>
						</span>
						<span class="nav">
							{#if list.length > 1}
								<button type="button" onclick={() => go(-1)} aria-label="Previous screenshot">←</button>
								<button type="button" onclick={() => go(1)} aria-label="Next screenshot">→</button>
							{/if}
							<Dialog.CloseTrigger class="shot-close" aria-label="Close">✕</Dialog.CloseTrigger>
						</span>
					</div>
				{/if}
			</Dialog.Content>
		</Dialog.Positioner>
	</Portal>
</Dialog.Root>

<style>
	.thumbs {
		list-style: none;
		padding: 0;
		margin: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
		gap: 18px 16px;
	}
	.thumbs.one {
		grid-template-columns: minmax(0, 640px);
	}
	.thumb {
		display: block;
		width: 100%;
		padding: 0;
		border: 1px solid var(--line);
		border-radius: var(--radius);
		overflow: hidden;
		background: var(--surface, var(--bg));
		cursor: zoom-in;
		aspect-ratio: 16 / 10;
	}
	.thumb:hover {
		border-color: var(--ink-2);
	}
	.thumb img {
		display: block;
		width: 100%;
		height: 100%;
		object-fit: contain; /* the whole picture, whatever its shape */
	}
	.cap {
		margin: 6px 0 0;
		color: var(--ink-2);
	}
	:global(.shot-backdrop) {
		position: fixed;
		inset: 0;
		z-index: 80;
		background: color-mix(in srgb, #000 78%, transparent);
	}
	:global(.shot-pos) {
		position: fixed;
		inset: 0;
		z-index: 81;
		display: grid;
		place-items: center;
		padding: 24px;
	}
	:global(.shot-dialog) {
		display: flex;
		flex-direction: column;
		gap: 10px;
		max-width: min(1400px, 100%);
		max-height: 100%;
		outline: none;
	}
	:global(.shot-dialog) img {
		min-height: 0;
		max-width: 100%;
		max-height: calc(100vh - 120px);
		object-fit: contain;
		border-radius: 8px;
	}
	.bar {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 4px 14px;
		color: #eee;
	}
	.bar a {
		color: inherit;
	}
	:global(.shot-title) {
		margin: 0;
		font-size: 0.95rem;
		font-weight: 500;
	}
	.nav {
		margin-left: auto;
		display: flex;
		gap: 6px;
	}
	.nav button,
	.nav :global(.shot-close) {
		width: 34px;
		height: 34px;
		border: 1px solid #555;
		border-radius: 999px;
		background: none;
		color: #eee;
		font: inherit;
		cursor: pointer;
	}
	.nav button:hover,
	.nav :global(.shot-close:hover) {
		border-color: #aaa;
	}
</style>
