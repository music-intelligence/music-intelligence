<script lang="ts">
	import DevicePage from '#lib/components/DevicePage.svelte';
	let { data } = $props();
</script>

<DevicePage service={data.service} />
