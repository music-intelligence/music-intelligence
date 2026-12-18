<script lang="ts">
	// Videos of a device or app as covers kept on this site. One plays in a dialog (Ark UI)
	// from YouTube's no-cookie address; nothing is asked of YouTube before that.
	import { Dialog } from '@ark-ui/svelte/dialog';
	import { Portal } from '@ark-ui/svelte/portal';
	import { partialDate, screenshotSrc, type ServiceVideo } from '#lib/api.ts';
	import PlayIcon from '~icons/iconoir/play-solid';

	let { service, videos }: { service: string; videos: ServiceVideo[] } = $props();
	let cur = $state<ServiceVideo | null>(null);
	const length = (s: number) => `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;
	const embed = (v: ServiceVideo) => `https://www.youtube-nocookie.com/embed/${new URL(v.url).searchParams.get('v')}?autoplay=1&rel=0`;
</script>

<ul class="videos">
	{#each videos as v (v.url)}
		<li class:vertical={v.vertical}>
			<button type="button" onclick={() => (cur = v)} aria-label="Play: {v.title}">
				<img src={screenshotSrc(service, v.poster)} alt="" loading="lazy" />
				<span class="play"><PlayIcon aria-hidden="true" /></span>
				{#if v.seconds}<span class="len mono">{length(v.seconds)}</span>{/if}
			</button>
			<p>{v.title}</p>
			{#if v.date}<p class="when">{partialDate(v.date)}</p>{/if}
		</li>
	{/each}
</ul>
<p class="from">Videos play from YouTube, and nothing loads from it until you open one.</p>

<Dialog.Root open={!!cur} onOpenChange={(d) => !d.open && (cur = null)}>
	<Portal>
		<Dialog.Backdrop class="video-backdrop" />
		<Dialog.Positioner class="video-pos">
			<Dialog.Content class="video-dialog">
				{#if cur}
					<iframe class:vertical={cur.vertical} src={embed(cur)} title={cur.title} allow="autoplay; encrypted-media; fullscreen; picture-in-picture" allowfullscreen></iframe>
					<div class="bar">
						<Dialog.Title class="video-title">{cur.title}</Dialog.Title>
						<a href={cur.url} rel="external noopener">{cur.by ? `${cur.by} on YouTube` : 'On YouTube'} ↗</a>
						<Dialog.CloseTrigger class="video-close" aria-label="Close">✕</Dialog.CloseTrigger>
					</div>
				{/if}
			</Dialog.Content>
		</Dialog.Positioner>
	</Portal>
</Dialog.Root>

<style>
	/* Upright and wide covers stand at one height, side by side. */
	.videos {
		--h: 270px;
		display: flex;
		flex-wrap: wrap;
		gap: 22px 16px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		width: calc(var(--h) * 16 / 9);
		max-width: 100%;
	}
	li.vertical {
		width: calc(var(--h) * 9 / 16);
	}
	button {
		position: relative;
		display: block;
		width: 100%;
		aspect-ratio: 16 / 9;
		padding: 0;
		overflow: hidden;
		border: 1px solid var(--line);
		border-radius: var(--radius);
		background: var(--surface-2);
		cursor: pointer;
	}
	.vertical button {
		aspect-ratio: 9 / 16;
	}
	img {
		display: block;
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.play {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
	}
	.play :global(svg) {
		box-sizing: border-box;
		width: 46px;
		height: 46px;
		padding: 12px;
		border-radius: 999px;
		background: rgb(0 0 0 / 0.62);
		color: #fff;
		transition: background var(--dur-1);
	}
	button:hover .play :global(svg) {
		background: var(--signal);
	}
	.len {
		position: absolute;
		right: 8px;
		bottom: 8px;
		padding: 2px 6px;
		border-radius: 4px;
		background: rgb(0 0 0 / 0.72);
		font-size: 0.7rem;
		color: #fff;
	}
	li p {
		margin: 8px 0 0;
		font-size: 0.86rem;
		line-height: 1.35;
		color: var(--ink-2);
	}
	li .when {
		margin-top: 2px;
		font-size: 0.78rem;
		color: var(--muted);
	}
	.from {
		margin: 18px 0 0;
		font-size: 0.8rem;
		color: var(--muted);
	}
	:global(.video-backdrop) {
		position: fixed;
		inset: 0;
		z-index: 80;
		background: rgb(0 0 0 / 0.82);
	}
	:global(.video-pos) {
		position: fixed;
		inset: 0;
		z-index: 81;
		display: grid;
		place-items: center;
		padding: 20px;
	}
	:global(.video-dialog) {
		outline: none;
	}
	iframe {
		display: block;
		width: min(1120px, calc(100vw - 40px), calc((100vh - 120px) * 16 / 9));
		aspect-ratio: 16 / 9;
		border: 0;
		border-radius: 8px;
		background: #000;
	}
	iframe.vertical {
		width: min(calc(100vw - 40px), calc((100vh - 120px) * 9 / 16));
		aspect-ratio: 9 / 16;
	}
	.bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 4px 14px;
		margin-top: 10px;
		font-size: 0.86rem;
		color: #eee;
	}
	.bar a {
		color: #bbb;
	}
	:global(.video-title) {
		margin: 0;
		font-size: 0.95rem;
		font-weight: 500;
	}
	.bar :global(.video-close) {
		width: 34px;
		height: 34px;
		margin-left: auto;
		border: 1px solid #555;
		border-radius: 999px;
		background: none;
		color: #eee;
		font: inherit;
		cursor: pointer;
	}
	@media (max-width: 640px) {
		.videos {
			--h: 240px;
		}
	}
</style>
