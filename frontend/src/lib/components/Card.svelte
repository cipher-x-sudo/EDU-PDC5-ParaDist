<script lang="ts">
	import Icon from './Icon.svelte';
	export let title = '';
	export let icon = '';
	export let className = '';
</script>

<section class="panel {className}">
	{#if title}
		<header class="panel-head">
			<h2>
				{#if icon}<Icon name={icon} size={18} />{/if}{title}
			</h2>
			<slot name="action" />
		</header>
	{/if}
	<div class="panel-body"><slot /></div>
</section>
