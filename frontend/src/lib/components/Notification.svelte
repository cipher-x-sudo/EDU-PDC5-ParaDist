<script lang="ts">
	import { notificationsStore } from '$lib/stores/notifications';
</script>

<div class="toasts">
	{#each $notificationsStore as notification (notification.id)}
		<div class="notice {notification.type}" role="alert">{notification.message}</div>
	{/each}
</div>
