<script lang="ts">
	import Icon from './Icon.svelte';
	export let icon: string;
	export let title: string;
	export let detail = '';
</script>

<div class="empty-state">
	<span class="empty-glyph"><Icon name={icon} size={25} /></span>
	<p>{title}</p>
	{#if detail}<small>{detail}</small>{/if}
	<slot />
</div>
