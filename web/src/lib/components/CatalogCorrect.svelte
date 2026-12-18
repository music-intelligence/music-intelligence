<script lang="ts">
	// Under a catalog profile: how to get a fact fixed, and what changed when. The catalog
	// lives in the database since v0.154, so corrections come as GitHub issues (or, for
	// editors, straight from Admin › Catalog), and every change is in the page's history.
	import { page } from '$app/state';
	import { GITHUB_URL } from '#lib/components/Seo.svelte';
	import type { CatalogEntryKind } from '#lib/api.ts';

	let { kind, id, name, lead = 'Something wrong or missing?' }: { kind: CatalogEntryKind; id: string; name: string; lead?: string } = $props();

	const issue = $derived(
		`${GITHUB_URL}/issues/new?title=${encodeURIComponent(`Correction: ${name}`)}&body=${encodeURIComponent(
			`${kind[0].toUpperCase() + kind.slice(1)}: ${id}\nPage: ${page.url.origin}${page.url.pathname}\n\nWhat is wrong or missing:\n\nSource:\n`
		)}`
	);
	const admin = $derived(!!(page.data as { me?: { admin?: boolean } }).me?.admin);
</script>

<p class="d-correct">
	{lead}
	<a href={issue} rel="external noopener">Suggest a correction</a>, with a source.
	Every change to this entry is in <a href="/history/{kind}/{id}">its history</a>{#if admin}; <a href="/admin/catalog/{kind}/{id}">edit it</a>{/if}.
</p>
