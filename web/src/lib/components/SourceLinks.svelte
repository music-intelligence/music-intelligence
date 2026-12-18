<script lang="ts">
	// The page as data: a link to the JSON the page is built from, and to the
	// file in the repository that declares it, to read or edit (as a pull request).
	// Drawn like the top bar's own buttons: an icon and a word, no outline.
	import { editUrl, folderUrl, jsonUrl, type PageSource } from '#lib/source.ts';
	import JsonIcon from '~icons/iconoir/code-brackets';
	import EditIcon from '~icons/iconoir/edit-pencil';
	import GithubIcon from '~icons/iconoir/github';
	import HistoryIcon from '~icons/iconoir/clock-rotate-right';

	let { source, small = false }: { source: PageSource; small?: boolean } = $props();
</script>

<span class="src" class:small>
	{#if source.json}
		<a class="b" href={jsonUrl(source.json)} target="_blank" rel="noopener nofollow" title="This data as JSON, from the public API"><JsonIcon aria-hidden="true" />JSON</a>
	{/if}
	{#if source.entry}
		<a class="b" href="/history/{source.entry.kind}/{source.entry.id}" title="Every change to this entry: who, when, and from which source"><HistoryIcon aria-hidden="true" />History</a>
	{:else if source.file}
		<a class="b" href={editUrl(source.file)} target="_blank" rel="external noopener" title="Suggest a correction to {source.file} on GitHub"><EditIcon aria-hidden="true" />Edit on GitHub</a>
	{:else if source.folder}
		<a class="b" href={folderUrl(source.folder)} target="_blank" rel="external noopener" title="The files this page is built from, in {source.folder}"><GithubIcon aria-hidden="true" />Source on GitHub</a>
	{/if}
</span>

<style>
	.src {
		display: inline-flex;
		flex-wrap: wrap;
		gap: 2px;
	}
	.b {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		height: 34px;
		padding: 0 10px;
		border-radius: 9px;
		color: var(--ink-2);
		font-size: 0.86rem;
		font-weight: 500;
		text-decoration: none;
		white-space: nowrap;
	}
	.b :global(svg) {
		width: 17px;
		height: 17px;
		flex-shrink: 0;
	}
	.b:hover {
		background: var(--surface-2);
		color: var(--ink);
	}
	/* Inline, next to a row: the same words, a little quieter. */
	.small .b {
		height: 28px;
		padding: 0 8px;
		gap: 6px;
		font-size: 0.8rem;
		color: var(--muted);
	}
	.small .b :global(svg) {
		width: 15px;
		height: 15px;
	}
	.small .b:hover {
		color: var(--ink);
	}
</style>
