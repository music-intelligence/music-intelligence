<script lang="ts" module>
	export type View = 'detail' | 'list';
</script>

<script lang="ts">
	// How a directory shows its entries: each in full, or one line each.
	import { ToggleGroup } from '@ark-ui/svelte/toggle-group';
	let { value, onchange }: { value: View; onchange: (v: View) => void } = $props();
</script>

<div class="views">
	<ToggleGroup.Root class="d-filter" deselectable={false} value={[value]} onValueChange={(d) => d.value[0] && onchange(d.value[0] as View)} aria-label="View">
		<ToggleGroup.Item value="detail">Detailed</ToggleGroup.Item>
		<ToggleGroup.Item value="list">List</ToggleGroup.Item>
	</ToggleGroup.Root>
</div>

<style>
	.views {
		margin-left: auto;
	}
</style>
