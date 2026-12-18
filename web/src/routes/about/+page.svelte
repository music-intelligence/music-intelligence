<script lang="ts">
	import '@fontsource/instrument-serif/latin-400-italic.css';
	import { PUBLIC_SPEC_URL } from '$app/env/public';
	import Seo, { DISCORD_URL, GITHUB_URL } from '#lib/components/Seo.svelte';
	import Logo from '#lib/components/Logo.svelte';
	import Headphones from '~icons/iconoir/headset';
	import Arrow from '~icons/iconoir/arrow-up-right';
	import Down from '~icons/iconoir/arrow-down';

	const tracks = [
		{
			href: '/battle', title: 'Blind battles',
			text: 'Hear two takes on the same brief at matched loudness. Pick your favourite, then find out who made each track.'
		},
		{
			href: '/benchmarks', title: 'Public rankings',
			text: 'See how systems perform on different tasks, from making a song to isolating its vocals. Each rating shows how much uncertainty remains.'
		},
		{
			href: '/directory', title: 'Directory',
			text: 'Compare music AI models, meet their makers and find out how to use them through online providers or apps you can install.'
		},
		{
			href: '/data', title: 'Open data',
			text: 'Explore the votes behind each experiment and download the numbers for your own research. We keep human and AI judges’ votes separate.'
		},
		{
			href: '/news', title: 'News',
			text: 'Follow new releases, research and the debates over how music AI gets made. Join the discussion with other listeners.'
		}
	];
</script>

<Seo
	title="Our mission"
	description="Why human listeners are at the heart of Music Intelligence, how blind listening shapes our music AI rankings and what we’re building next."
	image="/about/share.jpg"
	imageAlt="Music Intelligence. It starts with listening."
/>

