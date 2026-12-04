<script lang="ts">
	import { onMount } from 'svelte';
	import { poll } from '$lib/poll';
	import { getWorkers } from '$lib/api';
	import type { Worker } from '$lib/types';
	import WorkerTable from '$lib/components/WorkerTable.svelte';
	import Card from '$lib/components/Card.svelte';
	import EmptyState from '$lib/components/EmptyState.svelte';

	let workers: Worker[] = [];
	let state = 'loading';
	onMount(() =>
		poll(
			getWorkers,
			3000,
			(value) => {
				workers = value ?? [];
				state = 'live';
			},
			() => (state = 'offline')
		)
	);
</script>

<header class="page-head">
	<h1>Workers</h1>
	<p>View registered workers, hash rates, and the latest heartbeat from each worker.</p>
</header>
<Card title="Registered workers" icon="workers">
	{#if state === 'loading'}<div class="skeleton"></div>
	{:else if state === 'offline'}<EmptyState
			icon="workers"
			title="Worker feed unavailable"
			detail="Waiting for the master to reconnect."
		/>
	{:else if !workers.length}<EmptyState
			icon="workers"
			title="No workers registered"
			detail="Workers appear here when they connect."
		/>
	{:else}<WorkerTable {workers} />{/if}
</Card>
