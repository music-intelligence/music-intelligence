<script lang="ts">
	import Seo, { SITE_NAME } from '#lib/components/Seo.svelte';
	import SectionBar from '#lib/components/SectionBar.svelte';
	import DownloadIcon from '~icons/iconoir/download';
	import CopyIcon from '~icons/iconoir/copy';
	import banners from '../../../brand/banners.json';
	import palette from '../../../brand/palette.json';

	const themes = ['light', 'dark'] as const;
	const logos = [
		{ id: 'horizontal', title: 'Horizontal logos', width: 2048, height: 512, prefix: 'horizontal-' },
		{ id: 'square', title: 'Square logos', width: 1024, height: 1024, prefix: '' }
	];
	const sections: [string, string][] = [
		...logos.map(({ id, title }): [string, string] => [id, title]),
		['banners', 'Social banners'],
		['colors', 'Colors'],
		['typography', 'Typography'],
		['name', 'Name & description']
	];
	const colors = [
		['ink', 'Ink'],
		['signal', 'Signal blue'],
		['background', 'Background']
	] as const;
	const description = 'Music Intelligence is an independent benchmark for music AI. Listeners compare tracks without seeing model names, and their votes shape public rankings.';

	let feedback = $state<{ value: string; message: string }>();
	let timer: ReturnType<typeof setTimeout>;
	async function copy(value: string) {
		try {
			await navigator.clipboard.writeText(value);
			feedback = { value, message: 'Copied' };
		} catch {
			feedback = { value, message: 'Copy failed' };
		}
		clearTimeout(timer);
		timer = setTimeout(() => (feedback = undefined), 2000);
	}
</script>

<Seo title="Brand" description="Download Music Intelligence logos and social banners for X and Discord, copy brand colors and find our typefaces and short description." />

