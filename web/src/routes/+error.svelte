<script lang="ts">
	// Every error inside the site: the status large, a waveform that falls
	// silent, a plain sentence for what happened and where to go next.
	import { page } from '$app/state';
	import Seo from '#lib/components/Seo.svelte';

	type Kind = { title: string; text: string };
	const kinds: Record<number, Kind> = {
		400: { title: 'That request didn’t make sense', text: 'Something in the address or the form wasn’t what this page expects.' },
		401: { title: 'Sign in to see this', text: 'This page belongs to an account. Sign in, or join, and you’ll come straight back here.' },
		403: { title: 'Not open to this account', text: 'You’re signed in, but this page is for someone else, or for the Music Intelligence team.' },
		404: { title: 'Nothing plays here', text: 'This page doesn’t exist, or it moved. The link may be old, or the address mistyped.' },
		410: { title: 'This page is gone', text: 'It was here once and has been taken down on purpose.' },
		429: { title: 'A little too fast', text: 'Too many requests in a short time. Wait a few seconds and try again.' },
		503: { title: 'Music Intelligence is being updated', text: 'A new version is going live. It usually takes under a minute.' }
	};
	const status = $derived(page.status);
	const kind = $derived(kinds[status] ?? { title: 'Something went wrong', text: 'The page couldn’t be shown. It isn’t anything you did.' });
	// The server's own words, when they say more than the status does.
	const generic = /^(not found|internal error|error|forbidden|unauthorized|bad request)\.?$/i;
	const detail = $derived(page.error?.message && !generic.test(page.error.message.trim()) ? page.error.message : '');
	const server = $derived(status >= 500);
	const signin = $derived(status === 401);

	// Bars of a waveform that dies away into a flat line.
	const bars = Array.from({ length: 44 }, (_, i) => {
		const fade = Math.max(0, 1 - i / 30);
		const h = (0.25 + 0.75 * Math.abs(Math.sin(i * 1.7) * Math.cos(i * 0.45))) * fade;
		return Math.max(0.02, h);
	});
</script>

<Seo title={kind.title} noindex />

<div class="wrap err">
	<div class="art" aria-hidden="true">
		<span class="code mono">{status}</span>
		<svg class="wave" viewBox="0 0 440 60" preserveAspectRatio="none">
			{#each bars as h, i (i)}
				<rect x={i * 10} y={30 - h * 28} width="4" height={Math.max(1.5, h * 56)} rx="2" style:opacity={0.25 + h * 0.75} />
			{/each}
		</svg>
	</div>

	<p class="kicker mono"><span>Error {status}</span>{#if status === 404}<span class="dot" aria-hidden="true">·</span><span class="path">{page.url.pathname}</span>{/if}</p>
	<h1>{kind.title}</h1>
	<p class="text">{kind.text}</p>
	{#if detail}<p class="detail">{detail}</p>{/if}

	<div class="actions">
		{#if signin}
			<a class="btn btn-primary" href="/signin?next={encodeURIComponent(page.url.pathname + page.url.search)}">Sign in</a>
			<a class="btn" href="/signup?next={encodeURIComponent(page.url.pathname + page.url.search)}">Join</a>
		{:else if server || status === 429 || status === 503}
			<button class="btn btn-primary" onclick={() => location.reload()}>Try again</button>
			<a class="btn" href="/">Overview</a>
		{:else}
			<a class="btn btn-primary" href="/">Overview</a>
			<a class="btn" href="/battle">Judge a blind battle</a>
		{/if}
	</div>

	<ul class="more">
		<li><a href="/models">Models</a></li>
		<li><a href="/benchmarks/music-generation">Music generation ranking</a></li>
		<li><a href="/judges">Judges</a></li>
		<li><a href="/chat">Chat</a></li>
	</ul>
</div>

<style>
	.err {
		min-height: calc(100vh - 220px);
		display: grid;
		align-content: center;
		justify-items: start;
		max-width: 760px;
		padding-top: 48px;
		padding-bottom: 72px;
	}
	.art {
		position: relative;
		width: min(440px, 100%);
		margin-bottom: 28px;
	}
	.code {
		display: block;
		font-size: clamp(5rem, 16vw, 9rem);
		font-weight: 600;
		line-height: 0.9;
		letter-spacing: -0.06em;
		color: transparent;
		-webkit-text-stroke: 1.5px var(--line-strong);
	}
	.wave {
		display: block;
		width: 100%;
		height: 56px;
		margin-top: 14px;
		fill: var(--signal);
	}
	.kicker {
		margin: 0 0 12px;
		font-size: 0.72rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--signal-ink);
	}
	.dot {
		margin: 0 8px;
	}
	.path {
		text-transform: none;
		letter-spacing: 0;
		color: var(--muted);
		overflow-wrap: anywhere;
	}
	h1 {
		margin: 0;
		font-size: clamp(2rem, 5vw, 3.1rem);
		line-height: 1.05;
		letter-spacing: -0.02em;
	}
	.text {
		margin: 16px 0 0;
		max-width: 52ch;
		font-size: 1.05rem;
		line-height: 1.55;
		color: var(--ink-2);
	}
	.detail {
		margin: 12px 0 0;
		padding-left: 12px;
		border-left: 2px solid var(--line-strong);
		max-width: 60ch;
		font-size: 0.9rem;
		color: var(--muted);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 10px;
		margin-top: 30px;
	}
	.more {
		list-style: none;
		display: flex;
		flex-wrap: wrap;
		gap: 8px 24px;
		margin: 44px 0 0;
		padding: 18px 0 0;
		border-top: 1px solid var(--line);
		width: 100%;
		font-size: 0.9rem;
	}
	.more a {
		color: var(--muted);
		text-decoration: none;
	}
	.more a:hover {
		color: var(--ink);
	}
</style>
