<script lang="ts">
	// A device's photograph, or, until one is cleared for use, the sign of its type.
	import { backdrop } from '#lib/backdrop.ts';
	import { DEVICE_TYPE, previewSrc, type Service } from '#lib/api.ts';
	import InstrumentIcon from '~icons/iconoir/music-double-note';
	import SamplerIcon from '~icons/iconoir/view-grid';
	import EffectsIcon from '~icons/iconoir/sound-high';
	import DjIcon from '~icons/iconoir/compact-disc';
	import ControllerIcon from '~icons/iconoir/settings';
	import OtherIcon from '~icons/iconoir/cpu';

	let { service, small = false }: { service: Service; small?: boolean } = $props();
	const ICON = { instrument: InstrumentIcon, sampler: SamplerIcon, effects: EffectsIcon, dj: DjIcon, controller: ControllerIcon, other: OtherIcon };
	const type = $derived(service.meta.device?.type ?? 'other');
	const Icon = $derived(ICON[type]);
	const shot = $derived(service.meta.screenshots?.find((x) => x.featured) ?? service.meta.screenshots?.[0]);
</script>

<span class="pic" class:small>
	{#if shot}<img src={previewSrc(service.id, shot.file, small ? 200 : 800)} alt="" loading="lazy" {@attach backdrop} />
	{:else}<Icon aria-hidden="true" />{#if !small}<span class="mono">{DEVICE_TYPE[type].label}</span>{/if}{/if}
</span>

<style>
	.pic {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 10px;
		width: 100%;
		aspect-ratio: 16 / 10;
		overflow: hidden;
		border-radius: 8px;
		box-shadow: 0 0 0 1px var(--line);
		background: var(--surface-2);
		color: var(--muted);
	}
	.pic.small {
		flex: none;
		width: 72px;
		height: 46px;
		border-radius: 5px;
	}
	img {
		width: 100%;
		height: 100%;
		object-fit: contain; /* the whole device, whatever the picture's shape */
	}
	.pic :global(svg) {
		width: 44px;
		height: 44px;
	}
	.small :global(svg) {
		width: 22px;
		height: 22px;
	}
	.mono {
		font-size: 0.66rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
	}
</style>