{#snippet copyButton(value: string, label: string)}
	<button type="button" class="btn btn-ghost btn-sm" aria-label="Copy {label}" title="Copy {label}" onclick={() => copy(value)}>
		<span aria-live="polite">{feedback?.value === value ? feedback.message : ''}</span>
		<CopyIcon aria-hidden="true" />
	</button>
{/snippet}

<div class="wrap d-page">
	<header class="intro">
		<div>
			<h1>Brand</h1>
			<p class="d-desc">Use the full Music Intelligence logo in headers and credits. The Legato symbol fits avatars and other small spaces.</p>
		</div>
		<a class="btn btn-primary" href="/branding/music-intelligence-logos.zip" download>
			<DownloadIcon aria-hidden="true" /> Download all logos (ZIP)
		</a>
	</header>

	<SectionBar {sections} />

	{#each logos as logo, index}
		<section class="d-sec" id={logo.id}>
			<header class="d-head">
				<p class="n">0{index + 1}</p>
				<h2>{logo.title}</h2>
				<p class="aside">SVG &nbsp;·&nbsp; PNG at {logo.width} × {logo.height} px</p>
			</header>
			<div class="themes">
				{#each themes as theme}
					<div>
						<h3>For {theme} pages</h3>
						<div class="logos" class:horizontal={logo.id === 'horizontal'}>
							{#each ['solid', 'transparent'] as surface}
								{@const src = `/branding/music-intelligence-${logo.prefix}${theme}-${surface}`}
								<figure>
									<img
										src="{src}.svg"
										alt="Music Intelligence {logo.id} logo for {theme} pages with a {surface} background"
										width={logo.width}
										height={logo.height}
										class:transparent={surface === 'transparent'}
										style:background-color={palette[theme].background}
										style:color={palette[theme].ink}
									/>
									<figcaption>
										{surface === 'solid' ? 'Solid' : 'Transparent'}
										<div class="formats">
											{#each ['SVG', 'PNG'] as format}
												<a class="d-link" href="{src}.{format.toLowerCase()}" download aria-label="Download {surface} {logo.id} {format} for {theme} pages">
													<DownloadIcon aria-hidden="true" />{format}
												</a>
											{/each}
										</div>
									</figcaption>
								</figure>
							{/each}
						</div>
					</div>
				{/each}
			</div>
		</section>
	{/each}

	<section class="d-sec" id="banners">
		<header class="d-head">
			<p class="n">03</p>
			<h2>Social banners</h2>
			<p class="aside">PNG</p>
		</header>
		<p class="d-note lead">Profile banners leave room for your avatar. The server banner leaves the title to Discord.</p>
		{#each banners as banner}
			<div class="banner">
				<h3>{banner.title} <span class="mono">{banner.width} × {banner.height} px</span></h3>
				<div class="themes">
					{#each themes as theme}
						{@const src = `/branding/music-intelligence-${banner.id}-${theme}.png`}
						<figure>
							<img src={src} width={banner.width} height={banner.height} loading="lazy"
								alt="{banner.title} banner with a blue waveform on a {theme} background" />
							<figcaption>
								{theme === 'light' ? 'Light' : 'Dark'}
								<a class="d-link" href={src} download aria-label="Download {theme} {banner.title} PNG">
									<DownloadIcon aria-hidden="true" />PNG
								</a>
							</figcaption>
						</figure>
					{/each}
				</div>
			</div>
		{/each}
	</section>

	<section class="d-sec" id="colors">
		<header class="d-head">
			<p class="n">04</p>
			<h2>Colors</h2>
		</header>
		<div class="themes">
			{#each themes as theme}
				<div>
					<h3>For {theme} pages</h3>
					<dl>
						{#each colors as [key, name]}
							{@const hex = palette[theme][key]}
							<div>
								<dt><span style:background={hex}></span>{name}</dt>
								<dd><code class="mono">{hex}</code>{@render copyButton(hex, hex)}</dd>
							</div>
						{/each}
					</dl>
				</div>
			{/each}
		</div>
	</section>

	<section class="d-sec" id="typography">
		<header class="d-head">
			<p class="n">05</p>
			<h2>Typography</h2>
		</header>
		<div class="themes">
			<div>
				<h3 class="sample">Inter Tight</h3>
				<p>The logo pairs the symbol with Inter Tight Bold. Headings and body text use the same family.</p>
			</div>
			<div>
				<h3 class="sample mono">JetBrains Mono</h3>
				<p>We use JetBrains Mono for section numbers, benchmark codes and short labels.</p>
			</div>
		</div>
	</section>

	<section class="d-sec" id="name">
		<header class="d-head">
			<p class="n">06</p>
			<h2>Name &amp; description</h2>
		</header>
		<div class="copy">
			<h3>{SITE_NAME}</h3>
			{@render copyButton(SITE_NAME, 'name')}
		</div>
		<div class="copy">
			<p>{description}</p>
			{@render copyButton(description, 'description')}
		</div>
	</section>
</div>

<style>
	.intro, dl > div, figcaption, .copy {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
	}
	.intro, figcaption, dl > div {
		flex-wrap: wrap;
	}
	h1 {
		margin: 0;
		font-size: clamp(2.6rem, 5.4vw, 4.2rem);
	}
	.d-desc {
		max-width: 52ch;
	}
	.d-sec {
		margin-top: 44px;
	}
	.themes, .logos {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: clamp(24px, 4vw, 56px);
	}
	.logos {
		gap: 16px;
	}
	.horizontal {
		grid-template-columns: 1fr;
	}
	h3 {
		margin-bottom: 14px;
	}
	.banner + .banner {
		margin-top: 24px;
	}
	.banner h3 span {
		margin-left: 8px;
		color: var(--muted);
		font-weight: 400;
		white-space: nowrap;
	}
	figure, dl, dd, .copy h3, .copy p {
		margin: 0;
	}
	img {
		display: block;
		width: 100%;
		height: auto;
		outline: 1px solid var(--line);
		outline-offset: -1px;
	}
	.transparent {
		--check: color-mix(in srgb, currentColor 7%, transparent);
		background-image: conic-gradient(var(--check) 25%, transparent 0 50%, var(--check) 0 75%, transparent 0);
		background-size: 24px 24px;
	}
	figcaption {
		margin-top: 6px;
		font-weight: 550;
		row-gap: 0;
	}
	.logos:not(.horizontal) figcaption {
		display: block;
		margin-top: 10px;
	}
	.formats, figcaption a, dt, dd {
		display: flex;
		align-items: center;
		gap: 14px;
	}
	figcaption a {
		gap: 5px;
		min-height: 36px;
		font-size: 0.88rem;
	}
	dl > div, .copy {
		padding: 8px 0;
		color: var(--ink-2);
	}
	dl > div + div, .copy + .copy {
		border-top: 1px solid var(--line);
	}
	dt span {
		width: 26px;
		height: 26px;
		border: 1px solid var(--line);
	}
	dd {
		gap: 4px;
	}
	code {
		user-select: all;
	}
	button {
		position: relative;
		padding: 9px;
		color: var(--signal-ink);
		white-space: nowrap;
	}
	button span {
		position: absolute;
		right: 0;
		bottom: 100%;
		padding: 6px 9px;
		border-radius: 6px;
		color: var(--bg);
		background: var(--ink);
		pointer-events: none;
	}
	button span:empty {
		display: none;
	}
	.sample {
		font-size: clamp(1.7rem, 3.2vw, 2.8rem);
		letter-spacing: -0.02em;
		font-weight: 700;
	}
	.sample.mono {
		font-weight: 500;
		letter-spacing: -0.05em;
	}
	.sample + p, .copy p {
		color: var(--ink-2);
		max-width: 65ch;
	}
	@media (max-width: 1040px) {
		.themes {
			grid-template-columns: 1fr;
		}
	}
</style>
