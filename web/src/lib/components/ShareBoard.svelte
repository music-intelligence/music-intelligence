<script lang="ts">
	// Share a benchmark's leaderboard: an image made in the browser (wide or square,
	// dark or light) to download, copy or hand to the device's share sheet, the post
	// text and link to copy, and links that open a post on the main networks.
	import { Dialog } from '@ark-ui/svelte/dialog';
	import { Portal } from '@ark-ui/svelte/portal';
	import { SegmentGroup } from '@ark-ui/svelte/segment-group';
	import ShareIcon from '~icons/iconoir/share-ios';
	import XIcon from '~icons/iconoir/xmark';
	import DownloadIcon from '~icons/iconoir/download';
	import CopyIcon from '~icons/iconoir/copy';
	import LinkIcon from '~icons/iconoir/link';
	import ArrowIcon from '~icons/iconoir/arrow-up-right';
	import { canvasFile, drawShareImage, FORMATS, type ShareFormat, type ShareInput, type ShareTheme } from '#lib/shareImage.ts';
	import { systemLabel } from '#lib/api.ts';

	let { input, slug }: { input: ShareInput; slug: string } = $props();

	let open = $state(false);
	let format = $state<ShareFormat>('wide');
	let theme = $state<ShareTheme>('dark');
	let canvas: HTMLCanvasElement | undefined = $state();
	let drawing = $state(false);
	let note = $state<string | null>(null);

	const leader = $derived(input.rows.find((r) => r.rank === 1));
	const rated = $derived(input.rows.filter((r) => r.rating != null).length);
	const text = $derived(
		`${input.title} leaderboard on Music Intelligence${leader ? `: ${systemLabel(input.systems[leader.system], leader.system)} leads` : ''} after ${input.votesRated.toLocaleString('en')} blind votes. Listen and vote:`
	);
	const fileName = $derived(`music-intelligence-${slug}-${format}-${theme}.png`);
	const canShareFiles = $derived(typeof navigator !== 'undefined' && !!navigator.canShare?.({ files: [new File([], 'x.png', { type: 'image/png' })] }));
	const canCopyImage = $derived(typeof window !== 'undefined' && 'ClipboardItem' in window);

	$effect(() => {
		// Redraw whenever the dialog opens or a choice changes.
		if (!open || !canvas) return;
		const c = canvas;
		drawing = true;
		drawShareImage(c, input, format, theme).finally(() => (drawing = false));
	});

	function flash(msg: string) {
		note = msg;
		setTimeout(() => note === msg && (note = null), 2500);
	}
	async function download() {
		if (!canvas) return;
		const a = document.createElement('a');
		a.href = URL.createObjectURL(await canvasFile(canvas, fileName));
		a.download = fileName;
		a.click();
		setTimeout(() => URL.revokeObjectURL(a.href), 1000);
		flash('Image saved');
	}
	async function copyImage() {
		if (!canvas) return;
		try {
			await navigator.clipboard.write([new ClipboardItem({ 'image/png': canvasFile(canvas, fileName) })]);
			flash('Image copied');
		} catch {
			flash('Your browser would not copy the image: download it instead');
		}
	}
	async function copy(value: string, done: string) {
		try {
			await navigator.clipboard.writeText(value);
			flash(done);
		} catch {
			flash(value);
		}
	}
	async function shareSheet() {
		if (!canvas) return;
		try {
			await navigator.share({ files: [await canvasFile(canvas, fileName)], text: `${text} ${input.url}` });
		} catch {
			/* cancelled */
		}
	}

	const enc = encodeURIComponent;
	const networks = $derived([
		{ name: 'X', href: `https://x.com/intent/post?text=${enc(text)}&url=${enc(input.url)}` },
		{ name: 'Bluesky', href: `https://bsky.app/intent/compose?text=${enc(`${text} ${input.url}`)}` },
		{ name: 'LinkedIn', href: `https://www.linkedin.com/sharing/share-offsite/?url=${enc(input.url)}` },
		{ name: 'Reddit', href: `https://www.reddit.com/submit?url=${enc(input.url)}&title=${enc(`${input.title} leaderboard: blind votes on music AI`)}` }
	]);
</script>

