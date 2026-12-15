<script lang="ts">
	// The page as data: a link to the JSON the page is built from, and to the
	// file in the repository that declares it, to read or edit (as a pull request).
	import { editUrl, folderUrl, jsonUrl, type PageSource } from '#lib/source.ts';

	let { source, small = false }: { source: PageSource; small?: boolean } = $props();
</script>

<span class="src" class:small>
	{#if source.json}
		<a class="b" href={jsonUrl(source.json)} target="_blank" rel="noopener nofollow" title="This data as JSON, from the public API"><span class="mono" aria-hidden="true">{'{ }'}</span> JSON</a>
	{/if}
	{#if source.file}
		<a class="b" href={editUrl(source.file)} target="_blank" rel="external noopener" title="Suggest a correction to {source.file} on GitHub"><span aria-hidden="true">✎</span> Edit on GitHub</a>
	{:else if source.folder}
		<a class="b" href={folderUrl(source.folder)} target="_blank" rel="external noopener" title="The files this page is built from, in {source.folder}"><span aria-hidden="true">↗</span> Source on GitHub</a>
	{/if}
</span>

<style>
	.src {
		display: inline-flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.b {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		height: 26px;
		padding: 0 10px;
		border: 1px solid var(--line-strong);
		border-radius: 999px;
		color: var(--ink-2);
		font-size: 0.78rem;
		text-decoration: none;
		white-space: nowrap;
		background: var(--bg);
	}
	.b:hover {
		color: var(--ink);
		border-color: var(--ink-2);
	}
	.b .mono {
		font-size: 0.72rem;
		letter-spacing: -0.04em;
	}
	.small .b {
		height: 22px;
		padding: 0 8px;
		font-size: 0.72rem;
	}
</style>
