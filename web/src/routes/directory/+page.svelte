<script lang="ts">
	import Seo from '#lib/components/Seo.svelte';
	import { dirsListed, hidden } from '#lib/components/DirectoryHead.svelte';
	import Arrow from '~icons/iconoir/arrow-right';
	import Compare from '~icons/iconoir/git-compare';
	import Speed from '~icons/iconoir/dashboard-speed';
	import History from '~icons/iconoir/clock-rotate-right';
	import Elsewhere from '~icons/iconoir/open-book';

	let { data } = $props();
	const dirs = $derived(dirsListed(data.counts));

	const descriptions = {
		models: 'Explore models and libraries for making, editing and understanding music. Check capabilities, licences and benchmark results.',
		makers: 'Meet the companies, research labs and communities behind the models. See what each has released and how it performs.',
		services: 'Find websites and APIs that offer a model online. Compare prices and see when we last checked each offer.',
		apps: 'Browse studios, plugins and tools you can install. See which models run on your machine and which use the cloud.',
		hardware: 'See the synths, samplers and pedals with trained models in them. Check what the AI does and whether it runs on the device.',
		datasets: 'See what models are trained and tested on. Check where the music comes from, the licence and which models say they used it.',
		papers: 'Read what research on music AI found, in plain words. See the models and makers each paper is about.'
	};

	const tools = [
		{ href: '/compare', title: 'Compare models', icon: Compare, text: 'See up to four models side by side.' },
		{ href: '/inference', title: 'Inference speed', icon: Speed, text: 'Check run times, hardware and memory use.' },
		{ href: '/history', title: 'Directory changes', icon: History, text: 'Trace additions and edits back to their sources.' },
		{ href: '/benchmarks/elsewhere', title: 'Benchmarks elsewhere', icon: Elsewhere, text: 'Other people’s music AI benchmarks and how each scores.' }
	];
</script>

<Seo
	title="Music AI directory"
	description="Explore music AI models, the people who make them, the services that offer them online and the apps you can install. Compare features, prices and performance."
/>

<div class="wrap page">
	<p class="eyebrow">Music AI</p>
	<h1>Directory</h1>
	<p class="lede">Find a model for your project, see who built it and choose where to run it.</p>

	<section>
		<h2>Browse</h2>
		{#each dirs as dir (dir.id)}
			<a href={dir.href} class="row {dir.id}">
				<span class="art" aria-hidden="true"></span>
				<div>
					<h3>{dir.label}{#if hidden(dir.id)}<span class="admin-tag">Admins only</span>{/if}</h3>
					<p>{descriptions[dir.id]}</p>
				</div>
				{#if data.counts}<span class="count mono">{(data.counts[dir.id] ?? 0).toLocaleString('en')}</span>{/if}
				<Arrow aria-hidden="true" />
			</a>
		{/each}
	</section>

	<section class="tools">
		<h2>Tools &amp; history</h2>
		<div>
			{#each tools as tool (tool.href)}
				<a href={tool.href}>
					<tool.icon aria-hidden="true" />
					<h3>{tool.title}</h3>
					<p>{tool.text}</p>
				</a>
			{/each}
		</div>
	</section>
</div>

<style>
	.page {
		padding-block: 48px 32px;
		container-type: inline-size;
	}
	section {
		margin-top: 40px;
		border-top: 2px solid var(--signal);
	}
	h2 {
		margin: 12px 0 6px;
		font: 600 0.72rem/1.5 var(--font-mono);
		text-transform: uppercase;
		letter-spacing: 0.1em;
		color: var(--signal-ink);
	}
	a {
		display: grid;
		align-items: center;
		text-decoration: none;
	}
	h3 {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 2px 10px;
		margin: 0;
		font-size: 1.17rem;
	}
	/* No taller than the title, so every row's text starts at the same height. */
	.admin-tag {
		margin-block: -2px;
	}
	a p {
		max-width: 64ch;
		margin: 4px 0 0;
		color: var(--ink-2);
		font-size: 0.92rem;
		text-wrap: pretty;
	}
	.row {
		grid-template-columns: auto 1fr auto auto;
		gap: 8px clamp(14px, 3cqw, 36px);
		padding-block: 16px;
	}
	.row + .row {
		border-top: 1px solid var(--line);
	}
	/* Models, Makers, Services and Apps share a 2×2 sprite. */
	.art {
		width: clamp(110px, 13cqw, 148px);
		aspect-ratio: 3 / 2;
		background: url('/illustrations/directory.webp') no-repeat;
		background-size: 200% 200%;
		transition: transform 0.22s var(--ease-out);
	}
	/* Each row's colour is its illustration's; the amber tag alone says who sees it. */
	.models { --c: var(--create); }
	.makers { --c: var(--manipulate); }
	.services { --c: var(--understand); }
	.apps { --c: var(--interact); }
	.makers .art { background-position: right top; }
	.services .art { background-position: left bottom; }
	.apps .art { background-position: right bottom; }
	.hardware { --c: light-dark(#8f6200, #f3b52f); }
	.hardware .art { background: url('/illustrations/hardware.webp') center / contain no-repeat; }
	.datasets { --c: var(--manipulate); }
	.papers { --c: light-dark(#cf1250, #ff5a8c); }
	.datasets .art { background: url('/illustrations/directory/datasets.svg') center / contain no-repeat; }
	.papers .art { background: url('/illustrations/directory/papers.webp') center / contain no-repeat; }
	.count {
		color: var(--c);
		font-size: 1.1rem;
		font-variant-numeric: tabular-nums;
	}
	a :global(svg) {
		width: 22px;
		height: 22px;
		color: var(--muted);
	}
	a:is(:hover, :focus-visible) h3,
	a:is(:hover, :focus-visible) :global(svg) {
		color: var(--c, var(--signal-ink));
	}
	a:is(:hover, :focus-visible) .art {
		transform: rotate(-4deg) scale(1.05);
	}
	.tools > div {
		display: grid;
		grid-template-columns: repeat(2, 1fr);
		gap: 24px;
		padding-top: 14px;
	}
	.tools a {
		grid-template-columns: auto 1fr;
		column-gap: 12px;
		align-content: start;
	}
	.tools p {
		grid-column: 2;
	}
	@container (max-width: 720px) {
		.tools > div { grid-template-columns: 1fr; }
	}
	@container (max-width: 540px) {
		.row { grid-template-columns: 1fr auto auto; }
		.art { width: 96px; }
		.row div { grid-row: 2; grid-column: 1 / -1; }
	}
</style>