<article>
	<header class="hero">
		<img src="/about/listening.webp" width="1774" height="887" fetchpriority="high" alt="" />
		<div class="inner">
			<p class="label">
				<span class="meter" aria-hidden="true">
					{#each [6, 14, 22, 10, 17, 7] as h, i}
						<i style:height="{h}px" style:animation-delay="{-i * 170}ms"></i>
					{/each}
				</span>
				About Music Intelligence
			</p>
			<h1>It starts with<br /> <em>listening.</em></h1>
			<p class="intro">We’re an independent community of listeners, musicians and researchers building a public benchmark for music AI.</p>
			<div class="actions">
				<a class="cta" href="/battle"><Headphones aria-hidden="true" /> Try a blind battle</a>
				<a class="link" href="#mission">Our mission <Down aria-hidden="true" /></a>
			</div>
		</div>
	</header>

	<section class="inner mission" id="mission">
		<p class="label"><span>01</span> Our mission</p>
		<div>
			<h2>Did it hit the notes? <em>Did it move you?</em></h2>
			<p>We can measure pitch, timing and distortion. We can tell you exactly how far a voice falls behind the beat. But was that a mistake, or the hesitation that made you believe the lyric?</p>
			<p>Music is art. What sounds rough to one listener might be the very thing that moves another. To understand how well a model makes music, we need to hear from people with different tastes, backgrounds and musical traditions.</p>
			<p>That’s why we pair technical tests with blind listening. We give different systems the same brief, keep every take and hide the names until you vote. Our rankings show what listeners preferred across many comparisons and how much uncertainty remains.</p>
			<p>Our <a href={PUBLIC_SPEC_URL + '/introduction'} rel="external">methods</a>, <a href={GITHUB_URL} rel="external noopener">code</a> and results are public. Model makers can help cover the cost of testing. They can’t buy a higher spot or pull a result they dislike.</p>
			<a class="link" href={PUBLIC_SPEC_URL + '/governance'} rel="external">How we stay independent <Arrow aria-hidden="true" /></a>
		</div>
	</section>

	<section class="today">
		<div class="inner">
			<div class="sleeve">
				<p class="label"><span>02</span> Today</p>
				<h2>Explore the project</h2>
				<div class="record" aria-hidden="true">
					<div class="sticker">
						<svg viewBox="0 0 120 120">
							<defs>
								<path id="rim" d="M60 60m-47 0a47 47 0 1 1 94 0a47 47 0 1 1-94 0" />
							</defs>
							<text><textPath href="#rim" textLength="295">MUSIC INTELLIGENCE • BLIND LISTENING • </textPath></text>
						</svg>
						<Logo />
						<span>MI – 0</span>
					</div>
				</div>
			</div>
			<ol>
				{#each tracks as track, i (track.href)}
					<li>
						<a href={track.href}>
							<span class="index mono">0{i + 1}</span>
							<div><h3>{track.title}</h3><p>{track.text}</p></div>
							<Arrow aria-hidden="true" />
						</a>
					</li>
				{/each}
			</ol>
		</div>
	</section>

	<section class="future">
		<header>
			<img src="/about/horizon.webp" width="1942" height="809" loading="lazy" alt="" />
			<div class="inner">
				<p class="label"><span>03</span> Our vision</p>
				<h2>Beyond <em>the song.</em></h2>
			</div>
		</header>
		<div class="inner next">
			<div>
				<h3>Playing together</h3>
				<p>Can an AI accompanist follow a pianist who slows down for the last verse? We want to test how well systems listen and respond to musicians in real time.</p>
			</div>
			<div>
				<h3>Your own listening lab</h3>
				<p>We’d like you to bring your own brief, choose the models and run a blind comparison. Your experiments would stay separate from the public benchmark.</p>
			</div>
			<div>
				<h3>A map of your taste</h3>
				<p>The crowd’s favourite might sit halfway down your list. We want to show you which systems you keep coming back to across genres, based on your own votes.</p>
			</div>
			<a class="link" rel="external" href={PUBLIC_SPEC_URL + '/roadmap'}>Read the roadmap <Arrow aria-hidden="true" /></a>
		</div>
	</section>

	<section class="inner join">
		<Logo />
		<h2>What do <em>you</em> hear?</h2>
		<p>Join the listening panel, suggest a test or help build the tools.</p>
		<div class="actions">
			<a class="cta" href="/battle"><Headphones aria-hidden="true" /> Try a blind battle</a>
			<a class="link" href="/ideas">Share an idea <Arrow aria-hidden="true" /></a>
			<a class="link" href={GITHUB_URL} rel="external noopener">GitHub <Arrow aria-hidden="true" /></a>
			<a class="link" href={DISCORD_URL} rel="external noopener">Discord <Arrow aria-hidden="true" /></a>
		</div>
	</section>
</article>

<style>
	article {
		container-type: inline-size;
	}
	.inner {
		width: min(86%, 1120px);
		margin-inline: auto;
	}
	section {
		scroll-margin-top: 60px;
	}
	p {
		font-size: clamp(1rem, 1.65cqw, 1.18rem);
		color: var(--ink-2);
		line-height: 1.6;
		text-wrap: pretty;
	}
	.label {
		display: flex;
		align-items: center;
		gap: 14px;
		font: 500 0.72rem/1.5 var(--font-mono);
		text-transform: uppercase;
		letter-spacing: 0.14em;
		margin: 0 0 24px;
		color: inherit;
	}
	.label span {
		color: var(--signal);
	}
	.label span:not(.meter)::after {
		content: '';
		display: inline-block;
		vertical-align: middle;
		width: 32px;
		height: 1px;
		margin-left: 14px;
		background: currentColor;
	}
	h1, h2, h3 {
		margin: 0;
		font-weight: 600;
	}
	h2 {
		font-size: clamp(2.2rem, 4.65cqw, 3.9rem);
		letter-spacing: -0.05em;
		line-height: 1.08;
		text-wrap: balance;
	}
	h3 {
		font-size: clamp(1.35rem, 2.2cqw, 1.75rem);
		letter-spacing: -0.035em;
		margin-bottom: 10px;
	}
	em {
		font: italic 400 1.12em/0.93 'Instrument Serif', serif;
		letter-spacing: -0.025em;
	}
	header {
		position: relative;
		isolation: isolate;
		display: grid;
		align-items: center;
		background: #060910;
		color: white;
	}
	header img {
		position: absolute;
		z-index: -2;
		inset: 0;
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.hero {
		min-height: clamp(540px, 56cqw, 820px);
		padding-block: 7cqw;
	}
	.hero img {
		object-position: 43% 35%;
	}
	.hero .label {
		color: #c3d6ff;
	}
	.meter {
		display: inline-flex;
		align-items: center;
		gap: 3px;
	}
	.meter i {
		width: 2px;
		background: #79a8ff;
		border-radius: 2px;
		animation: beat 0.95s ease-in-out 4 alternate;
	}
	@keyframes beat {
		0%, 100% { transform: scaleY(1); }
		40% { transform: scaleY(0.35); }
		75% { transform: scaleY(1.18); }
	}
	h1 {
		font-size: min(7.85cqw, 6.7rem);
		line-height: 0.98;
		letter-spacing: -0.064em;
	}
	h1 em {
		color: #96bcff;
		font-size: 1.28em;
	}
	.intro {
		color: #e0e5f1;
		font-size: clamp(1.05rem, 1.87cqw, 1.38rem);
		line-height: 1.48;
		max-width: min(40cqw, 28rem);
		margin: 28px 0 32px;
	}
	.actions, .link, .cta {
		display: flex;
		align-items: center;
		gap: 9px;
	}
	.actions {
		flex-wrap: wrap;
		gap: 18px 26px;
	}
	.link, .cta {
		width: fit-content;
		font-size: 0.98rem;
		font-weight: 550;
		text-decoration: none;
		transition: color 0.2s, background 0.2s;
	}
	.link :global(svg), .cta :global(svg) {
		width: 19px;
		height: 19px;
		transition: transform 0.2s;
	}
	.link:hover {
		color: var(--signal);
	}
	.link:hover :global(svg) {
		transform: translate(2px, -2px);
	}
	.hero .link:hover {
		color: #96bcff;
	}
	.hero .link:hover :global(svg) {
		transform: translateY(3px);
	}
	.cta {
		padding: 13px 22px;
		background: var(--ink);
		color: var(--bg);
		border-radius: 99px;
	}
	.hero .cta {
		background: white;
		color: #0c111c;
	}
	.cta:hover {
		background: #abcaff;
		color: #0c111c;
	}
	.mission, .today .inner, .next, .join {
		padding-top: clamp(64px, 8cqw, 124px);
	}
	.mission, .today .inner, .next {
		display: grid;
		align-items: start;
		grid-template-columns: 1fr 2.35fr;
		gap: 4cqw;
		padding-bottom: clamp(64px, 8cqw, 124px);
	}
	.mission .label {
		margin-top: 10px;
	}
	.mission h2 {
		margin-bottom: 32px;
	}
	.mission em, .join em {
		color: var(--signal);
	}
	.mission .link {
		margin-top: 28px;
	}
	.today {
		background: var(--chrome);
		border-top: 1px solid var(--line);
	}
	.today .inner {
		align-items: center;
		grid-template-columns: 0.9fr 1.1fr;
		gap: 7cqw;
	}
	.sleeve h2 {
		font-size: clamp(2rem, 3.9cqw, 3.15rem);
	}
	.record {
		position: relative;
		width: 91%;
		margin: 36px 0 0;
		aspect-ratio: 1;
		border-radius: 50%;
		background:
			conic-gradient(from 25deg, transparent, #b1c9ff36 13%, transparent 25% 48%, #c4d6ff3d 62%, transparent 75%),
			repeating-radial-gradient(circle, #07080c 0 1px, #1d2027 1.5px 2px, #090a0d 2.5px 3px);
		border: 5px solid #08090d;
		box-shadow: 0 16px 30px -14px #0008, 0 0 0 1px #505463;
	}
	.record::before {
		content: '';
		position: absolute;
		inset: 12%;
		border-radius: 50%;
		box-shadow: 0 0 0 3px #0009;
		border: 1px solid #fff2;
	}
	.sticker {
		--signal: white;
		position: absolute;
		inset: 30%;
		border-radius: 50%;
		background: var(--vinyl, #235ceb);
		transform: rotate(var(--turn, 0deg));
		color: white;
		box-shadow: 0 0 0 7px #08080b, 0 0 0 8px #fff2;
		transition: transform 0.85s cubic-bezier(0.22, 1, 0.36, 1), background 0.35s;
	}
	.sticker::after {
		content: '';
		position: absolute;
		inset: 47%;
		border-radius: 50%;
		background: #08090c;
	}
	.sticker > svg {
		display: block;
		font: 600 8px var(--font-mono);
		letter-spacing: 2px;
		fill: currentColor;
	}
	.sticker :global(.logo), .sticker span {
		position: absolute;
		top: 17%;
		left: 50%;
		transform: translateX(-50%);
		width: 27%;
		height: auto;
	}
	.sticker span {
		top: 62%;
		width: auto;
		font: 600 min(1.05cqw, 14px) var(--font-mono);
		white-space: nowrap;
	}
	.sticker span::after { content: var(--track, '1'); }
	.today:has(li:nth-child(1) a:is(:hover, :focus-visible)) { --turn: 60deg; }
	.today:has(li:nth-child(2) a:is(:hover, :focus-visible)) { --turn: 120deg; --vinyl: #7242c9; --track: '2'; }
	.today:has(li:nth-child(3) a:is(:hover, :focus-visible)) { --turn: 180deg; --vinyl: #bb4219; --track: '3'; }
	.today:has(li:nth-child(4) a:is(:hover, :focus-visible)) { --turn: 240deg; --vinyl: #00766d; --track: '4'; }
	.today:has(li:nth-child(5) a:is(:hover, :focus-visible)) { --turn: 300deg; --vinyl: #b62d59; --track: '5'; }
	ol {
		list-style: none;
		padding: 0;
		margin: 0;
		border-bottom: 1px solid var(--line-strong);
	}
	li a {
		display: grid;
		grid-template-columns: auto 1fr auto;
		gap: 1.65cqw;
		align-items: baseline;
		border-top: 1px solid var(--line-strong);
		padding: 22px 0;
		text-decoration: none;
	}
	.index {
		color: var(--muted);
	}
	li p, .next p {
		margin: 0;
		font-size: clamp(1rem, 1.5cqw, 1.1rem);
	}
	li :global(svg) {
		width: 24px;
		height: 24px;
		align-self: start;
		transition: transform 0.24s;
	}
	li a:is(:hover, :focus-visible) {
		color: var(--signal);
	}
	li a:hover :global(svg) {
		transform: translate(3px, -3px);
	}
	.future header {
		min-height: clamp(330px, 38cqw, 620px);
		align-items: end;
		padding-bottom: 5cqw;
	}
	.future header::before {
		content: '';
		position: absolute;
		inset: 0;
		z-index: -1;
		background: linear-gradient(0deg, #000922b8, transparent 70%);
	}
	.future .label span {
		color: #ffceaa;
	}
	.future h2, .join h2 {
		font-size: clamp(3rem, 7cqw, 6rem);
	}
	.next {
		grid-template-columns: repeat(3, 1fr);
		border-bottom: 1px solid var(--line);
		padding-top: 5cqw;
		padding-bottom: 5cqw;
	}
	.join {
		text-align: center;
	}
	.join :global(.logo) {
		width: 52px;
		height: 52px;
		margin-bottom: 16px;
	}
	.join p {
		margin: 20px 0 30px;
	}
	.join .actions {
		justify-content: center;
	}
	@container (max-width: 820px) {
		.inner { width: 90%; }
		.hero img { object-position: 41% 50%; }
		h1 { font-size: 8.6cqw; }
		.intro { max-width: 44cqw; }
		.mission { grid-template-columns: 1fr; gap: 0; }
		.mission .label { margin-top: 0; }
		.today .inner { grid-template-columns: 0.72fr 1.28fr; gap: 5cqw; }
		.record { width: 100%; }
		.next { grid-template-columns: 1fr; gap: 30px; padding-block: 52px; }
	}
	@container (max-width: 660px) {
		.inner { width: calc(100% - 44px); }
		.hero { align-items: end; padding: 56cqw 0 42px; }
		.hero img { height: 83cqw; object-position: 86% 30%; }
		.hero::before {
			content: '';
			z-index: -1;
			position: absolute;
			inset: 0 0 auto;
			height: 83cqw;
			background: linear-gradient(0deg, #060910 1%, #060910aa 30%, transparent 60%);
		}
		h1 { font-size: 14cqw; }
		.label { font-size: 0.65rem; margin-bottom: 18px; }
		.intro { max-width: 26rem; margin: 22px 0 24px; }
		.actions { gap: 20px; }
		.cta { padding: 12px 16px; }
		.link, .cta { font-size: 0.92rem; }
		.today .inner { grid-template-columns: 1fr; gap: 36px; }
		.record { width: 64%; max-width: 280px; margin-inline: auto; }
		.sticker span { font-size: 1.8cqw; }
		li a { gap: 12px; }
		.future header { padding-bottom: 36px; }
		.future img { object-position: 77% center; }
		.join .actions { display: grid; grid-template-columns: repeat(3, auto); justify-items: center; }
		.join .cta { grid-column: 1 / -1; }
	}
	@container (max-width: 380px) {
		.actions { gap: 14px; }
		.hero .cta { padding-inline: 12px; }
		.actions .link { gap: 4px; }
		.join .link :global(svg) { display: none; }
	}
</style>
