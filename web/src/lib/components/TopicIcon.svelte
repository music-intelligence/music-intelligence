<script lang="ts">
	// A paper's topic as an icon on a tile in its colour. The words stand beside it, or in its tip.
	import type { Component } from 'svelte';
	import Generation from '~icons/iconoir/sparks';
	import Separation from '~icons/iconoir/git-fork';
	import Transcription from '~icons/iconoir/music-double-note';
	import Understanding from '~icons/iconoir/brain';
	import Evaluation from '~icons/iconoir/medal';
	import Detection from '~icons/iconoir/fingerprint';
	import Rights from '~icons/iconoir/copyright';
	import Tools from '~icons/iconoir/wrench';
	import type { PaperTopic } from '#lib/papers.ts';

	let { topic, size = 36 }: { topic: PaperTopic; size?: number } = $props();
	const LOOK: Record<PaperTopic, [Component, string]> = {
		generation: [Generation, 'create'],
		separation: [Separation, 'manipulate'],
		transcription: [Transcription, 'understand'],
		understanding: [Understanding, 'understand'],
		evaluation: [Evaluation, 'interact'],
		detection: [Detection, 'interact'],
		rights: [Rights, 'create'],
		tools: [Tools, 'manipulate']
	};
	const Icon = $derived(LOOK[topic][0]);
</script>

<span class="topic" style:--s="{size}px" style:--c="var(--{LOOK[topic][1]})" aria-hidden="true"><Icon /></span>

<style>
	.topic {
		display: inline-grid;
		place-items: center;
		flex: none;
		width: var(--s);
		height: var(--s);
		border-radius: calc(var(--s) * 0.26);
		background: color-mix(in srgb, var(--c) 15%, transparent);
		color: var(--c);
	}
	.topic :global(svg) {
		width: 56%;
		height: 56%;
	}
</style>
