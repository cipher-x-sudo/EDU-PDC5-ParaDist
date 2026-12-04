<script lang="ts">
	import { onMount } from 'svelte';
	import { poll } from '$lib/poll';
	import { getTasks } from '$lib/api';
	import type { Task } from '$lib/types';
	import TaskCard from '$lib/components/TaskCard.svelte';
	import Card from '$lib/components/Card.svelte';
	import EmptyState from '$lib/components/EmptyState.svelte';

	let tasks: Task[] = [];
	let state = 'loading';
	onMount(() =>
		poll(
			getTasks,
			3000,
			(value) => {
				tasks = value ?? [];
				state = 'live';
			},
			() => (state = 'offline')
		)
	);
</script>

<header class="page-head">
	<h1>Tasks</h1>
	<p>Track the status and progress of cluster tasks.</p>
</header>
<Card title="All tasks" icon="tasks">
	{#if state === 'loading'}<div class="skeleton"></div>
	{:else if state === 'offline'}<EmptyState
			icon="tasks"
			title="Task feed unavailable"
			detail="Waiting for the master to reconnect."
		/>
	{:else if !tasks.length}<EmptyState icon="tasks" title="No tasks yet"
			><a class="text-link" href="/tasks/create">Create your first task →</a></EmptyState
		>
	{:else}<div class="directory-grid">
			{#each tasks as task (task.id)}<TaskCard {task} />{/each}
		</div>{/if}
</Card>
