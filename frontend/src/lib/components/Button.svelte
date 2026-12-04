<script lang="ts">
	export let text: string;
	export let onClick: () => void = () => {};
	export let type: 'button' | 'submit' = 'button';
	export let disabled = false;
	export let className = 'primary';
</script>

<button
	{type}
	{disabled}
	on:click={type === 'submit' ? undefined : onClick}
	class="button {className}">{text}</button
>
