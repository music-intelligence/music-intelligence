<script lang="ts">
	// A link's preview under a chat message, as chat apps show them: the site,
	// the page's title (the link), a few lines of description and its picture,
	// large under the text or small beside it. The picture comes through Music Intelligence.
	import type { LinkPreview } from './client.svelte.ts';

	let { p }: { p: LinkPreview } = $props();
	let broken = $state(false);
	let favBroken = $state(false);
	const large = $derived(!!p.large && !!p.image && !broken);
	const thumb = $derived(!p.large && !!p.image && !broken);
</script>

<div class="card" class:large style:--accent={p.color || null}>
	<div class="txt">
		<p class="site">
			{#if p.favicon && !favBroken}<img class="fav" src={p.favicon} alt="" width="14" height="14" loading="lazy" referrerpolicy="no-referrer" onerror={() => (favBroken = true)} />{/if}
			<span>{p.site}</span>
		</p>
		{#if p.title}<a class="title" href={p.url} target="_blank" rel="noopener noreferrer nofollow ugc">{p.title}</a>{/if}
		{#if p.description}<p class="desc">{p.description}</p>{/if}
	</div>
	{#if thumb}
		<a class="thumb" href={p.url} target="_blank" rel="noopener noreferrer nofollow ugc" tabindex="-1" aria-hidden="true">
			<img src={p.image} alt="" loading="lazy" referrerpolicy="no-referrer" onerror={() => (broken = true)} />
		</a>
	{/if}
	{#if large}
		<a class="pic" href={p.url} target="_blank" rel="noopener noreferrer nofollow ugc" tabindex="-1" aria-hidden="true" style:aspect-ratio={p.imageW && p.imageH ? `${p.imageW} / ${p.imageH}` : '1.91 / 1'}>
			<img src={p.image} alt="" loading="lazy" referrerpolicy="no-referrer" onerror={() => (broken = true)} />
		</a>
	{/if}
</div>

<style>
	.card {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		gap: 10px 14px;
		max-width: 460px;
		margin-top: 6px;
		padding: 10px 12px 12px 14px;
		border-left: 3px solid var(--accent, var(--line-strong));
		border-radius: 4px;
		background: color-mix(in srgb, var(--ink) 4%, transparent);
	}
	.card.large {
		grid-template-columns: minmax(0, 1fr);
	}
	.txt {
		display: grid;
		gap: 4px;
		min-width: 0;
		align-content: start;
	}
	.site {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 0;
		font-size: 0.74rem;
		color: var(--muted);
		min-width: 0;
	}
	.site span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.fav {
		width: 14px;
		height: 14px;
		border-radius: 3px;
		object-fit: contain;
		flex: none;
	}
	.title {
		font-weight: 600;
		font-size: 0.92rem;
		line-height: 1.3;
		color: var(--signal-ink);
		text-decoration: none;
		overflow-wrap: anywhere;
	}
	.title:hover {
		text-decoration: underline;
	}
	.desc {
		margin: 0;
		font-size: 0.84rem;
		line-height: 1.45;
		color: var(--ink-2);
		display: -webkit-box;
		-webkit-line-clamp: 3;
		line-clamp: 3;
		-webkit-box-orient: vertical;
		overflow: hidden;
		overflow-wrap: anywhere;
	}
	.thumb img {
		display: block;
		width: 80px;
		height: 80px;
		object-fit: cover;
		border-radius: 4px;
	}
	.pic {
		display: block;
		max-height: 300px;
		overflow: hidden;
		border-radius: 4px;
		background: color-mix(in srgb, var(--ink) 5%, transparent);
	}
	.pic img {
		display: block;
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
</style>
