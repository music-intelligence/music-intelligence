<script lang="ts">
	// A search field for admin lists: a search icon, a clear button, and
	// onsearch called once typing pauses (or at once on Enter or clear).
	import Search from '~icons/iconoir/search';
	import Clear from '~icons/iconoir/xmark';

	let {
		value = $bindable(''),
		placeholder = 'Search…',
		label = 'Search',
		delay = 250,
		onsearch
	}: {
		value?: string;
		placeholder?: string;
		label?: string;
		delay?: number;
		onsearch?: (value: string) => void;
	} = $props();

	let timer: ReturnType<typeof setTimeout> | undefined;
	function fire(now = false) {
		clearTimeout(timer);
		if (now) onsearch?.(value);
		else timer = setTimeout(() => onsearch?.(value), delay);
	}
</script>

<label class="search">
	<span class="sr">{label}</span>
	<Search class="icon" aria-hidden="true" />
	<input
		type="text"
		bind:value
		{placeholder}
		autocomplete="off"
		spellcheck="false"
		oninput={() => fire()}
		onkeydown={(e) => {
			if (e.key === 'Enter') fire(true);
			if (e.key === 'Escape' && value) {
				value = '';
				fire(true);
			}
		}}
	/>
	{#if value}
		<button
			type="button"
			class="clear"
			aria-label="Clear search"
			onclick={() => {
				value = '';
				fire(true);
			}}><Clear aria-hidden="true" /></button
		>
	{/if}
</label>

<style>
	.search {
		position: relative;
		display: block;
		margin: 0;
		font-weight: 400;
		min-width: 200px;
	}
	.sr {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0 0 0 0);
	}
	.search :global(.icon) {
		position: absolute;
		left: 11px;
		top: 50%;
		translate: 0 -50%;
		width: 16px;
		height: 16px;
		color: var(--muted);
		pointer-events: none;
	}
	.search input {
		padding: 8px 34px 8px 34px;
		border-radius: 999px;
		font-size: 0.9rem;
		background: var(--surface);
		border-color: var(--line);
	}
	.clear {
		position: absolute;
		right: 6px;
		top: 50%;
		translate: 0 -50%;
		display: grid;
		place-items: center;
		width: 24px;
		height: 24px;
		border-radius: 50%;
		border: 0;
		background: none;
		color: var(--muted);
		cursor: pointer;
	}
	.clear:hover {
		background: var(--surface-2);
		color: var(--ink);
	}
	.clear :global(svg) {
		width: 14px;
		height: 14px;
	}
</style>
