<script lang="ts">
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import type { SearchItem } from '#lib/search.ts';
	import { site } from './site.svelte.ts';
	// A chat message, drawn from its parsed tree (markdown.ts). Every piece of
	// the author's text reaches the page as a text node: there is no {@html}
	// here, by design, so nothing they write can become markup.
	import { parseBlocks, onlyEmoji, type Block, type Inline } from './markdown.ts';
	import Spoiler from './Spoiler.svelte';

	let { source, me = null }: { source: string; me?: string | null } = $props();
	const blocks = $derived(parseBlocks(source));
	const jumbo = $derived(onlyEmoji(source));
	let copied = $state<number | null>(null);

	async function copy(i: number, text: string) {
		await navigator.clipboard?.writeText(text);
		copied = i;
		setTimeout(() => (copied = copied === i ? null : copied), 1400);
	}
</script>

{#snippet siteChip(ref: { item: SearchItem | null; path: string })}
	{@const it = ref.item}
	<a class="site-chip" href={ref.path} title={it?.sub ? `${it.title} · ${it.sub}` : undefined}
		>{#if it && (it.kind === 'benchmark' || it.kind === 'task') && it.code}<span class="sc-code mono tone-{it.area}">{it.code}</span
			>{:else if it?.kind === 'judge'}<span class="sc-at">@</span
			>{:else if it}<MakerLogo logo={it.logo} name={it.title} size={16} />{/if}<span class="sc-t"
			>{it?.title ?? decodeURIComponent(ref.path.split('/').filter(Boolean).at(-1) ?? ref.path)}</span
		></a
	>
{/snippet}

{#snippet inline(nodes: Inline[])}
	{#each nodes as n, i (i)}
		{#if n.t === 'text'}{n.v}{:else if n.t === 'br'}<br />{:else if n.t === 'b'}<strong>{@render inline(n.c)}</strong>{:else if n.t === 'i'}<em
				>{@render inline(n.c)}</em
			>{:else if n.t === 'u'}<u>{@render inline(n.c)}</u>{:else if n.t === 's'}<s>{@render inline(n.c)}</s>{:else if n.t === 'code'}<code
				class="ic">{n.v}</code
			>{:else if n.t === 'spoiler'}<Spoiler>{@render inline(n.c)}</Spoiler>{:else if n.t === 'link'}{@const ref = n.bare ? site.resolve(n.href) : null}{#if ref}{@render siteChip(ref)}{:else}<a href={n.href} target="_blank" rel="noopener noreferrer nofollow ugc" title={n.bare ? undefined : n.href}
				>{@render inline(n.c)}</a
			>{/if}{:else if n.t === 'mention'}<a class="mention" class:me={me && n.name === me.toLowerCase()} href="/u/{encodeURIComponent(n.name)}"
				>@{n.name}</a
			>{:else if n.t === 'emoji'}<span class="emoji" title=":{n.name}:">{n.v}</span>{/if}
	{/each}
{/snippet}

{#snippet blocksOf(list: Block[])}
	{#each list as b, i (i)}
		{#if b.t === 'p'}<p>{@render inline(b.c)}</p>
		{:else if b.t === 'h'}<p class="h h{b.level}">{@render inline(b.c)}</p>
		{:else if b.t === 'sub'}<p class="sub">{@render inline(b.c)}</p>
		{:else if b.t === 'quote'}<blockquote>{@render blocksOf(b.c)}</blockquote>
		{:else if b.t === 'list'}
			{#if b.ordered}<ol start={b.start}>{#each b.items as it, j (j)}<li class:deeper={it.level}>{@render inline(it.c)}</li>{/each}</ol>
			{:else}<ul>{#each b.items as it, j (j)}<li class:deeper={it.level}>{@render inline(it.c)}</li>{/each}</ul>{/if}
		{:else if b.t === 'pre'}
			<div class="pre">
				<div class="pre-bar mono"><span>{b.lang || 'code'}</span><button type="button" onclick={() => copy(i, b.v)}>{copied === i ? 'Copied' : 'Copy'}</button></div>
				<pre><code>{b.v}</code></pre>
			</div>
		{/if}
	{/each}
{/snippet}

<div class="md" class:jumbo>{@render blocksOf(blocks)}</div>

<style>
	.md {
		overflow-wrap: anywhere;
		line-height: 1.5;
	}
	.md :global(p) {
		margin: 0;
	}
	.jumbo {
		font-size: 2.4rem;
		line-height: 1.2;
	}
	.h {
		font-weight: 700;
		letter-spacing: -0.01em;
		margin: 4px 0 2px !important;
	}
	.h1 {
		font-size: 1.4rem;
	}
	.h2 {
		font-size: 1.2rem;
	}
	.h3 {
		font-size: 1.05rem;
	}
	.sub {
		font-size: 0.78rem;
		color: var(--muted);
	}
	blockquote {
		margin: 2px 0;
		padding: 0 0 0 12px;
		border-left: 3px solid var(--line-strong);
		color: var(--ink-2);
	}
	ul,
	ol {
		margin: 2px 0;
		padding-left: 22px;
	}
	li.deeper {
		margin-left: 20px;
		list-style-type: circle;
	}
	.ic {
		padding: 1px 5px;
		border-radius: 4px;
		background: var(--surface-2);
		font-family: var(--font-mono);
		font-size: 0.86em;
	}
	.pre {
		margin: 6px 0;
		border: 1px solid var(--line);
		border-radius: 6px;
		background: var(--surface);
		max-width: 760px;
	}
	.pre-bar {
		display: flex;
		justify-content: space-between;
		padding: 4px 10px;
		border-bottom: 1px solid var(--line);
		font-size: 0.66rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.pre-bar button {
		border: 0;
		background: none;
		color: var(--muted);
		font: inherit;
		cursor: pointer;
		padding: 0;
	}
	.pre-bar button:hover {
		color: var(--ink);
	}
	pre {
		margin: 0;
		padding: 10px 12px;
		overflow-x: auto;
		font-family: var(--font-mono);
		font-size: 0.82rem;
		line-height: 1.55;
		white-space: pre;
	}
	a {
		color: var(--signal-ink);
		text-decoration: underline;
		text-decoration-color: color-mix(in srgb, var(--signal) 40%, transparent);
		text-underline-offset: 2px;
	}
	a:hover {
		text-decoration-color: currentColor;
	}
	.mention {
		padding: 0 3px;
		border-radius: 4px;
		background: color-mix(in srgb, var(--signal) 14%, transparent);
		text-decoration: none;
		font-weight: 500;
	}
	.mention.me {
		background: color-mix(in srgb, var(--signal) 30%, transparent);
		color: var(--ink);
	}
	.emoji {
		font-family: 'Apple Color Emoji', 'Segoe UI Emoji', 'Noto Color Emoji', sans-serif;
	}
	/* A link to one of the site's pages, as a chip: its logo (or benchmark code) and name. */
	.site-chip {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		max-width: 100%;
		padding: 0 7px 0 4px;
		border-radius: 6px;
		background: color-mix(in srgb, var(--signal) 12%, transparent);
		color: var(--signal-ink);
		font-weight: 550;
		/* One height for every chip, centred on the text line, whatever comes first in it (a logo or a code). */
		height: 1.5em;
		line-height: 1;
		text-decoration: none;
		vertical-align: middle;
		position: relative;
		top: -0.08em;
	}
	.site-chip:hover {
		background: color-mix(in srgb, var(--signal) 20%, transparent);
	}
	.sc-t {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.sc-code {
		display: inline-grid;
		place-items: center;
		width: 16px;
		font-size: 0.66rem;
		font-weight: 600;
		color: var(--c, var(--signal-ink));
	}
	.sc-at {
		opacity: 0.7;
	}
</style>
