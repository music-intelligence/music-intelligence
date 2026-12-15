<script lang="ts">
	import { page } from '$app/state';
	import Seo from '#lib/components/Seo.svelte';
</script>

<Seo title={page.status === 404 ? 'Not found' : 'Something went wrong'} noindex />

<div class="wrap page">
	<p class="eyebrow">Error {page.status}</p>
	<h1>{page.status === 404 ? 'Not found' : 'Something went wrong'}</h1>
	<p class="lede">{page.error?.message}</p>
	<a class="btn" href="/">Back to the start</a>
</div>

<style>
	.page {
		padding-top: 64px;
	}
</style>
