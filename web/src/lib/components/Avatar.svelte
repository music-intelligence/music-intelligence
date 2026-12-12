<script lang="ts">
	// User avatar: the uploaded image, or a deterministic coloured initial.
	import { avatarHue } from '#lib/judge.ts';
	let { username, url = null, size = 36 }: { username: string; url?: string | null; size?: number } = $props();
	const hue = $derived(avatarHue(username));
</script>

{#if url}
	<img class="avatar" src={url} alt="" width={size} height={size} style:width="{size}px" style:height="{size}px" />
{:else}
	<span
		class="avatar initial"
		aria-hidden="true"
		style:width="{size}px"
		style:height="{size}px"
		style:font-size="{size * 0.45}px"
		style:background="hsl({hue} 55% 45%)">{username.slice(0, 1).toUpperCase()}</span
	>
{/if}

<style>
	.avatar {
		border-radius: 50%;
		object-fit: cover;
		flex: none;
		display: inline-block;
		border: 1px solid var(--line);
	}
	.initial {
		display: inline-grid;
		place-items: center;
		color: #fff;
		font-family: var(--font-serif);
		line-height: 1;
	}
</style>
