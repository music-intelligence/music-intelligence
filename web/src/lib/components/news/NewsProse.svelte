<script lang="ts">
	// A story's text as News sets it (Markdown rendered by lib/markdown.ts): the article page
	// and the editor's preview both use it. "drop": a drop capital on the first paragraph.
	let { html, drop = false, small = false }: { html: string; drop?: boolean; small?: boolean } = $props();
</script>

<div class="prose" class:drop class:small>{@html html}</div>

<style>
	.prose {
		font-size: 1.1rem;
		line-height: 1.72;
		color: var(--ink);
	}
	.prose.small {
		margin-top: 18px;
		font-size: 1.04rem;
		color: var(--ink-2);
	}
	.prose :global(p) {
		margin: 0 0 1.15em;
		text-wrap: pretty;
	}
	.prose.drop > :global(p:first-child::first-letter) {
		float: left;
		margin: 0.07em 0.1em 0 0;
		font-size: 4.1em;
		font-weight: 760;
		line-height: 0.8;
		letter-spacing: -0.03em;
		color: var(--tone);
	}
	.prose :global(h2) {
		margin: 1.9em 0 0.6em;
		padding-top: 14px;
		border-top: 1px solid var(--line);
		font-size: 1.55rem;
		line-height: 1.2;
		letter-spacing: -0.025em;
		scroll-margin-top: 80px;
	}
	.prose :global(h3) {
		margin: 1.6em 0 0.5em;
		font-size: 1.2rem;
		letter-spacing: -0.015em;
		scroll-margin-top: 80px;
	}
	.prose :global(a) {
		color: var(--signal-ink);
		text-decoration: underline;
		text-decoration-thickness: 1px;
		text-underline-offset: 3px;
	}
	.prose :global(blockquote) {
		margin: 1.8em 0;
		padding: 4px 0 4px 26px;
		border-left: 3px solid var(--tone);
	}
	.prose :global(blockquote p) {
		margin: 0 0 0.5em;
		font-size: 1.42rem;
		font-weight: 620;
		line-height: 1.34;
		letter-spacing: -0.02em;
		text-wrap: balance;
	}
	.prose :global(blockquote cite) {
		display: block;
		margin-top: 8px;
		font: normal 500 0.72rem/1.4 var(--font-mono);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.prose :global(ul),
	.prose :global(ol) {
		margin: 0 0 1.2em;
		padding-left: 1.3em;
	}
	.prose :global(li) {
		margin: 0.35em 0;
	}
	.prose :global(li::marker) {
		color: var(--tone);
	}
	.prose :global(hr) {
		width: 80px;
		margin: 2.2em 0;
		border: 0;
		border-top: 3px double var(--line-strong);
	}
	.prose :global(figure) {
		margin: 1.8em 0;
	}
	.prose :global(figure img) {
		display: block;
		width: 100%;
	}
	.prose :global(figcaption) {
		margin-top: 8px;
		font-size: 0.8rem;
		line-height: 1.5;
		color: var(--muted);
	}
	.prose :global(code) {
		padding: 1px 5px;
		border-radius: 4px;
		background: var(--surface-2);
		font: 0.86em var(--font-mono);
	}
	.prose :global(pre) {
		overflow-x: auto;
		margin: 1.4em 0;
		padding: 14px 16px;
		background: var(--surface-2);
		font-size: 0.86rem;
		line-height: 1.55;
	}
	.prose :global(pre code) {
		padding: 0;
		background: none;
	}
	@media (max-width: 640px) {
		.prose {
			font-size: 1.04rem;
		}
	}
</style>