<Dialog.Root {open} onOpenChange={(d) => (open = d.open)} lazyMount unmountOnExit>
	<Dialog.Trigger class="share-trigger"><ShareIcon aria-hidden="true" />Share ranking</Dialog.Trigger>
	<Portal>
		<Dialog.Backdrop class="share-backdrop" />
		<Dialog.Positioner>
			<Dialog.Content class="share-dialog tone-{input.area ?? 'create'}">
				<header class="sd-head">
					<div>
						<p class="sd-kicker mono"><span class="code">{input.code}</span><span>Share</span></p>
						<Dialog.Title class="sd-title">{input.title} leaderboard</Dialog.Title>
						<Dialog.Description class="sd-desc">
							{rated} systems, {input.votesRated.toLocaleString('en')} blind votes. The image is made in your browser.
						</Dialog.Description>
					</div>
					<Dialog.CloseTrigger class="sd-close" aria-label="Close"><XIcon aria-hidden="true" /></Dialog.CloseTrigger>
				</header>

				<div class="sd-body">
					<figure class="sd-preview" class:square={format === 'square'} class:busy={drawing}>
						<canvas bind:this={canvas} aria-label="Preview of the image: {input.title} leaderboard"></canvas>
						<figcaption class="mono">{FORMATS[format].w} × {FORMATS[format].h} · PNG</figcaption>
					</figure>

					<div class="sd-side">
						<div class="sd-group">
							<span class="sd-label mono">Shape</span>
							<SegmentGroup.Root class="sd-seg" orientation="horizontal" value={format} aria-label="Shape" onValueChange={(d) => d.value && (format = d.value as ShareFormat)}>
								<SegmentGroup.Indicator />
								<SegmentGroup.Item value="wide" title="1200 × 675: X, LinkedIn, Bluesky"
									><SegmentGroup.ItemText><span class="shape wide" aria-hidden="true"></span>Wide</SegmentGroup.ItemText><SegmentGroup.ItemHiddenInput /></SegmentGroup.Item
								>
								<SegmentGroup.Item value="square" title="1080 × 1080: Instagram, Threads"
									><SegmentGroup.ItemText><span class="shape sq" aria-hidden="true"></span>Square</SegmentGroup.ItemText><SegmentGroup.ItemHiddenInput /></SegmentGroup.Item
								>
							</SegmentGroup.Root>
						</div>
						<div class="sd-group">
							<span class="sd-label mono">Colours</span>
							<SegmentGroup.Root class="sd-seg" orientation="horizontal" value={theme} aria-label="Colours" onValueChange={(d) => d.value && (theme = d.value as ShareTheme)}>
								<SegmentGroup.Indicator />
								<SegmentGroup.Item value="dark"
									><SegmentGroup.ItemText><span class="swatch dark" aria-hidden="true"></span>Dark</SegmentGroup.ItemText><SegmentGroup.ItemHiddenInput /></SegmentGroup.Item
								>
								<SegmentGroup.Item value="light"
									><SegmentGroup.ItemText><span class="swatch light" aria-hidden="true"></span>Light</SegmentGroup.ItemText><SegmentGroup.ItemHiddenInput /></SegmentGroup.Item
								>
							</SegmentGroup.Root>
						</div>

						<div class="sd-actions">
							{#if canShareFiles}<button class="btn btn-signal" onclick={shareSheet}><ShareIcon aria-hidden="true" />Share…</button>{/if}
							<button class="btn" class:btn-signal={!canShareFiles} onclick={download}><DownloadIcon aria-hidden="true" />Download image</button>
							{#if canCopyImage}<button class="btn" onclick={copyImage}><CopyIcon aria-hidden="true" />Copy image</button>{/if}
						</div>

						<div class="sd-group">
							<span class="sd-label mono">Post</span>
							<div class="sd-text">
								<p>{text} <span class="url">{input.url.replace(/^https?:\/\//, '')}</span></p>
								<div class="sd-text-actions">
									<button class="mini" onclick={() => copy(`${text} ${input.url}`, 'Text copied')}><CopyIcon aria-hidden="true" />Copy text</button>
									<button class="mini" onclick={() => copy(input.url, 'Link copied')}><LinkIcon aria-hidden="true" />Copy link</button>
								</div>
							</div>
						</div>

						<div class="sd-group">
							<span class="sd-label mono">Open a post on</span>
							<ul class="sd-nets">
								{#each networks as n (n.name)}<li><a href={n.href} target="_blank" rel="noopener">{n.name}<ArrowIcon aria-hidden="true" /></a></li>{/each}
							</ul>
							<p class="sd-hint">The text and link are filled in; attach the image you saved or copied.</p>
						</div>
					</div>
				</div>
				<p class="sd-note mono" aria-live="polite" class:on={note}>{note ?? ''}</p>
			</Dialog.Content>
		</Dialog.Positioner>
	</Portal>
</Dialog.Root>

<style>
	:global(.share-backdrop) {
		position: fixed;
		inset: 0;
		z-index: 50;
		background: color-mix(in srgb, var(--bg) 70%, transparent);
		backdrop-filter: blur(6px);
	}
	:global(.share-dialog) {
		position: fixed;
		z-index: 51;
		left: 50%;
		top: 50%;
		translate: -50% -50%;
		width: min(1040px, calc(100vw - 24px));
		max-height: calc(100dvh - 24px);
		overflow: auto;
		padding: 24px 28px 18px;
		border: 1px solid var(--line-strong);
		border-radius: 14px;
		background: var(--bg);
		box-shadow: 0 30px 80px -24px rgba(0, 0, 0, 0.45);
		outline: none;
	}
	:global(.share-dialog .sd-head) {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 16px;
		padding-bottom: 18px;
		border-bottom: 1px solid var(--line);
	}
	:global(.share-dialog .sd-kicker) {
		display: flex;
		gap: 10px;
		margin: 0 0 6px;
		font-size: 0.7rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	:global(.share-dialog .sd-kicker .code) {
		color: var(--c, var(--signal));
		font-weight: 600;
	}
	:global(.share-dialog .sd-title) {
		margin: 0;
		font-size: 1.5rem;
		font-weight: 700;
		letter-spacing: -0.02em;
	}
	:global(.share-dialog .sd-desc) {
		margin: 4px 0 0;
		color: var(--muted);
		font-size: 0.9rem;
	}
	:global(.share-dialog .sd-close) {
		display: inline-grid;
		place-items: center;
		flex: none;
		width: 34px;
		height: 34px;
		border: 1px solid var(--line);
		border-radius: 999px;
		background: transparent;
		color: var(--muted);
		cursor: pointer;
		transition:
			color var(--dur-1) ease,
			border-color var(--dur-1) ease;
	}
	:global(.share-dialog .sd-close:hover) {
		color: var(--ink);
		border-color: var(--ink);
	}
	:global(.share-dialog .sd-close svg) {
		width: 16px;
		height: 16px;
	}
	:global(.share-dialog .sd-body) {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 300px;
		gap: 28px;
		padding-top: 20px;
	}
	:global(.share-dialog .sd-preview) {
		margin: 0;
		align-self: start;
		transition: opacity var(--dur-1) ease;
	}
	:global(.share-dialog .sd-preview canvas) {
		display: block;
		width: 100%;
		height: auto;
		border-radius: 8px;
		box-shadow:
			0 0 0 1px var(--line),
			0 18px 40px -22px rgba(0, 0, 0, 0.5);
	}
	:global(.share-dialog .sd-preview.square canvas) {
		width: min(100%, 520px);
		margin: 0 auto;
	}
	:global(.share-dialog .sd-preview.busy) {
		opacity: 0.55;
	}
	:global(.share-dialog .sd-preview figcaption) {
		margin-top: 10px;
		text-align: center;
		font-size: 0.68rem;
		letter-spacing: 0.1em;
		color: var(--muted);
	}
	:global(.share-dialog .sd-side) {
		display: flex;
		flex-direction: column;
		gap: 18px;
		min-width: 0;
	}
	:global(.share-dialog .sd-group) {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	:global(.share-dialog .sd-label) {
		font-size: 0.68rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	/* Two-way choice: a quiet track with a sliding thumb (Ark's indicator). */
	:global(.share-dialog .sd-seg) {
		position: relative;
		display: grid;
		grid-auto-flow: column;
		grid-auto-columns: 1fr;
		padding: 3px;
		border: 1px solid var(--line);
		border-radius: 10px;
		background: var(--surface-2);
	}
	:global(.share-dialog .sd-seg [data-part='indicator']) {
		left: var(--left);
		top: var(--top);
		width: var(--width);
		height: var(--height);
		border-radius: 7px;
		background: var(--bg);
		box-shadow:
			0 0 0 1px var(--line-strong),
			0 1px 2px rgba(0, 0, 0, 0.12);
		transition:
			left var(--dur-2) var(--ease-out),
			width var(--dur-2) var(--ease-out);
	}
	:global(.share-dialog .sd-seg [data-part='item']) {
		position: relative;
		z-index: 1;
		display: flex;
		justify-content: center;
		padding: 7px 10px;
		font-size: 0.86rem;
		color: var(--muted);
		cursor: pointer;
		transition: color var(--dur-1) ease;
	}
	:global(.share-dialog .sd-seg [data-part='item'][data-state='checked']) {
		color: var(--ink);
		font-weight: 600;
	}
	:global(.share-dialog .sd-seg [data-part='item-text']) {
		display: inline-flex;
		align-items: center;
		gap: 8px;
	}
	:global(.share-dialog .shape) {
		display: inline-block;
		border: 1.5px solid currentColor;
		border-radius: 2px;
	}
	:global(.share-dialog .shape.wide) {
		width: 16px;
		height: 9px;
	}
	:global(.share-dialog .shape.sq) {
		width: 11px;
		height: 11px;
	}
	:global(.share-dialog .swatch) {
		width: 11px;
		height: 11px;
		border-radius: 50%;
		box-shadow: 0 0 0 1px var(--line-strong);
	}
	:global(.share-dialog .swatch.dark) {
		background: #0c0d10;
	}
	:global(.share-dialog .swatch.light) {
		background: #fff;
	}
	:global(.share-dialog .sd-actions) {
		display: grid;
		gap: 8px;
	}
	:global(.share-dialog .sd-actions .btn) {
		width: 100%;
	}
	:global(.share-dialog .sd-actions svg),
	:global(.share-dialog .mini svg),
	:global(.share-trigger svg) {
		width: 16px;
		height: 16px;
	}
	:global(.share-dialog .sd-text) {
		border: 1px solid var(--line);
		border-radius: 10px;
		overflow: hidden;
	}
	:global(.share-dialog .sd-text p) {
		margin: 0;
		padding: 10px 12px;
		font-size: 0.86rem;
		line-height: 1.45;
		color: var(--ink-2);
	}
	:global(.share-dialog .sd-text .url) {
		color: var(--signal);
	}
	:global(.share-dialog .sd-text-actions) {
		display: grid;
		grid-template-columns: 1fr 1fr;
		border-top: 1px solid var(--line);
	}
	:global(.share-dialog .mini) {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 6px;
		padding: 8px;
		border: 0;
		background: transparent;
		color: var(--ink-2);
		font: 500 0.82rem/1 var(--font-sans);
		cursor: pointer;
	}
	:global(.share-dialog .mini + .mini) {
		border-left: 1px solid var(--line);
	}
	:global(.share-dialog .mini:hover) {
		background: var(--surface-2);
		color: var(--ink);
	}
	:global(.share-dialog .sd-nets) {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	:global(.share-dialog .sd-nets a) {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		padding: 6px 10px;
		border: 1px solid var(--line);
		border-radius: 999px;
		color: var(--ink);
		font-size: 0.84rem;
		text-decoration: none;
		transition: border-color var(--dur-1) ease;
	}
	:global(.share-dialog .sd-nets a:hover) {
		border-color: var(--ink);
	}
	:global(.share-dialog .sd-nets svg) {
		width: 12px;
		height: 12px;
		color: var(--muted);
	}
	:global(.share-dialog .sd-hint) {
		margin: 0;
		font-size: 0.78rem;
		color: var(--muted);
	}
	:global(.share-dialog .sd-note) {
		min-height: 1.2em;
		margin: 14px 0 0;
		font-size: 0.72rem;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--ok);
		opacity: 0;
		transition: opacity var(--dur-1) ease;
	}
	:global(.share-dialog .sd-note.on) {
		opacity: 1;
	}
	@media (max-width: 820px) {
		:global(.share-dialog) {
			padding: 18px 16px 14px;
		}
		:global(.share-dialog .sd-body) {
			grid-template-columns: 1fr;
			gap: 20px;
		}
	}
	/* A quiet text link beside the page's main button: the share dialog is a side errand. */
	:global(.share-trigger) {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		padding: 8px 4px;
		border: 0;
		background: none;
		color: var(--ink-2);
		font: 500 0.92rem/1 var(--font-sans);
		cursor: pointer;
	}
	:global(.share-trigger:hover) {
		color: var(--ink);
	}
	:global(.share-trigger svg) {
		width: 17px;
		height: 17px;
	}
</style>
